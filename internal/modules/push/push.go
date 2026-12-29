// Package push tells a phone that something arrived while nobody was looking.
// A notification never carries what was said: messages are end-to-end encrypted,
// and Google need not learn who wrote what.
package push

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/call"
	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/events"
	"nepali-panchanga-be/internal/platform/fcm"
)

// Sender delivers one notification; Firebase in production.
type Sender interface {
	Send(ctx context.Context, message fcm.Message) error
}

// Service keeps each device's token. It is also the events.Notifier: what goes
// to open sockets goes on to phones when it is worth a notification.
type Service struct {
	Database *gorm.DB
	Live     events.Notifier
	// Sender is nil when Firebase is not set up, and nothing is sent.
	Sender Sender
	queue  chan struct{}
}

func NewService(database *gorm.DB, live events.Notifier) *Service {
	return &Service{Database: database, Live: live, queue: make(chan struct{}, 32)}
}

// Register keeps the device's token. A phone signed in anew takes its token along.
func (pushService *Service) Register(ctx context.Context, deviceID, token, lang string) error {
	if token = strings.TrimSpace(token); token == "" || len(token) > 4096 {
		return apperr.Invalid("Send the notification token")
	}
	return pushService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("DELETE FROM push_tokens WHERE token = ? AND device_id <> ?", token, deviceID).Error; err != nil {
			return err
		}
		return transaction.Exec(`INSERT INTO push_tokens (device_id, token, lang) VALUES (?,?,?)
			ON CONFLICT (device_id) DO UPDATE SET token = excluded.token, lang = excluded.lang, updated_at = now()`,
			deviceID, token, lang).Error
	})
}

// Forget stops notifying a device, as when it signs out.
func (pushService *Service) Forget(ctx context.Context, deviceID string) error {
	return pushService.Database.WithContext(ctx).Exec("DELETE FROM push_tokens WHERE device_id = ?", deviceID).Error
}

func (pushService *Service) Disconnect(deviceID string) {
	pushService.Live.Disconnect(deviceID)
	_ = pushService.Forget(context.Background(), deviceID)
}

func (pushService *Service) Notify(deviceIDs []string, event string, data any) {
	pushService.Live.Notify(deviceIDs, event, data)
	if pushService.Sender == nil || len(deviceIDs) == 0 {
		return
	}
	switch event {
	case "message.new", "call.ringing", "call.ended", "contacts.requested":
	default:
		return
	}
	// The request that caused this does not wait for Google.
	go func() {
		pushService.queue <- struct{}{}
		defer func() { <-pushService.queue }()
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := pushService.send(ctx, deviceIDs, event, data); err != nil {
			slog.Error("push notification", "event", event, "error", err)
		}
	}()
}

// ringFor is how long an unanswered call is worth ringing for.
const ringFor = 45 * time.Second

var words = map[string]map[string]string{
	"en": {"title": "Nepali Panchanga", "message.new": "New message", "call.ringing": "Incoming call", "contacts.requested": "New contact request"},
	"ne": {"title": "नेपाली पञ्चाङ्ग", "message.new": "नयाँ सन्देश", "call.ringing": "कल आउँदै छ", "contacts.requested": "नयाँ सम्पर्क अनुरोध"},
}

func (pushService *Service) send(ctx context.Context, deviceIDs []string, event string, data any) error {
	database := pushService.Database.WithContext(ctx)
	// Whoever wrote or rang is not told about it on their own other devices.
	actor, conversationID, callID, video := "", "", "", false
	switch value := data.(type) {
	case call.Call:
		actor, conversationID, callID, video = value.StartedBy, value.ConversationID, value.ID, value.Video
	case map[string]any:
		callID, _ = value["call_id"].(string)
		conversationID, _ = value["conversation_id"].(string)
		var message struct{ SenderUserID, ConversationID, Kind string }
		if id, ok := value["message_id"].(string); ok {
			if err := database.Raw("SELECT sender_user_id, conversation_id, kind FROM messages WHERE id = ?", id).Scan(&message).Error; err != nil {
				return err
			}
			// Keys being passed round are not something to read.
			if message.Kind != "message" {
				return nil
			}
			actor, conversationID = message.SenderUserID, message.ConversationID
		}
	}
	var targets []struct{ DeviceID, Token, Lang string }
	err := database.Raw(`SELECT p.device_id, p.token, p.lang FROM push_tokens p
		JOIN devices d ON d.id = p.device_id AND d.status = 'active'
		WHERE p.device_id IN ? AND d.user_id <> ?
		AND EXISTS (SELECT 1 FROM sessions s WHERE s.device_id = d.id AND s.expires_at > now())`, deviceIDs, actor).Scan(&targets).Error
	if err != nil {
		return err
	}
	var failed error
	for _, target := range targets {
		text := words[target.Lang]
		if text == nil {
			text = words["ne"]
		}
		message := fcm.Message{Token: target.Token, Title: text["title"], Body: text[event],
			Data: map[string]string{"event": event, "conversation_id": conversationID}}
		// A call rings on the app's own screen, and stops when it is over.
		if event == "call.ringing" || event == "call.ended" {
			message.DataOnly, message.Expires = true, ringFor
			message.Data["call_id"], message.Data["video"] = callID, strconv.FormatBool(video)
			message.Data["title"], message.Data["body"] = message.Title, message.Body
		}
		err := pushService.Sender.Send(ctx, message)
		if errors.Is(err, fcm.ErrUnregistered) {
			err = pushService.Forget(ctx, target.DeviceID)
		}
		failed = errors.Join(failed, err)
	}
	return failed
}
