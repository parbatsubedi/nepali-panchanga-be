// Package notify delivers verification codes by email and SMS.
package notify

import (
	"context"
	"fmt"
	"log/slog"
	"mime"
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

// MailReady says whether email can be sent: a server is named, and where it
// needs a login, the password is there too.
func (settings Config) MailReady() bool {
	return settings.SMTPAddr != "" && (settings.SMTPUser == "" || settings.SMTPPassword != "")
}

type sender struct {
	settings Config
	client   *http.Client
}

// New sends through what is configured. An unconfigured channel is written to the
// log, which config refuses in production.
func New(settings Config) Sender {
	return &sender{settings: settings, client: &http.Client{Timeout: 10 * time.Second}}
}

func (messenger *sender) Email(_ context.Context, to, subject, body string) error {
	if !messenger.settings.MailReady() {
		slog.Warn("development only: email not sent", "to", to, "body", body)
		return nil
	}
	host, _, err := net.SplitHostPort(messenger.settings.SMTPAddr)
	if err != nil {
		return err
	}
	var auth smtp.Auth
	if messenger.settings.SMTPUser != "" {
		auth = smtp.PlainAuth("", messenger.settings.SMTPUser, messenger.settings.SMTPPassword, host)
	}
	// to was validated by mailcheck, so it cannot inject headers.
	message := "From: " + messenger.settings.SMTPFrom + "\r\nTo: " + to + "\r\nSubject: " + mime.QEncoding.Encode("utf-8", subject) +
		"\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n" + body + "\r\n"
	return smtp.SendMail(messenger.settings.SMTPAddr, auth, messenger.settings.SMTPFrom, []string{to}, []byte(message))
}

func (messenger *sender) SMS(ctx context.Context, to, body string) error {
	if messenger.settings.SMSURL == "" {
		slog.Warn("development only: SMS not sent", "to", to, "body", body)
		return nil
	}
	form := url.Values{"token": {messenger.settings.SMSToken}, "from": {messenger.settings.SMSFrom}, "to": {to}, "text": {body}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, messenger.settings.SMSURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := messenger.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("SMS gateway returned %s", response.Status)
	}
	return nil
}
