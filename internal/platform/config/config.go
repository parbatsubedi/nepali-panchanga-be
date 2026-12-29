// Package config loads process configuration from the environment.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"nepali-panchanga-be/internal/platform/notify"
	"nepali-panchanga-be/internal/platform/sealed"
)

type Config struct {
	Addr            string
	Environment     string
	LogLevel        slog.Level
	LogFile         string // also write logs here; empty for stdout only
	ShutdownTimeout time.Duration
	// DataDir keeps the uploaded panchanga.
	DataDir string

	// DatabaseURL, when set, turns on accounts, messaging, pujas and calls.
	DatabaseURL    string
	DBMaxConns     int // open connections to PostgreSQL from this process
	WSMaxSockets   int // open WebSockets; more are refused
	TrustedProxies []string
	// WebOrigins are the hosts of web pages that may open the WebSocket.
	WebOrigins    []string
	GoogleClients []string
	Notify        notify.Config
	// FirebaseCredentials is a service account key file; empty leaves push notifications off.
	FirebaseCredentials string
	// LiveKit is optional: without it the call endpoints answer 503.
	LiveKitURL, LiveKitAPIURL, LiveKitKey, LiveKitSecret string
}

// Production turns on the strict account rules.
func (c Config) Production() bool { return c.Environment == "production" }

func Load() (Config, error) {
	c := Config{
		Addr:        env("HTTP_ADDR", ":8080"),
		Environment: env("APP_ENV", "development"),
		DataDir:     env("DATA_DIR", "data"),
	}
	c.LogFile = os.Getenv("LOG_FILE")
	if err := c.LogLevel.UnmarshalText([]byte(env("LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	d, err := time.ParseDuration(env("SHUTDOWN_TIMEOUT", "10s"))
	if err != nil || d <= 0 {
		return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration")
	}
	c.ShutdownTimeout = d
	return c, c.loadCalls()
}

func (c *Config) loadCalls() error {
	c.DatabaseURL = os.Getenv("DATABASE_URL")
	for _, limit := range []struct {
		name  string
		into  *int
		value string
	}{{"DB_MAX_CONNS", &c.DBMaxConns, env("DB_MAX_CONNS", "20")}, {"WS_MAX_SOCKETS", &c.WSMaxSockets, env("WS_MAX_SOCKETS", "20000")}} {
		number, err := strconv.Atoi(limit.value)
		if err != nil || number < 1 {
			return fmt.Errorf("%s must be a positive number", limit.name)
		}
		*limit.into = number
	}
	c.TrustedProxies = list("TRUSTED_PROXIES")
	c.WebOrigins = list("WS_ALLOWED_ORIGINS")
	c.GoogleClients = list("GOOGLE_CLIENT_IDS")
	c.Notify = notify.Config{
		SMTPAddr: os.Getenv("SMTP_ADDR"), SMTPUser: os.Getenv("SMTP_USER"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"), SMTPFrom: os.Getenv("SMTP_FROM"),
		SMSURL: os.Getenv("SMS_URL"), SMSToken: os.Getenv("SMS_TOKEN"), SMSFrom: os.Getenv("SMS_FROM"),
	}
	c.FirebaseCredentials = os.Getenv("FIREBASE_CREDENTIALS_FILE")
	c.LiveKitURL, c.LiveKitAPIURL = os.Getenv("LIVEKIT_URL"), os.Getenv("LIVEKIT_API_URL")
	c.LiveKitKey, c.LiveKitSecret = os.Getenv("LIVEKIT_API_KEY"), os.Getenv("LIVEKIT_API_SECRET")
	set := 0
	for _, v := range []string{c.LiveKitURL, c.LiveKitAPIURL, c.LiveKitKey, c.LiveKitSecret} {
		if v != "" {
			set++
		}
	}
	if set != 0 && set != 4 {
		return fmt.Errorf("set all of LIVEKIT_URL, LIVEKIT_API_URL, LIVEKIT_API_KEY, LIVEKIT_API_SECRET, or none")
	}
	// In production a code must really be delivered, never written to the log.
	// A container cannot open sealed values: they are opened before compose starts.
	for _, value := range []string{c.DatabaseURL, c.Notify.SMTPPassword, c.Notify.SMSToken} {
		if strings.Contains(value, sealed.Prefix) {
			return fmt.Errorf(".env is encrypted: start with `make up` or `make tunnel`")
		}
	}
	if c.Production() && c.DatabaseURL != "" && (!c.Notify.MailReady() || c.Notify.SMSURL == "") {
		return fmt.Errorf("production needs SMTP_ADDR (with SMTP_PASSWORD) and SMS_URL")
	}
	return nil
}

func list(key string) []string {
	return strings.FieldsFunc(os.Getenv(key), func(r rune) bool { return r == ',' || r == ' ' })
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
