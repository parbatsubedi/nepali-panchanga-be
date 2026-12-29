package mailcheck_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"nepali-panchanga-be/internal/platform/mailcheck"
)

func TestCheck(t *testing.T) {
	mx := func(_ context.Context, domain string) ([]*net.MX, error) {
		if domain == "gmail.com" {
			return []*net.MX{{Host: "mx.google.com."}}, nil
		}
		return nil, errors.New("no such host")
	}
	dev, prod := mailcheck.New(false), mailcheck.New(true)
	prod.LookupMX = mx
	for _, c := range []struct {
		checker *mailcheck.Checker
		address string
		want    error
	}{
		{dev, "a@yopmail.com", nil},
		{dev, "not-an-email", mailcheck.ErrFormat},
		{dev, "a@localhost", mailcheck.ErrFormat},
		{dev, "a@gmail.com\r\nBcc: x@y.com", mailcheck.ErrFormat},
		{prod, "Ram@Gmail.com", nil},
		{prod, "a@yopmail.com", mailcheck.ErrDisposable},
		{prod, "a@mailinator.com", mailcheck.ErrDisposable},
		{prod, "a@sub.yopmail.com", mailcheck.ErrDisposable},
		{prod, "a@no-mail.example", mailcheck.ErrDomain},
	} {
		if _, err := c.checker.Check(context.Background(), c.address); !errors.Is(err, c.want) {
			t.Errorf("Check(%q, strict=%v) = %v, want %v", c.address, c.checker.Strict, err, c.want)
		}
	}
}
