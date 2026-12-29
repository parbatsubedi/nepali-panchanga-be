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
	KindGroup  = "group"

	RoleHost   = "host"
	RoleCohost = "cohost"
	RoleMember = "member"
)

type Service struct {
	Database *gorm.DB
	Events   events.Notifier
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
func Lock(transaction *gorm.DB, conversationID, userID, strength string) (Conversation, error) {
	var conversation Conversation
	// strength is a constant chosen by the caller, never input.
	query := transaction.Raw(`SELECT c.id, c.kind, c.epoch, c.roster_version, m.role FROM conversations c
		JOIN members m ON m.conversation_id = c.id AND m.user_id = ? AND m.removed_at IS NULL
		WHERE c.id = ? FOR `+strength+` OF c`, userID, conversationID).Scan(&conversation)
	if query.Error == nil && query.RowsAffected == 0 {
		return conversation, apperr.NotFound()
	}
	return conversation, query.Error
}

// Changed records a membership change. rekey is for removals: every sender must
// then make new keys.
func Changed(transaction *gorm.DB, conversationID string, rekey bool) error {
	epoch := 0
	if rekey {
		epoch = 1
	}
	return transaction.Exec("UPDATE conversations SET roster_version = roster_version + 1, epoch = epoch + ? WHERE id = ?", epoch, conversationID).Error
}

// ChangedForUser does the same for every conversation of a user whose devices changed.
func ChangedForUser(transaction *gorm.DB, userID string, rekey bool) error {
	var ids []string
	err := transaction.Raw("SELECT conversation_id FROM members WHERE user_id = ? AND removed_at IS NULL ORDER BY conversation_id", userID).Scan(&ids).Error
	for _, id := range ids {
		if err == nil {
			err = Changed(transaction, id, rekey)
		}
	}
	return err
}

// AddMember adds or re-adds a user with the role.
func AddMember(transaction *gorm.DB, conversationID, userID, role string) error {
	return transaction.Exec(`INSERT INTO members (conversation_id, user_id, role) VALUES (?,?,?)
		ON CONFLICT (conversation_id, user_id) DO UPDATE SET role = excluded.role, removed_at = NULL, banned = false`,
		conversationID, userID, role).Error
}

// Devices lists the active devices of a conversation's members.
func Devices(database *gorm.DB, conversationID string) ([]string, error) {
	ids := []string{}
	err := database.Raw(`SELECT d.id FROM members m JOIN devices d ON d.user_id = m.user_id AND d.status = 'active'
		WHERE m.conversation_id = ? AND m.removed_at IS NULL`, conversationID).Scan(&ids).Error
	return ids, err
}

// Broadcast tells every online member device.
func (chatService *Service) Broadcast(ctx context.Context, conversationID, event string, data any) {
	if ids, err := Devices(chatService.Database.WithContext(ctx), conversationID); err == nil {
		chatService.Events.Notify(ids, event, data)
	}
}

// Typing tells the others of a direct or group conversation that the caller is
// writing. Nothing is stored. Pujas are left out: one key press would reach up to
// a thousand people.
func (chatService *Service) Typing(ctx context.Context, userID, conversationID string, active bool) error {
	var devices []string
	err := chatService.Database.WithContext(ctx).Raw(`SELECT d.id FROM members me
		JOIN conversations c ON c.id = me.conversation_id AND c.kind <> 'puja'
		JOIN members m ON m.conversation_id = me.conversation_id AND m.removed_at IS NULL AND m.user_id <> me.user_id
		JOIN devices d ON d.user_id = m.user_id AND d.status = 'active'
		WHERE me.conversation_id = ? AND me.user_id = ? AND me.removed_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM blocks b WHERE (b.blocker_id = m.user_id AND b.blocked_id = me.user_id)
			OR (b.blocker_id = me.user_id AND b.blocked_id = m.user_id))`, conversationID, userID).Scan(&devices).Error
	if err != nil || len(devices) == 0 {
		return err
	}
	chatService.Events.Notify(devices, "typing", map[string]any{"conversation_id": conversationID, "user_id": userID, "active": active})
	return nil
}

// Blocked reports whether either user has blocked the other.
func Blocked(database *gorm.DB, userID, otherUserID string) (bool, error) {
	var blocked bool
	err := database.Raw(`SELECT EXISTS (SELECT 1 FROM blocks WHERE (blocker_id = ? AND blocked_id = ?)
		OR (blocker_id = ? AND blocked_id = ?))`, userID, otherUserID, otherUserID, userID).Scan(&blocked).Error
	return blocked, err
}

// UserID finds a user by exact username or mobile number.
func UserID(database *gorm.DB, identifier string) (string, error) {
	var id string
	query := database.Raw("SELECT id FROM users WHERE username = lower(?) OR phone = ?", identifier, identifier).Scan(&id)
	if query.Error == nil && query.RowsAffected == 0 {
		return "", apperr.NotFound()
	}
	return id, query.Error
}

// Direct returns the one conversation between the caller and another user.
func (chatService *Service) Direct(ctx context.Context, caller identity.Session, identifier string) (Conversation, error) {
	var conversation Conversation
	err := chatService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		other, err := UserID(transaction, identifier)
		if err != nil {
			return err
		}
		if other == caller.UserID {
			return apperr.Invalid("Choose another user")
		}
		if blocked, err := Blocked(transaction, caller.UserID, other); err != nil {
			return err
		} else if blocked {
			return apperr.NotFound()
		}
		key := min(caller.UserID, other) + ":" + max(caller.UserID, other)
		err = transaction.Exec("INSERT INTO conversations (id, kind, direct_key) VALUES (?, 'direct', ?) ON CONFLICT (direct_key) DO NOTHING", rand.Text(), key).Error
		if err != nil {
			return err
		}
		var id string
		if err := transaction.Raw("SELECT id FROM conversations WHERE direct_key = ?", key).Scan(&id).Error; err != nil {
			return err
		}
		for _, user := range []string{caller.UserID, other} {
			if err := AddMember(transaction, id, user, RoleMember); err != nil {
				return err
			}
		}
		conversation, err = Lock(transaction, id, caller.UserID, "SHARE")
		return err
	})
	return conversation, err
}

