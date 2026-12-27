// Package config loads process configuration from the environment.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"time"
)

type Config struct {
	Addr            string
	Environment     string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
	// DataDir keeps the uploaded panchanga; UploadKey, if set, allows uploading.
	DataDir   string
	UploadKey string
}

func Load() (Config, error) {
	c := Config{
		Addr:        env("HTTP_ADDR", ":8080"),
		Environment: env("APP_ENV", "development"),
		DataDir:     env("DATA_DIR", "data"),
		UploadKey:   os.Getenv("OFFICIAL_UPLOAD_KEY"),
	}
	if err := c.LogLevel.UnmarshalText([]byte(env("LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	d, err := time.ParseDuration(env("SHUTDOWN_TIMEOUT", "10s"))
	if err != nil || d <= 0 {
		return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration")
	}
	c.ShutdownTimeout = d
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
