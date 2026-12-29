// Package chat owns conversations, their members and the relay of encrypted messages.
package chat

import (
	"context"
	"crypto/rand"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/events"
)

const (
	KindDirect = "direct"
	KindPuja   = "puja"

	RoleHost   = "host"
	RoleCohost = "cohost"
	RoleMember = "member"
)

type Service struct {
	DB     *gorm.DB
	Events events.Notifier
}

type Conversation struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Epoch         int64  `json:"epoch"`
	RosterVersion int64  `json:"roster_version"`
	Role          string `json:"role"`
}

// Lock reads a conversation the user belongs to and locks its row. Sending takes
// "SHARE" and membership changes "UPDATE", so a removed member gets nothing
// accepted after the removal.
func Lock(tx *gorm.DB, conversationID, userID, strength string) (Conversation, error) {
	var c Conversation
	// strength is a constant chosen by the caller, never input.
	res := tx.Raw(`SELECT c.id, c.kind, c.epoch, c.roster_version, m.role FROM conversations c
		JOIN members m ON m.conversation_id = c.id AND m.user_id = ? AND m.removed_at IS NULL
		WHERE c.id = ? FOR `+strength+` OF c`, userID, conversationID).Scan(&c)
	if res.Error == nil && res.RowsAffected == 0 {
		return c, apperr.NotFound()
	}
	return c, res.Error
}

// Changed records a membership change. rekey is for removals: every sender must
// then make new keys.
func Changed(tx *gorm.DB, conversationID string, rekey bool) error {
	epoch := 0
	if rekey {
		epoch = 1
	}
	return tx.Exec("UPDATE conversations SET roster_version = roster_version + 1, epoch = epoch + ? WHERE id = ?", epoch, conversationID).Error
}

// ChangedForUser does the same for every conversation of a user whose devices changed.
func ChangedForUser(tx *gorm.DB, userID string, rekey bool) error {
	var ids []string
	err := tx.Raw("SELECT conversation_id FROM members WHERE user_id = ? AND removed_at IS NULL ORDER BY conversation_id", userID).Scan(&ids).Error
	for _, id := range ids {
		if err == nil {
			err = Changed(tx, id, rekey)
		}
	}
	return err
}

// AddMember adds or re-adds a user with the role.
func AddMember(tx *gorm.DB, conversationID, userID, role string) error {
	return tx.Exec(`INSERT INTO members (conversation_id, user_id, role) VALUES (?,?,?)
		ON CONFLICT (conversation_id, user_id) DO UPDATE SET role = excluded.role, removed_at = NULL, banned = false`,
		conversationID, userID, role).Error
}

// Devices lists the active devices of a conversation's members.
func Devices(db *gorm.DB, conversationID string) ([]string, error) {
	ids := []string{}
	err := db.Raw(`SELECT d.id FROM members m JOIN devices d ON d.user_id = m.user_id AND d.status = 'active'
		WHERE m.conversation_id = ? AND m.removed_at IS NULL`, conversationID).Scan(&ids).Error
	return ids, err
}

// Broadcast tells every online member device.
func (s *Service) Broadcast(ctx context.Context, conversationID, event string, data any) {
	if ids, err := Devices(s.DB.WithContext(ctx), conversationID); err == nil {
		s.Events.Notify(ids, event, data)
	}
}

// Blocked reports whether either user has blocked the other.
func Blocked(db *gorm.DB, a, b string) (bool, error) {
	var blocked bool
	err := db.Raw(`SELECT EXISTS (SELECT 1 FROM blocks WHERE (blocker_id = ? AND blocked_id = ?)
		OR (blocker_id = ? AND blocked_id = ?))`, a, b, b, a).Scan(&blocked).Error
	return blocked, err
}

// UserID finds a user by exact username or mobile number.
func UserID(db *gorm.DB, identifier string) (string, error) {
	var id string
	res := db.Raw("SELECT id FROM users WHERE username = lower(?) OR phone = ?", identifier, identifier).Scan(&id)
	if res.Error == nil && res.RowsAffected == 0 {
		return "", apperr.NotFound()
	}
	return id, res.Error
}

