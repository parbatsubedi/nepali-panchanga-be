// Package call starts audio and video calls and admits devices to them. There is
// no time limit. Media is encrypted by the apps before it reaches the media server.
package call

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/livekit"
)

type Call struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	Video          bool      `json:"video"`
	Status         string    `json:"status"`
	StartedBy      string    `json:"started_by"`
	StartedAt      time.Time `json:"started_at"`
}

// Ticket is what the app hands to the LiveKit SDK.
type Ticket struct {
	Call       Call   `json:"call"`
	URL        string `json:"url"`
	Token      string `json:"token"`
	CanPublish bool   `json:"can_publish"`
	// Epoch tells the app which media keys to use.
	Epoch int64 `json:"epoch"`
}

type Service struct {
	Database *gorm.DB
	Chat     *chat.Service
	Media    *livekit.Client // nil when LiveKit is not configured
}

const columns = "id, conversation_id, video, status, started_by, started_at"

func (callService *Service) enabled() error {
	if callService.Media == nil {
		return apperr.New(http.StatusServiceUnavailable, "CALLS_DISABLED", "Calls are not configured")
	}
	return nil
}

func active(database *gorm.DB, conversationID string) (Call, bool, error) {
	var call Call
	query := database.Raw("SELECT "+columns+" FROM calls WHERE conversation_id = ? AND status = 'active'", conversationID).Scan(&call)
	return call, query.RowsAffected > 0, query.Error
}

// allowed checks that the user may use the conversation right now.
func allowed(transaction *gorm.DB, conversationID, userID string) (chat.Conversation, error) {
	conversation, err := chat.Lock(transaction, conversationID, userID, "SHARE")
	if err != nil || conversation.Kind != chat.KindDirect {
		return conversation, err
	}
	var blocked bool
	err = transaction.Raw(`SELECT EXISTS (SELECT 1 FROM members m JOIN blocks b
		ON (b.blocker_id = m.user_id AND b.blocked_id = ?) OR (b.blocker_id = ? AND b.blocked_id = m.user_id)
		WHERE m.conversation_id = ?)`, userID, userID, conversationID).Scan(&blocked).Error
	if err == nil && blocked {
		err = apperr.Forbidden("This user cannot be called")
	}
	return conversation, err
}

// hosts reports whether the role runs the conversation. Both sides of a direct one do.
func hosts(conversation chat.Conversation) bool {
	return conversation.Kind == chat.KindDirect || conversation.Role == chat.RoleHost || conversation.Role == chat.RoleCohost
}

// participates reports whether the user may start a call and be on camera: anyone
// in a direct chat or a group, but only the hosts of a puja.
func participates(conversation chat.Conversation) bool {
	return conversation.Kind == chat.KindGroup || hosts(conversation)
}

// Start rings a conversation, or returns the call already running. In a puja
// only a host starts one.
func (callService *Service) Start(ctx context.Context, caller identity.Session, conversationID string, video bool) (Call, error) {
	if err := callService.enabled(); err != nil {
		return Call{}, err
	}
	var call Call
	started := false
	err := callService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		conversation, err := allowed(transaction, conversationID, caller.UserID)
		if err != nil {
			return err
		}
		if !participates(conversation) {
			return apperr.Forbidden("Only a host can start the call")
		}
		id := rand.Text()
		query := transaction.Exec(`INSERT INTO calls (id, conversation_id, video, status, started_by) VALUES (?,?,?,'active',?)
			ON CONFLICT (conversation_id) WHERE status = 'active' DO NOTHING`, id, conversationID, video, caller.UserID)
		if query.Error != nil {
			return query.Error
		}
		started = query.RowsAffected > 0
		call, _, err = active(transaction, conversationID)
		return err
	})
	if err != nil {
		return Call{}, err
	}
	if err := callService.Media.CreateRoom(ctx, call.ID); err != nil {
		return Call{}, err
	}
	if started {
		callService.Chat.Broadcast(ctx, conversationID, "call.ringing", call)
	}
	return call, nil
}

