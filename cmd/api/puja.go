package main

import (
	"context"
	"log/slog"
	"time"

	"nepali-panchanga-be/internal/calling"
	callapi "nepali-panchanga-be/internal/modules/call/httpapi"
	chatapi "nepali-panchanga-be/internal/modules/chat/httpapi"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	keysapi "nepali-panchanga-be/internal/modules/keys/httpapi"
	pujaapi "nepali-panchanga-be/internal/modules/puja/httpapi"
	"nepali-panchanga-be/internal/platform/config"
	"nepali-panchanga-be/internal/platform/database"
	"nepali-panchanga-be/internal/platform/server"
	"nepali-panchanga-be/migrations"
)

// calling returns the account, messaging and call modules, or none without a
// database, so that the patro API still runs on its own.
func callingModules(ctx context.Context, cfg config.Config) ([]server.Module, func(), error) {
	if cfg.DatabaseURL == "" {
		slog.Info("DATABASE_URL not set: accounts, messaging and calls are off")
		return nil, func() {}, nil
	}
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	if err := database.Migrate(ctx, db, migrations.Files); err != nil {
		return nil, nil, err
	}
	a := calling.New(db, cfg)
	go purge(ctx, a)
	return []server.Module{
		identityapi.New(a.Accounts),
		keysapi.New(a.Keys, a.Accounts, a.Hub),
		chatapi.New(a.Chat, a.Accounts),
		pujaapi.New(a.Pujas, a.Accounts),
		callapi.New(a.Calls, a.Accounts),
		a.Hub,
	}, a.Hub.Close, nil
}

func purge(ctx context.Context, a *calling.App) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := a.Chat.Purge(ctx); err != nil && ctx.Err() == nil {
			slog.Error("purge messages", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
