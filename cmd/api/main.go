// Command api serves the NepaliPanchanga REST API.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/httpapi"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	beliefapi "nepali-panchanga-be/internal/modules/belief/httpapi"
	"nepali-panchanga-be/internal/modules/calendar"
	gotraapi "nepali-panchanga-be/internal/modules/gotra/httpapi"
	kundaliapi "nepali-panchanga-be/internal/modules/kundali/httpapi"
	"nepali-panchanga-be/internal/modules/official"
	officialapi "nepali-panchanga-be/internal/modules/official/httpapi"
	"nepali-panchanga-be/internal/modules/panchanga"
	panchangaapi "nepali-panchanga-be/internal/modules/panchanga/httpapi"
	"nepali-panchanga-be/internal/modules/patro"
	patroapi "nepali-panchanga-be/internal/modules/patro/httpapi"
	rashifalapi "nepali-panchanga-be/internal/modules/rashifal/httpapi"
	saitapi "nepali-panchanga-be/internal/modules/sait/httpapi"
	"nepali-panchanga-be/internal/platform/config"
	"nepali-panchanga-be/internal/platform/logger"
	"nepali-panchanga-be/internal/platform/server"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check the running server and exit")
	flag.Parse()
	start := run
	switch {
	case *healthcheck:
		start = check
	case flag.Arg(0) == "role":
		start = func() error { return setRole(flag.Args()[1:]) }
	case flag.Arg(0) == "secrets":
		start = func() error { return secrets(flag.Args()[1:]) }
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
	var output io.Writer = os.Stdout
	var logFileError error
	// Kept in a file too, which outlives the container. Logging goes on without it.
	if cfg.LogFile != "" {
		var file *logger.File
		if file, logFileError = logger.OpenFile(cfg.LogFile, 10<<20); logFileError == nil {
			defer file.Close()
			output = io.MultiWriter(os.Stdout, file)
		}
	}
	log := logger.New(output, cfg.LogLevel, cfg.Environment)
	slog.SetDefault(log)
	if logFileError != nil {
		slog.Warn("log file is off", "path", cfg.LogFile, "error", logFileError)
	}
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
	expected, err := almanac(days)
	if err != nil {
		return err
	}
	printed := official.NewService(cfg.DataDir, bs, expected)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	kundalis := kundaliapi.New(bs, days)
	calls, uploadGuard, closeCalls, err := callingModules(ctx, cfg, kundalis)
	if err != nil {
		return err
	}
	defer closeCalls()
	router := server.NewRouter(log, append([]server.Module{
		httpapi.New(astro),
		panchangaapi.New(days),
		patroapi.New(bs, patros),
		kundalis,
		rashifalapi.New(bs, days),
		gotraapi.New(),
		beliefapi.New(),
		saitapi.New(bs, patros),
		officialapi.New(printed, uploadGuard),
	}, calls...)...)
	// Rate limits are per client address, so name the reverse proxy when there is one.
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return fmt.Errorf("TRUSTED_PROXIES: %w", err)
	}

	l, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	return server.Run(ctx, log, l, router, cfg.ShutdownTimeout)
}
