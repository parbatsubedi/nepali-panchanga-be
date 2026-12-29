package notify_test

import (
	"context"
	"testing"

	"nepali-panchanga-be/internal/platform/notify"
)

func TestEmailWaitsForThePassword(t *testing.T) {
	// The address points nowhere, so sending would fail; a half-filled setup must only log.
	sender := notify.New(notify.Config{SMTPAddr: "127.0.0.1:1", SMTPUser: "someone@example.com", SMTPFrom: "someone@example.com"})
	if err := sender.Email(context.Background(), "to@example.com", notify.Message{Subject: "subject", Text: "body"}); err != nil {
		t.Fatal(err)
	}
}
