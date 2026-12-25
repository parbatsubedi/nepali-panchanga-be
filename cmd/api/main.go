// Command api serves the PatroSetu REST API.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/httpapi"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/meeus"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/calendar"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga"
	panchangaapi "github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga/httpapi"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/patro"
	patroapi "github.com/parbatsubedi/nepali-panchanga-be/internal/modules/patro/httpapi"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/platform/config"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/platform/logger"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/platform/server"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check the running server and exit")
	flag.Parse()
	start := run
	if *healthcheck {
		start = check
	}
	if err := start(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

// check lets a container without a shell or curl report its own health.
func check() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	_, port, err := net.SplitHostPort(cfg.Addr)
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 3 * time.Second}
	res, err := client.Get("http://" + net.JoinHostPort("127.0.0.1", port) + "/api/health")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("health returned %s", res.Status)
	}
	return nil
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(os.Stdout, cfg.LogLevel, cfg.Environment)
	slog.SetDefault(log)
	gin.SetMode(gin.ReleaseMode)

	ephemeris, err := meeus.New()
	if err != nil {
		return err
	}
	astro := astronomy.NewService(ephemeris)
	bs, err := calendar.New()
	if err != nil {
		return err
	}
	days := panchanga.NewService(astro)
	patros, err := patro.NewService(bs, days)
	if err != nil {
		return err
	}
	router := server.NewRouter(log,
		httpapi.New(astro),
		panchangaapi.New(days),
		patroapi.New(bs, patros))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	l, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	return server.Run(ctx, log, l, router, cfg.ShutdownTimeout)
}