func (callService *Service) Active(ctx context.Context, userID, conversationID string) (*Call, error) {
	database := callService.Database.WithContext(ctx)
	if _, err := allowed(database, conversationID, userID); err != nil {
		return nil, err
	}
	call, ok, err := active(database, conversationID)
	if !ok {
		return nil, err
	}
	return &call, err
}

func find(transaction *gorm.DB, callID string) (Call, error) {
	var call Call
	query := transaction.Raw("SELECT "+columns+" FROM calls WHERE id = ? AND status = 'active'", callID).Scan(&call)
	if query.Error == nil && query.RowsAffected == 0 {
		return call, apperr.NotFound()
	}
	return call, query.Error
}

// Join mints a short-lived token for this device.
func (callService *Service) Join(ctx context.Context, caller identity.Session, callID string) (Ticket, error) {
	if err := callService.enabled(); err != nil {
		return Ticket{}, err
	}
	var ticket Ticket
	err := callService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) (err error) {
		if ticket.Call, err = find(transaction, callID); err != nil {
			return err
		}
		conversation, err := allowed(transaction, ticket.Call.ConversationID, caller.UserID)
		if err != nil {
			return err
		}
		ticket.Epoch, ticket.CanPublish = conversation.Epoch, participates(conversation)
		if !ticket.CanPublish {
			err = transaction.Raw("SELECT attendees_can_publish FROM pujas WHERE id = ?", conversation.ID).Scan(&ticket.CanPublish).Error
		}
		return err
	})
	if err != nil {
		return Ticket{}, err
	}
	if err := callService.Media.CreateRoom(ctx, callID); err != nil {
		return Ticket{}, err
	}
	ticket.URL = callService.Media.URL
	ticket.Token, err = callService.Media.JoinToken(callID, caller.DeviceID, ticket.CanPublish)
	return ticket, err
}

// End closes the call for everyone.
func (callService *Service) End(ctx context.Context, caller identity.Session, callID string) error {
	var call Call
	err := callService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) (err error) {
		if call, err = find(transaction, callID); err != nil {
			return err
		}
		conversation, err := chat.Lock(transaction, call.ConversationID, caller.UserID, "SHARE")
		if err != nil {
			return err
		}
		if !hosts(conversation) && call.StartedBy != caller.UserID {
			return apperr.Forbidden("Only a host can end the call")
		}
		return nil
	})
	if err != nil {
		return err
	}
	callService.EndAll(ctx, call.ConversationID)
	return nil
}

// Decline tells the others that this user will not answer.
func (callService *Service) Decline(ctx context.Context, caller identity.Session, callID string) error {
	database := callService.Database.WithContext(ctx)
	call, err := find(database, callID)
	if err != nil {
		return err
	}
	conversation, err := allowed(database, call.ConversationID, caller.UserID)
	if err != nil {
		return err
	}
	// With only two people, a "no" is the end of the call.
	if conversation.Kind == chat.KindDirect {
		callService.EndAll(ctx, call.ConversationID)
		return nil
	}
	callService.Chat.Broadcast(ctx, call.ConversationID, "call.declined", map[string]any{"call_id": callID, "user_id": caller.UserID})
	return nil
}

// Leave records that this device hung up, which ends a chat or group call that
// has fewer than two people left in it.
func (callService *Service) Leave(ctx context.Context, caller identity.Session, callID string) error {
	if err := callService.enabled(); err != nil {
		return err
	}
	database := callService.Database.WithContext(ctx)
	call, err := find(database, callID)
	if err != nil {
		return err
	}
	if _, err := allowed(database, call.ConversationID, caller.UserID); err != nil {
		return err
	}
	present, err := callService.Media.Participants(ctx, callID)
	if err != nil {
		return err
	}
	return callService.settle(ctx, call, caller.DeviceID, present)
}

