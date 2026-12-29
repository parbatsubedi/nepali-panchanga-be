// Package notify delivers verification codes by email and SMS.
package notify

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"
)

type Sender interface {
	Email(ctx context.Context, to, subject, body string) error
	SMS(ctx context.Context, to, body string) error
}

type Config struct {
	SMTPAddr, SMTPUser, SMTPPassword, SMTPFrom string
	// SMSURL takes a form POST of token, from, to and text (the Sparrow SMS shape).
	SMSURL, SMSToken, SMSFrom string
}

type sender struct {
	cfg    Config
	client *http.Client
}

// New sends through what is configured. An unconfigured channel is written to the
// log, which config refuses in production.
func New(cfg Config) Sender {
	return &sender{cfg: cfg, client: &http.Client{Timeout: 10 * time.Second}}
}

func (s *sender) Email(_ context.Context, to, subject, body string) error {
	if s.cfg.SMTPAddr == "" {
		slog.Warn("development only: email not sent", "to", to, "body", body)
		return nil
	}
	host, _, err := net.SplitHostPort(s.cfg.SMTPAddr)
	if err != nil {
		return err
	}
	var auth smtp.Auth
	if s.cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPassword, host)
	}
	// to was validated by mailcheck, so it cannot inject headers.
	message := "From: " + s.cfg.SMTPFrom + "\r\nTo: " + to + "\r\nSubject: " + subject +
		"\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" + body + "\r\n"
	return smtp.SendMail(s.cfg.SMTPAddr, auth, s.cfg.SMTPFrom, []string{to}, []byte(message))
}

func (s *sender) SMS(ctx context.Context, to, body string) error {
	if s.cfg.SMSURL == "" {
		slog.Warn("development only: SMS not sent", "to", to, "body", body)
		return nil
	}
	form := url.Values{"token": {s.cfg.SMSToken}, "from": {s.cfg.SMSFrom}, "to": {to}, "text": {body}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.SMSURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("SMS gateway returned %s", res.Status)
	}
	return nil
}
