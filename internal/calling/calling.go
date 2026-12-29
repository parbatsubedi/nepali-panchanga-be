// Package calling wires accounts, keys, messaging, pujas and calls together.
package calling

import (
	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/call"
	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/contacts"
	"nepali-panchanga-be/internal/modules/group"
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
	Contacts *contacts.Service
	Groups   *group.Service
	Accounts *identity.Service
	Keys     *keys.Service
	Chat     *chat.Service
	Pujas    *puja.Service
	Calls    *call.Service
	Hub      *realtime.Hub
}

func New(database *gorm.DB, appConfig config.Config) *App {
	hub := realtime.NewHub()
	hub.AllowedOrigins = appConfig.WebOrigins
	accounts := identity.NewService(database, mailcheck.New(appConfig.Production()), notify.New(appConfig.Notify), hub)
	if len(appConfig.GoogleClients) > 0 {
		accounts.Google = google.NewVerifier(appConfig.GoogleClients)
	}
	messages := &chat.Service{Database: database, Events: hub}
	calls := &call.Service{Database: database, Chat: messages}
	if appConfig.LiveKitKey != "" {
		calls.Media = livekit.New(appConfig.LiveKitURL, appConfig.LiveKitAPIURL, appConfig.LiveKitKey, appConfig.LiveKitSecret)
	}
	accounts.MembershipChanged = chat.ChangedForUser
	accounts.DevicesRevoked = calls.RemoveDevices
	hub.Accounts, hub.Chat = accounts, messages
	return &App{
		Contacts: &contacts.Service{Database: database, Events: hub},
		Groups:   &group.Service{Database: database, Chat: messages, Removed: calls.RemoveUser},
		Accounts: accounts,
		Keys:     &keys.Service{Database: database},
		Chat:     messages,
		Pujas:    &puja.Service{Database: database, Chat: messages, Events: hub, Removed: calls.RemoveUser, Ended: calls.EndAll},
		Calls:    calls,
		Hub:      hub,
	}
}
