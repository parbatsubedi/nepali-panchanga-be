// Package server builds the router and runs it until the context ends.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/platform/locale"
	"nepali-panchanga-be/internal/platform/middleware"
	"nepali-panchanga-be/internal/platform/response"
)

// Module registers its routes under /api.
type Module interface {
	Register(r gin.IRouter)
}

func NewRouter(log *slog.Logger, modules ...Module) *gin.Engine {
	r := gin.New()
	r.HandleMethodNotAllowed = true
	// No proxy is trusted until Nginx is configured.
	_ = r.SetTrustedProxies(nil)
	r.Use(middleware.RequestID(), middleware.AccessLog(log), middleware.Recover(log), locale.Middleware())
	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "Route not found")
	})
	r.NoMethod(func(c *gin.Context) {
		response.Fail(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
	})
	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		response.OK(c, http.StatusOK, "Healthy", gin.H{"status": "ok"}, nil)
	})
	for _, m := range modules {
		m.Register(api)
	}
	return r
}

// Run serves on l until ctx is cancelled, then drains within timeout.
func Run(ctx context.Context, log *slog.Logger, l net.Listener, h http.Handler, timeout time.Duration) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(l) }()
	log.Info("listening", "addr", l.Addr().String())

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return errors.Join(err, srv.Close())
	}
	return nil
}
