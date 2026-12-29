package mailcheck_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"nepali-panchanga-be/internal/platform/mailcheck"
)

func TestCheck(t *testing.T) {
	lookupMX := func(_ context.Context, domain string) ([]*net.MX, error) {
		if domain == "gmail.com" {
			return []*net.MX{{Host: "mx.google.com."}}, nil
		}
		return nil, errors.New("no such host")
	}
	developmentChecker, productionChecker := mailcheck.New(false), mailcheck.New(true)
	productionChecker.LookupMX = lookupMX
	for _, testCase := range []struct {
		checker *mailcheck.Checker
		address string
		want    error
	}{
		{developmentChecker, "a@yopmail.com", nil},
		{developmentChecker, "not-an-email", mailcheck.ErrFormat},
		{developmentChecker, "a@localhost", mailcheck.ErrFormat},
		{developmentChecker, "a@gmail.com\r\nBcc: x@y.com", mailcheck.ErrFormat},
		{productionChecker, "Ram@Gmail.com", nil},
		{productionChecker, "a@yopmail.com", mailcheck.ErrDisposable},
		{productionChecker, "a@mailinator.com", mailcheck.ErrDisposable},
		{productionChecker, "a@sub.yopmail.com", mailcheck.ErrDisposable},
		{productionChecker, "a@no-mail.example", mailcheck.ErrDomain},
	} {
		if _, err := testCase.checker.Check(context.Background(), testCase.address); !errors.Is(err, testCase.want) {
			t.Errorf("Check(%q, strict=%v) = %v, want %v", testCase.address, testCase.checker.Strict, err, testCase.want)
		}
	}
}
