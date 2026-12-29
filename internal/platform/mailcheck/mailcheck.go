// Package mailcheck decides whether an email address may own an account.
package mailcheck

import (
	"context"
	_ "embed"
	"errors"
	"net"
	"net/mail"
	"strings"
)

// disposable is the CC0 list of github.com/disposable-email-domains/disposable-email-domains.
//
//go:embed disposable.txt
var disposable string

var (
	ErrFormat     = errors.New("enter a valid email address")
	ErrDisposable = errors.New("temporary email addresses are not accepted")
	ErrDomain     = errors.New("this email domain cannot receive mail")
)

type Checker struct {
	// Strict is set in production: no disposable domains, and the domain must accept mail.
	Strict   bool
	LookupMX func(ctx context.Context, domain string) ([]*net.MX, error)

	blocked map[string]bool
}

func New(strict bool) *Checker {
	checker := &Checker{Strict: strict, LookupMX: net.DefaultResolver.LookupMX, blocked: map[string]bool{}}
	for _, domain := range strings.Fields(disposable) {
		checker.blocked[domain] = true
	}
	return checker
}

// Check returns the address in its stored, lower-case form.
func (checker *Checker) Check(ctx context.Context, address string) (string, error) {
	address = strings.ToLower(strings.TrimSpace(address))
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address || len(address) > 254 {
		return "", ErrFormat
	}
	domain := address[strings.LastIndex(address, "@")+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, "[") || strings.HasSuffix(domain, ".") {
		return "", ErrFormat
	}
	if !checker.Strict {
		return address, nil
	}
	// Subdomains of a listed domain are blocked too.
	for parent := domain; strings.Contains(parent, "."); parent = parent[strings.Index(parent, ".")+1:] {
		if checker.blocked[parent] {
			return "", ErrDisposable
		}
	}
	records, err := checker.LookupMX(ctx, domain)
	if err != nil || len(records) == 0 || records[0].Host == "." {
		return "", ErrDomain
	}
	return address, nil
}
