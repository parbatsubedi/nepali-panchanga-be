// Package calling wires accounts, keys, messaging, pujas and calls together.
package calling

import (
	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/call"
	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/modules/keys"
	"nepali-panchanga-be/internal/modules/puja"
	"nepali-panchanga-be/internal/modules/realtime"
	"nepali-panchanga-be/internal/platform/config"
	"nepali-panchanga-be/internal/platform/google"
	"nepali-panchanga-be/internal/platform/livekit"
	"nepali-panchanga-be/internal/platform/mailcheck"
	"nepali-panchanga-be/internal/platform/notify"
)

type App struct {
	Accounts *identity.Service
	Keys     *keys.Service
	Chat     *chat.Service
	Pujas    *puja.Service
	Calls    *call.Service
	Hub      *realtime.Hub
}

func New(db *gorm.DB, cfg config.Config) *App {
	hub := realtime.NewHub()
	accounts := identity.NewService(db, mailcheck.New(cfg.Production()), notify.New(cfg.Notify), hub)
	if len(cfg.GoogleClients) > 0 {
		accounts.Google = google.NewVerifier(cfg.GoogleClients)
	}
	messages := &chat.Service{DB: db, Events: hub}
	calls := &call.Service{DB: db, Chat: messages}
	if cfg.LiveKitKey != "" {
		calls.Media = livekit.New(cfg.LiveKitURL, cfg.LiveKitAPIURL, cfg.LiveKitKey, cfg.LiveKitSecret)
	}
	accounts.MembershipChanged = chat.ChangedForUser
	accounts.DevicesRevoked = calls.RemoveDevices
	hub.Accounts, hub.Chat = accounts, messages
	return &App{
		Accounts: accounts,
		Keys:     &keys.Service{DB: db},
		Chat:     messages,
		Pujas:    &puja.Service{DB: db, Chat: messages, Events: hub, Removed: calls.RemoveUser, Ended: calls.EndAll},
		Calls:    calls,
		Hub:      hub,
	}
}
