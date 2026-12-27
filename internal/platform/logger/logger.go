// Package logger builds the structured JSON logger.
package logger

import (
	"io"
	"log/slog"
)

func New(w io.Writer, level slog.Level, environment string) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})).
		With("service", "NepaliPanchanga-api", "environment", environment)
}
