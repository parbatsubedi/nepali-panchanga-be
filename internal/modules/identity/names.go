package identity

import (
	"context"
	"crypto/rand"
	"math/big"
	"strconv"
	"strings"
	"unicode"

	"nepali-panchanga-be/internal/platform/apperr"
)

const maxNameLength = 40

// Name is what a person is called.
type Name struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// tidy trims the name and refuses one that is missing, long or not printable.
func (name Name) tidy() (Name, error) {
	name.FirstName = strings.Join(strings.Fields(name.FirstName), " ")
	name.LastName = strings.Join(strings.Fields(name.LastName), " ")
	for _, part := range []string{name.FirstName, name.LastName} {
		// Devanagari names are words with marks and joiners, so only controls are refused.
		if part == "" || len([]rune(part)) > maxNameLength || strings.ContainsFunc(part, unicode.IsControl) {
			return name, apperr.Invalid("Give a first and a last name of up to 40 letters each")
		}
	}
	return name, nil
}

// usernameBase keeps the letters and digits a username may hold. A name in
// Devanagari leaves none, and becomes "user".
func usernameBase(name Name) string {
	keep := func(part string) string {
		return strings.Map(func(letter rune) rune {
			if letter >= 'a' && letter <= 'z' || letter >= '0' && letter <= '9' {
				return letter
			}
			return -1
		}, strings.ToLower(part))
	}
	base := strings.Trim(keep(name.FirstName)+"."+keep(name.LastName), ".")
	if len(base) < 3 {
		return "user"
	}
	return base[:min(len(base), 24)]
}

// SuggestUsername makes a free username from a name. The app asks before it
// creates the account, because the first device is signed over the username.
func (identityService *Service) SuggestUsername(ctx context.Context, name Name) (string, error) {
	name, err := name.tidy()
	if err != nil {
		return "", err
	}
	base := usernameBase(name)
	candidate := base
	for range 8 {
		if _, taken, err := findUser(identityService.Database.WithContext(ctx), "username", candidate); err != nil {
			return "", err
		} else if !taken && candidate != "user" {
			return candidate, nil
		}
		number, err := rand.Int(rand.Reader, big.NewInt(9000))
		if err != nil {
			return "", err
		}
		candidate = base + strconv.FormatInt(1000+number.Int64(), 10)
	}
	return "", apperr.Conflict("USERNAME_UNAVAILABLE", "Could not make a username; try again")
}

// Rename changes the name an account is shown by.
func (identityService *Service) Rename(ctx context.Context, userID string, name Name) error {
	name, err := name.tidy()
	if err != nil {
		return err
	}
	err = identityService.Database.WithContext(ctx).Exec("UPDATE users SET first_name = ?, last_name = ? WHERE id = ?",
		name.FirstName, name.LastName, userID).Error
	if err == nil {
		identityService.record(ctx, userID, ActionNameChanged, "", "")
	}
	return err
}
