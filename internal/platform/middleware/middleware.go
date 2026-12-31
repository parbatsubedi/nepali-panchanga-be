// Package middleware holds the HTTP middleware shared by all modules.
package middleware

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/response"
)

const (
	RequestIDHeader = "X-Request-ID"
	requestIDKey    = "request_id"
	maxDeviceLength = 200
)

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestID keeps a valid incoming X-Request-ID or generates one.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if !validRequestID.MatchString(id) {
			id = rand.Text()
		}
		c.Set(requestIDKey, id)
		c.Header(RequestIDHeader, id)
		c.Next()
	}
}

// AccessLog logs one line per request. The query string is not logged.
func AccessLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		level := slog.LevelInfo
		if c.Writer.Status() >= http.StatusInternalServerError {
			level = slog.LevelError
		}
		fields := []any{"request_id", c.GetString(requestIDKey),
			"method", c.Request.Method,
			"route", c.FullPath(),
			"status", c.Writer.Status(),
			"ip", c.ClientIP(),
			"device", device(c.Request.UserAgent()),
			"duration_ms", float64(time.Since(start).Microseconds()) / 1000}
		if code := c.GetString(apperr.CodeKey); code != "" {
			fields = append(fields, "error_code", code)
		}
		if len(c.Errors) > 0 {
			fields = append(fields, "error", c.Errors.Last().Error())
		}
		log.Log(c.Request.Context(), level, "request", fields...)
	}
}

// device is the client's User-Agent, cut short because the caller chooses it.
func device(userAgent string) string {
	return userAgent[:min(len(userAgent), maxDeviceLength)]
}

// Recover turns a panic into a safe 500 response.
func Recover(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic", "request_id", c.GetString(requestIDKey),
					"error", r, "stack", string(debug.Stack()))
				response.Fail(c, http.StatusInternalServerError, "INTERNAL", "Internal error")
			}
		}()
		c.Next()
	}
}