// Left does the same for a device that LiveKit lost without being told: a closed
// tab or a dead network.
func (callService *Service) Left(ctx context.Context, callID, deviceID string) error {
	var call Call
	query := callService.Database.WithContext(ctx).Raw("SELECT "+columns+" FROM calls WHERE id = ? AND status = 'active'", callID).Scan(&call)
	if query.Error != nil || query.RowsAffected == 0 {
		return query.Error
	}
	present, err := callService.Media.Participants(ctx, callID)
	// A device that is connected again has not left.
	if err != nil || slices.Contains(present, deviceID) {
		return err
	}
	return callService.settle(ctx, call, deviceID, present)
}

// settle ends the call when the leaver leaves fewer than two behind. A puja goes
// on: its host may well wait alone.
func (callService *Service) settle(ctx context.Context, call Call, leaver string, present []string) error {
	var kind string
	err := callService.Database.WithContext(ctx).Raw("SELECT kind FROM conversations WHERE id = ?", call.ConversationID).Scan(&kind).Error
	if err != nil || kind == chat.KindPuja {
		return err
	}
	others := slices.DeleteFunc(present, func(device string) bool { return device == leaver })
	if len(others) < 2 {
		callService.EndAll(ctx, call.ConversationID)
	}
	return nil
}

// EndAll ends whatever call a conversation has.
func (callService *Service) EndAll(ctx context.Context, conversationID string) {
	var ids []string
	err := callService.Database.WithContext(ctx).Raw(`UPDATE calls SET status = 'ended', ended_at = now()
		WHERE conversation_id = ? AND status = 'active' RETURNING id`, conversationID).Scan(&ids).Error
	if err != nil {
		slog.Error("end call", "error", err)
		return
	}
	for _, id := range ids {
		if callService.Media != nil {
			if err := callService.Media.DeleteRoom(ctx, id); err != nil {
				slog.Error("delete room", "error", err)
			}
		}
		callService.Chat.Broadcast(ctx, conversationID, "call.ended", map[string]any{"call_id": id, "conversation_id": conversationID})
	}
}

// RemoveUser disconnects a user's devices from a conversation's call.
func (callService *Service) RemoveUser(ctx context.Context, conversationID, userID string) {
	var devices []string
	if err := callService.Database.WithContext(ctx).Raw("SELECT id FROM devices WHERE user_id = ?", userID).Scan(&devices).Error; err != nil {
		slog.Error("list devices", "error", err)
		return
	}
	callService.remove(ctx, conversationID, devices)
}

// RemoveDevices disconnects revoked devices from every call of their user.
func (callService *Service) RemoveDevices(ctx context.Context, userID string, deviceIDs []string) {
	var conversations []string
	err := callService.Database.WithContext(ctx).Raw(`SELECT c.conversation_id FROM calls c JOIN members m ON m.conversation_id = c.conversation_id
		WHERE c.status = 'active' AND m.user_id = ?`, userID).Scan(&conversations).Error
	if err != nil {
		slog.Error("list calls", "error", err)
		return
	}
	for _, id := range conversations {
		callService.remove(ctx, id, deviceIDs)
	}
}

func (callService *Service) remove(ctx context.Context, conversationID string, deviceIDs []string) {
	call, ok, err := active(callService.Database.WithContext(ctx), conversationID)
	if err != nil || !ok || callService.Media == nil {
		return
	}
	for _, device := range deviceIDs {
		if err := callService.Media.RemoveParticipant(ctx, call.ID, device); err != nil {
			slog.Error("remove participant", "error", err)
		}
	}
}

// Joined rechecks a device when LiveKit says it connected: a token stays valid for
// a few minutes after its holder may have been removed.
func (callService *Service) Joined(ctx context.Context, callID, deviceID string) error {
	var ok bool
	err := callService.Database.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM calls c
		JOIN members m ON m.conversation_id = c.conversation_id AND m.removed_at IS NULL
		JOIN devices d ON d.user_id = m.user_id AND d.status = 'active'
		WHERE c.id = ? AND c.status = 'active' AND d.id = ?)`, callID, deviceID).Scan(&ok).Error
	if err != nil || ok {
		return err
	}
	return callService.Media.RemoveParticipant(ctx, callID, deviceID)
}
