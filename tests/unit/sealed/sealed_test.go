package sealed_test

import (
	"strings"
	"testing"

	"nepali-panchanga-be/internal/platform/sealed"
)

func TestFileRoundTrip(t *testing.T) {
	seed, err := sealed.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	file := "# SMTP_PASSWORD=comment\nSMTP_PASSWORD=\"a b=c\"\nSMS_TOKEN=\nAPI_PORT=8081\n"
	updated, done, err := sealed.SealFile(seed, file, []string{"SMTP_PASSWORD", "SMS_TOKEN"})
	if err != nil {
		t.Fatal(err)
	}
	if len(done) != 1 || strings.Contains(updated, "a b=c") || !strings.Contains(updated, "API_PORT=8081") {
		t.Fatalf("sealed %v: %s", done, updated)
	}
	if again, done, _ := sealed.SealFile(seed, updated, []string{"SMTP_PASSWORD"}); again != updated || len(done) != 0 {
		t.Fatal("sealing twice must change nothing")
	}
	environment, err := sealed.OpenFile(seed, updated)
	if err != nil || len(environment) != 1 || environment[0] != "SMTP_PASSWORD=a b=c" {
		t.Fatalf("opened %v %v", environment, err)
	}
}

func TestRefusesAnotherKeyOrName(t *testing.T) {
	seed, _ := sealed.NewKey()
	other, _ := sealed.NewKey()
	value, err := sealed.Seal(seed, "SMTP_PASSWORD", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sealed.Open(other, "SMTP_PASSWORD", value); err == nil {
		t.Fatal("another key opened it")
	}
	if _, err := sealed.Open(seed, "SMS_TOKEN", value); err == nil {
		t.Fatal("another name opened it")
	}
}
