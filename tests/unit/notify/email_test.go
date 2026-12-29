package notify_test

import (
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
	"time"

	"nepali-panchanga-be/internal/platform/notify"
)

func TestCodeEmailCarriesTheCodeInTextAndHTML(t *testing.T) {
	for _, lang := range []string{"en", "ne"} {
		message, err := notify.CodeEmail(lang, "482913", 10*time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := notify.Compose(&mail.Address{Name: "Nepali Panchanga", Address: "from@example.com"}, "to@example.com", message)
		if err != nil {
			t.Fatal(err)
		}
		read, err := mail.ReadMessage(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		_, params, err := mime.ParseMediaType(read.Header.Get("Content-Type"))
		if err != nil {
			t.Fatal(err)
		}
		parts := multipart.NewReader(read.Body, params["boundary"])
		for _, kind := range []string{"text/plain", "text/html"} {
			part, err := parts.NextPart()
			if err != nil {
				t.Fatal(err)
			}
			// The reader undoes quoted-printable.
			content, _ := io.ReadAll(part)
			if !strings.HasPrefix(part.Header.Get("Content-Type"), kind) || !strings.Contains(string(content), "482913") || !strings.Contains(string(content), "10") {
				t.Fatalf("%s %s: %s", lang, kind, content)
			}
		}
	}
}