// Direct returns the one conversation between the caller and another user.
func (s *Service) Direct(ctx context.Context, by identity.Session, identifier string) (Conversation, error) {
	var c Conversation
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		other, err := UserID(tx, identifier)
		if err != nil {
			return err
		}
		if other == by.UserID {
			return apperr.Invalid("Choose another user")
		}
		if blocked, err := Blocked(tx, by.UserID, other); err != nil {
			return err
		} else if blocked {
			return apperr.NotFound()
		}
		key := min(by.UserID, other) + ":" + max(by.UserID, other)
		err = tx.Exec("INSERT INTO conversations (id, kind, direct_key) VALUES (?, 'direct', ?) ON CONFLICT (direct_key) DO NOTHING", rand.Text(), key).Error
		if err != nil {
			return err
		}
		var id string
		if err := tx.Raw("SELECT id FROM conversations WHERE direct_key = ?", key).Scan(&id).Error; err != nil {
			return err
		}
		for _, user := range []string{by.UserID, other} {
			if err := AddMember(tx, id, user, RoleMember); err != nil {
				return err
			}
		}
		c, err = Lock(tx, id, by.UserID, "SHARE")
		return err
	})
	return c, err
}

func (s *Service) List(ctx context.Context, userID string) ([]Conversation, error) {
	list := []Conversation{}
	err := s.DB.WithContext(ctx).Raw(`SELECT c.id, c.kind, c.epoch, c.roster_version, m.role FROM members m
		JOIN conversations c ON c.id = m.conversation_id WHERE m.user_id = ? AND m.removed_at IS NULL ORDER BY c.id`, userID).Scan(&list).Error
	return list, err
}

type Member struct {
	UserID          string             `json:"user_id"`
	Username        string             `json:"username"`
	Role            string             `json:"role"`
	IdentityKey     []byte             `json:"identity_key"`
	IdentityVersion int                `json:"identity_version"`
	Devices         []*identity.Device `json:"devices" gorm:"-"`
}

type Roster struct {
	Conversation
	Members []*Member `json:"members"`
}

// Roster is what a client checks before it shares keys: who is in, with which keys.
func (s *Service) Roster(ctx context.Context, userID, conversationID string) (Roster, error) {
	var r Roster
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		if r.Conversation, err = Lock(tx, conversationID, userID, "SHARE"); err != nil {
			return err
		}
		err = tx.Raw(`SELECT u.id AS user_id, u.username, m.role, u.identity_key, u.identity_version FROM members m
			JOIN users u ON u.id = m.user_id WHERE m.conversation_id = ? AND m.removed_at IS NULL ORDER BY u.username`, conversationID).Scan(&r.Members).Error
		if err != nil {
			return err
		}
		var devices []*identity.Device
		err = tx.Raw(`SELECT d.id, d.user_id, d.name, d.signing_key, d.dh_key, d.identity_signature, d.status, d.created_at
			FROM members m JOIN devices d ON d.user_id = m.user_id AND d.status = 'active'
			WHERE m.conversation_id = ? AND m.removed_at IS NULL ORDER BY d.created_at`, conversationID).Scan(&devices).Error
		if err != nil {
			return err
		}
		byUser := map[string]*Member{}
		for _, m := range r.Members {
			byUser[m.UserID] = m
		}
		for _, d := range devices {
			if m := byUser[d.UserID]; m != nil {
				m.Devices = append(m.Devices, d)
			}
		}
		return nil
	})
	return r, err
}

// Block stops a user from opening or using a direct conversation with the caller.
func (s *Service) Block(ctx context.Context, userID, targetID string, block bool) error {
	db := s.DB.WithContext(ctx)
	if !block {
		return db.Exec("DELETE FROM blocks WHERE blocker_id = ? AND blocked_id = ?", userID, targetID).Error
	}
	return db.Exec("INSERT INTO blocks (blocker_id, blocked_id) SELECT ?, id FROM users WHERE id = ? AND id <> ? ON CONFLICT DO NOTHING",
		userID, targetID, userID).Error
}
