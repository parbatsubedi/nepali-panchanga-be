// Package apperr carries a safe client error from a service to the HTTP or WebSocket edge.
package apperr

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/platform/response"
)

// MaxBody bounds every JSON request of the calling and messaging API.
const MaxBody = 1 << 20

type Error struct {
	Status  int
	Code    string
	Message string
	Details map[string]any
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func Invalid(message string) *Error   { return New(http.StatusBadRequest, "INVALID", message) }
func Forbidden(message string) *Error { return New(http.StatusForbidden, "FORBIDDEN", message) }
func Conflict(code, message string) *Error {
	return New(http.StatusConflict, code, message)
}

// NotFound is also the answer to "not a member", so that neither can be probed.
func NotFound() *Error     { return New(http.StatusNotFound, "NOT_FOUND", "Not found") }
func Unauthorized() *Error { return New(http.StatusUnauthorized, "UNAUTHORIZED", "Sign in again") }
func TooMany() *Error {
	return New(http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests, try later")
}

// Public turns any error into one that is safe to show; unknown errors are logged.
func Public(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	slog.Error("request failed", "error", err)
	return New(http.StatusInternalServerError, "INTERNAL", "Internal error")
}

// Write sends data, or err when it is not nil.
func Write(c *gin.Context, data any, err error) {
	if err == nil {
		response.OK(c, http.StatusOK, "OK", data, nil)
		return
	}
	e := Public(err)
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	c.AbortWithStatusJSON(e.Status, response.Body{Message: e.Message, Error: &response.Error{Code: e.Code, Details: details}})
}

// Bind reads a bounded JSON body into dst and reports the failure itself.
func Bind(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBody)
	if err := c.ShouldBindJSON(dst); err != nil {
		Write(c, nil, Invalid("Invalid JSON body"))
		return false
	}
	return true
}
