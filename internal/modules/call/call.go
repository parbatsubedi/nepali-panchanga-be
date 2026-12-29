// Package call starts audio and video calls and admits devices to them. There is
// no time limit. Media is encrypted by the apps before it reaches the media server.
package call

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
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
	DB    *gorm.DB
	Chat  *chat.Service
	Media *livekit.Client // nil when LiveKit is not configured
}

const columns = "id, conversation_id, video, status, started_by, started_at"

func (s *Service) enabled() error {
	if s.Media == nil {
		return apperr.New(http.StatusServiceUnavailable, "CALLS_DISABLED", "Calls are not configured")
	}
	return nil
}

func active(db *gorm.DB, conversationID string) (Call, bool, error) {
	var c Call
	res := db.Raw("SELECT "+columns+" FROM calls WHERE conversation_id = ? AND status = 'active'", conversationID).Scan(&c)
	return c, res.RowsAffected > 0, res.Error
}

// allowed checks that the user may use the conversation right now.
func allowed(tx *gorm.DB, conversationID, userID string) (chat.Conversation, error) {
	c, err := chat.Lock(tx, conversationID, userID, "SHARE")
	if err != nil || c.Kind != chat.KindDirect {
		return c, err
	}
	var blocked bool
	err = tx.Raw(`SELECT EXISTS (SELECT 1 FROM members m JOIN blocks b
		ON (b.blocker_id = m.user_id AND b.blocked_id = ?) OR (b.blocker_id = ? AND b.blocked_id = m.user_id)
		WHERE m.conversation_id = ?)`, userID, userID, conversationID).Scan(&blocked).Error
	if err == nil && blocked {
		err = apperr.Forbidden("This user cannot be called")
	}
	return c, err
}

func hosts(c chat.Conversation) bool {
	return c.Kind == chat.KindDirect || c.Role == chat.RoleHost || c.Role == chat.RoleCohost
}

// Start rings a conversation, or returns the call already running. In a puja
// only a host starts one.
func (s *Service) Start(ctx context.Context, by identity.Session, conversationID string, video bool) (Call, error) {
	if err := s.enabled(); err != nil {
		return Call{}, err
	}
	var call Call
	started := false
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c, err := allowed(tx, conversationID, by.UserID)
		if err != nil {
			return err
		}
		if !hosts(c) {
			return apperr.Forbidden("Only a host can start the call")
		}
		id := rand.Text()
		res := tx.Exec(`INSERT INTO calls (id, conversation_id, video, status, started_by) VALUES (?,?,?,'active',?)
			ON CONFLICT (conversation_id) WHERE status = 'active' DO NOTHING`, id, conversationID, video, by.UserID)
		if res.Error != nil {
			return res.Error
		}
		started = res.RowsAffected > 0
		call, _, err = active(tx, conversationID)
		return err
	})
	if err != nil {
		return Call{}, err
	}
	if err := s.Media.CreateRoom(ctx, call.ID); err != nil {
		return Call{}, err
	}
	if started {
		s.Chat.Broadcast(ctx, conversationID, "call.ringing", call)
	}
	return call, nil
}

func (s *Service) Active(ctx context.Context, userID, conversationID string) (*Call, error) {
	db := s.DB.WithContext(ctx)
	if _, err := allowed(db, conversationID, userID); err != nil {
		return nil, err
	}
	c, ok, err := active(db, conversationID)
	if !ok {
		return nil, err
	}
	return &c, err
}

func find(tx *gorm.DB, callID string) (Call, error) {
	var c Call
	res := tx.Raw("SELECT "+columns+" FROM calls WHERE id = ? AND status = 'active'", callID).Scan(&c)
	if res.Error == nil && res.RowsAffected == 0 {
		return c, apperr.NotFound()
	}
	return c, res.Error
}

// Join mints a short-lived token for this device.
func (s *Service) Join(ctx context.Context, by identity.Session, callID string) (Ticket, error) {
	if err := s.enabled(); err != nil {
		return Ticket{}, err
	}
	var t Ticket
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		if t.Call, err = find(tx, callID); err != nil {
			return err
		}
		c, err := allowed(tx, t.Call.ConversationID, by.UserID)
		if err != nil {
			return err
		}
		t.Epoch, t.CanPublish = c.Epoch, hosts(c)
		if !t.CanPublish {
			err = tx.Raw("SELECT attendees_can_publish FROM pujas WHERE id = ?", c.ID).Scan(&t.CanPublish).Error
		}
		return err
	})
	if err != nil {
		return Ticket{}, err
	}
	if err := s.Media.CreateRoom(ctx, callID); err != nil {
		return Ticket{}, err
	}
	t.URL = s.Media.URL
	t.Token, err = s.Media.JoinToken(callID, by.DeviceID, t.CanPublish)
	return t, err
}

