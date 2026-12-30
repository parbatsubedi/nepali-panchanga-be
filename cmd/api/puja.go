package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	pushapi "nepali-panchanga-be/internal/modules/push/httpapi"
	"nepali-panchanga-be/internal/platform/fcm"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/calling"
	callapi "nepali-panchanga-be/internal/modules/call/httpapi"
	chatapi "nepali-panchanga-be/internal/modules/chat/httpapi"
	contactsapi "nepali-panchanga-be/internal/modules/contacts/httpapi"
	groupapi "nepali-panchanga-be/internal/modules/group/httpapi"
	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	keysapi "nepali-panchanga-be/internal/modules/keys/httpapi"
	kundaliapi "nepali-panchanga-be/internal/modules/kundali/httpapi"
	kundalistore "nepali-panchanga-be/internal/modules/kundali/store"
	"nepali-panchanga-be/internal/modules/location"
	locationapi "nepali-panchanga-be/internal/modules/location/httpapi"
	pujaapi "nepali-panchanga-be/internal/modules/puja/httpapi"
	"nepali-panchanga-be/internal/platform/config"
	"nepali-panchanga-be/internal/platform/database"
	"nepali-panchanga-be/internal/platform/server"
	"nepali-panchanga-be/migrations"
)

// callingModules returns everything that needs the database (accounts, messaging,
// calls, places) and who may upload the official panchanga; none of it without one, so that the patro API
// still runs on its own.
func callingModules(ctx context.Context, appConfig config.Config, kundalis *kundaliapi.Handler) ([]server.Module, gin.HandlerFunc, func(), error) {
	if appConfig.DatabaseURL == "" {
		slog.Info("DATABASE_URL not set: accounts, messaging and calls are off")
		return nil, nil, func() {}, nil
	}
	connection, err := database.Open(ctx, appConfig.DatabaseURL)
	if err != nil {
		return nil, nil, nil, err
	}
	pool, err := connection.DB()
	if err != nil {
		return nil, nil, nil, err
	}
	pool.SetMaxOpenConns(appConfig.DBMaxConns)
	if err := database.Migrate(ctx, connection, migrations.Files); err != nil {
		return nil, nil, nil, err
	}
	kundalis.Records = kundalistore.New(connection)
	application := calling.New(connection, appConfig)
	// A named file that is not there leaves notifications off rather than failing.
	if _, missing := os.Stat(appConfig.FirebaseCredentials); appConfig.FirebaseCredentials != "" && errors.Is(missing, fs.ErrNotExist) {
		slog.Warn("push notifications are off: no credentials file")
	} else if appConfig.FirebaseCredentials != "" {
		sender, err := fcm.New(appConfig.FirebaseCredentials)
		if err != nil {
			return nil, nil, nil, err
		}
		application.Push.Sender = sender
	}
	go purge(ctx, application)
	return []server.Module{
		identityapi.New(application.Accounts),
		keysapi.New(application.Keys, application.Accounts, application.Hub),
		chatapi.New(application.Chat, application.Accounts),
		contactsapi.New(application.Contacts, application.Accounts),
		groupapi.New(application.Groups, application.Accounts),
		pujaapi.New(application.Pujas, application.Accounts),
		callapi.New(application.Calls, application.Accounts),
		application.Hub,
		pushapi.New(application.Push, application.Accounts),
		locationapi.New(location.NewService(connection)),
	}, identityapi.Permit(application.Accounts, identity.PermissionUploadOfficial), application.Hub.Close, nil
}

func purge(ctx context.Context, application *calling.App) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := application.Chat.Purge(ctx); err != nil && ctx.Err() == nil {
			slog.Error("purge messages", "error", err)
		}
		if err := application.Accounts.Purge(ctx); err != nil && ctx.Err() == nil {
			slog.Error("purge sessions", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
