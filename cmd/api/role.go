package main

import (
	"context"
	"errors"
	"fmt"

	"nepali-panchanga-be/internal/calling"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/config"
	"nepali-panchanga-be/internal/platform/database"
)

// setRole is how the first administrator is made: only someone who can run the
// server can do it. Usage: api role <username> <user|admin>
func setRole(arguments []string) error {
	if len(arguments) != 2 {
		return errors.New("usage: api role <username> <user|admin>")
	}
	appConfig, err := config.Load()
	if err != nil {
		return err
	}
	if appConfig.DatabaseURL == "" {
		return errors.New("DATABASE_URL is not set")
	}
	ctx := context.Background()
	connection, err := database.Open(ctx, appConfig.DatabaseURL)
	if err != nil {
		return err
	}
	accounts := calling.New(connection, appConfig).Accounts
	if err := accounts.SetRole(ctx, arguments[0], identity.Role(arguments[1]), "the server"); err != nil {
		return fmt.Errorf("set role of %q: %w", arguments[0], err)
	}
	fmt.Printf("%s is now %s\n", arguments[0], arguments[1])
	return nil
}