func (chatService *Service) List(ctx context.Context, userID string) ([]Conversation, error) {
	list := []Conversation{}
	err := chatService.Database.WithContext(ctx).Raw(`SELECT c.id, c.kind, c.epoch, c.roster_version, m.role FROM members m
		JOIN conversations c ON c.id = m.conversation_id WHERE m.user_id = ? AND m.removed_at IS NULL ORDER BY c.id`, userID).Scan(&list).Error
	return list, err
}

type Member struct {
	UserID          string             `json:"user_id"`
	Username        string             `json:"username"`
	FullName        string             `json:"full_name"`
	Initials        string             `json:"initials" gorm:"-"`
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
func (chatService *Service) Roster(ctx context.Context, userID, conversationID string) (Roster, error) {
	var roster Roster
	err := chatService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) (err error) {
		if roster.Conversation, err = Lock(transaction, conversationID, userID, "SHARE"); err != nil {
			return err
		}
		err = transaction.Raw(`SELECT u.id AS user_id, u.username, u.full_name, m.role, u.identity_key, u.identity_version FROM members m
			JOIN users u ON u.id = m.user_id WHERE m.conversation_id = ? AND m.removed_at IS NULL ORDER BY u.username`, conversationID).Scan(&roster.Members).Error
		if err != nil {
			return err
		}
		var devices []*identity.Device
		err = transaction.Raw(`SELECT d.id, d.user_id, d.name, d.signing_key, d.dh_key, d.identity_signature, d.status, d.created_at
			FROM members m JOIN devices d ON d.user_id = m.user_id AND d.status = 'active'
			WHERE m.conversation_id = ? AND m.removed_at IS NULL ORDER BY d.created_at`, conversationID).Scan(&devices).Error
		if err != nil {
			return err
		}
		byUser := map[string]*Member{}
		for _, member := range roster.Members {
			member.Initials = identity.Initials(member.FullName, member.Username)
			byUser[member.UserID] = member
		}
		for _, device := range devices {
			if member := byUser[device.UserID]; member != nil {
				member.Devices = append(member.Devices, device)
			}
		}
		return nil
	})
	return roster, err
}

// Block stops a user from opening or using a direct conversation with the caller.
func (chatService *Service) Block(ctx context.Context, userID, targetID string, block bool) error {
	database := chatService.Database.WithContext(ctx)
	if !block {
		return database.Exec("DELETE FROM blocks WHERE blocker_id = ? AND blocked_id = ?", userID, targetID).Error
	}
	err := database.Exec(`DELETE FROM contacts WHERE (requester_id = ? AND addressee_id = ?)
		OR (requester_id = ? AND addressee_id = ?)`, userID, targetID, targetID, userID).Error
	if err != nil {
		return err
	}
	return database.Exec("INSERT INTO blocks (blocker_id, blocked_id) SELECT ?, id FROM users WHERE id = ? AND id <> ? ON CONFLICT DO NOTHING",
		userID, targetID, userID).Error
}