// End closes the call for everyone.
func (s *Service) End(ctx context.Context, by identity.Session, callID string) error {
	var call Call
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		if call, err = find(tx, callID); err != nil {
			return err
		}
		c, err := chat.Lock(tx, call.ConversationID, by.UserID, "SHARE")
		if err != nil {
			return err
		}
		if !hosts(c) {
			return apperr.Forbidden("Only a host can end the call")
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.EndAll(ctx, call.ConversationID)
	return nil
}

// Decline tells the others that this user will not answer.
func (s *Service) Decline(ctx context.Context, by identity.Session, callID string) error {
	db := s.DB.WithContext(ctx)
	call, err := find(db, callID)
	if err != nil {
		return err
	}
	if _, err := allowed(db, call.ConversationID, by.UserID); err != nil {
		return err
	}
	s.Chat.Broadcast(ctx, call.ConversationID, "call.declined", map[string]any{"call_id": callID, "user_id": by.UserID})
	return nil
}

// EndAll ends whatever call a conversation has.
func (s *Service) EndAll(ctx context.Context, conversationID string) {
	var ids []string
	err := s.DB.WithContext(ctx).Raw(`UPDATE calls SET status = 'ended', ended_at = now()
		WHERE conversation_id = ? AND status = 'active' RETURNING id`, conversationID).Scan(&ids).Error
	if err != nil {
		slog.Error("end call", "error", err)
		return
	}
	for _, id := range ids {
		if s.Media != nil {
			if err := s.Media.DeleteRoom(ctx, id); err != nil {
				slog.Error("delete room", "error", err)
			}
		}
		s.Chat.Broadcast(ctx, conversationID, "call.ended", map[string]any{"call_id": id, "conversation_id": conversationID})
	}
}

// RemoveUser disconnects a user's devices from a conversation's call.
func (s *Service) RemoveUser(ctx context.Context, conversationID, userID string) {
	var devices []string
	if err := s.DB.WithContext(ctx).Raw("SELECT id FROM devices WHERE user_id = ?", userID).Scan(&devices).Error; err != nil {
		slog.Error("list devices", "error", err)
		return
	}
	s.remove(ctx, conversationID, devices)
}

// RemoveDevices disconnects revoked devices from every call of their user.
func (s *Service) RemoveDevices(ctx context.Context, userID string, deviceIDs []string) {
	var conversations []string
	err := s.DB.WithContext(ctx).Raw(`SELECT c.conversation_id FROM calls c JOIN members m ON m.conversation_id = c.conversation_id
		WHERE c.status = 'active' AND m.user_id = ?`, userID).Scan(&conversations).Error
	if err != nil {
		slog.Error("list calls", "error", err)
		return
	}
	for _, id := range conversations {
		s.remove(ctx, id, deviceIDs)
	}
}

func (s *Service) remove(ctx context.Context, conversationID string, deviceIDs []string) {
	call, ok, err := active(s.DB.WithContext(ctx), conversationID)
	if err != nil || !ok || s.Media == nil {
		return
	}
	for _, device := range deviceIDs {
		if err := s.Media.RemoveParticipant(ctx, call.ID, device); err != nil {
			slog.Error("remove participant", "error", err)
		}
	}
}

// Joined rechecks a device when LiveKit says it connected: a token stays valid for
// a few minutes after its holder may have been removed.
func (s *Service) Joined(ctx context.Context, callID, deviceID string) error {
	var ok bool
	err := s.DB.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM calls c
		JOIN members m ON m.conversation_id = c.conversation_id AND m.removed_at IS NULL
		JOIN devices d ON d.user_id = m.user_id AND d.status = 'active'
		WHERE c.id = ? AND c.status = 'active' AND d.id = ?)`, callID, deviceID).Scan(&ok).Error
	if err != nil || ok {
		return err
	}
	return s.Media.RemoveParticipant(ctx, callID, deviceID)
}
