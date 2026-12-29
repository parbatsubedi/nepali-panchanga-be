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

// CodeKey is where a refused request's code is left for the access log.
const CodeKey = "error_code"

type Error struct {
	Status  int
	Code    string
	Message string
	Details map[string]any
}

func (appError *Error) Error() string { return appError.Code + ": " + appError.Message }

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
	var appError *Error
	if errors.As(err, &appError) {
		return appError
	}
	slog.Error("request failed", "error", err)
	return New(http.StatusInternalServerError, "INTERNAL", "Internal error")
}

// Write sends data, or err when it is not nil.
func Write(ginContext *gin.Context, data any, err error) {
	if err == nil {
		response.OK(ginContext, http.StatusOK, "OK", data, nil)
		return
	}
	// The access log writes the code, and the cause of an unexpected error, on the request's own line.
	var appError *Error
	if !errors.As(err, &appError) {
		_ = ginContext.Error(err)
		appError = New(http.StatusInternalServerError, "INTERNAL", "Internal error")
	}
	ginContext.Set(CodeKey, appError.Code)
	details := appError.Details
	if details == nil {
		details = map[string]any{}
	}
	ginContext.AbortWithStatusJSON(appError.Status, response.Body{Message: appError.Message, Error: &response.Error{Code: appError.Code, Details: details}})
}

// Bind reads a bounded JSON body into dst and reports the failure itself.
func Bind(ginContext *gin.Context, destination any) bool {
	ginContext.Request.Body = http.MaxBytesReader(ginContext.Writer, ginContext.Request.Body, MaxBody)
	if err := ginContext.ShouldBindJSON(destination); err != nil {
		Write(ginContext, nil, Invalid("Invalid JSON body"))
		return false
	}
	return true
}
