// Command api serves the PatroSetu REST API.
package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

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
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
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
