// Package puja runs the organiser's events. A puja is a group conversation with a
// schedule, roles and invite codes.
package puja

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"strings"
	"time"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/events"
)

const (
	defaultMembers = 100
	maxMembers     = 1000

	StatusScheduled = "scheduled"
	StatusLive      = "live"
	StatusEnded     = "ended"
)

type Puja struct {
	ID                  string    `json:"id"`
	Title               string    `json:"title"`
	Description         string    `json:"description"`
	StartsAt            time.Time `json:"starts_at"`
	Status              string    `json:"status"`
	MaxMembers          int       `json:"max_members"`
	AttendeesCanPublish bool      `json:"attendees_can_publish"`
	Role                string    `json:"role,omitempty"`
}

// Input is what a host sets. A nil field is left as it is on update.
type Input struct {
	Title               *string    `json:"title"`
	Description         *string    `json:"description"`
	StartsAt            *time.Time `json:"starts_at"`
	Status              *string    `json:"status"`
	MaxMembers          *int       `json:"max_members"`
	AttendeesCanPublish *bool      `json:"attendees_can_publish"`
}

func (input Input) apply(event *Puja) error {
	if input.Title != nil {
		event.Title = strings.TrimSpace(*input.Title)
	}
	if input.Description != nil {
		event.Description = *input.Description
	}
	if input.StartsAt != nil {
		event.StartsAt = input.StartsAt.UTC()
	}
	if input.Status != nil {
		event.Status = *input.Status
	}
	if input.MaxMembers != nil {
		event.MaxMembers = *input.MaxMembers
	}
	if input.AttendeesCanPublish != nil {
		event.AttendeesCanPublish = *input.AttendeesCanPublish
	}
	switch {
	case event.Title == "" || len(event.Title) > 200 || len(event.Description) > 5000 || event.StartsAt.IsZero():
		return apperr.Invalid("A puja needs a title and starts_at")
	case event.MaxMembers < 2 || event.MaxMembers > maxMembers:
		return apperr.Invalid("max_members must be 2 to 1000")
	case event.Status != StatusScheduled && event.Status != StatusLive && event.Status != StatusEnded:
		return apperr.Invalid("status must be scheduled, live or ended")
	}
	return nil
}

type Service struct {
	Database *gorm.DB
	Chat     *chat.Service
	Events   events.Notifier
	// Removed drops a user from running calls; Ended closes them.
	Removed func(ctx context.Context, conversationID, userID string)
	Ended   func(ctx context.Context, conversationID string)
}

const columns = "p.id, p.title, p.description, p.starts_at, p.status, p.max_members, p.attendees_can_publish, m.role"

func get(transaction *gorm.DB, pujaID, userID string) (Puja, error) {
	var event Puja
	query := transaction.Raw("SELECT "+columns+` FROM pujas p JOIN members m ON m.conversation_id = p.id
		AND m.user_id = ? AND m.removed_at IS NULL WHERE p.id = ?`, userID, pujaID).Scan(&event)
	if query.Error == nil && query.RowsAffected == 0 {
		return event, apperr.NotFound()
	}
	return event, query.Error
}

func manages(role string) bool { return role == chat.RoleHost || role == chat.RoleCohost }

// manage locks the puja for a change and requires one of its hosts.
func manage(transaction *gorm.DB, pujaID, userID string) (Puja, error) {
	conversation, err := chat.Lock(transaction, pujaID, userID, "UPDATE")
	if err != nil {
		return Puja{}, err
	}
	if !manages(conversation.Role) {
		return Puja{}, apperr.Forbidden("Only a host can do this")
	}
	return get(transaction, pujaID, userID)
}

func (pujaService *Service) Create(ctx context.Context, caller identity.Session, input Input) (Puja, error) {
	event := Puja{ID: rand.Text(), Status: StatusScheduled, MaxMembers: defaultMembers, Role: chat.RoleHost}
	input.Status = nil
	if err := input.apply(&event); err != nil {
		return Puja{}, err
	}
	err := pujaService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("INSERT INTO conversations (id, kind) VALUES (?, 'puja')", event.ID).Error; err != nil {
			return err
		}
		err := transaction.Exec(`INSERT INTO pujas (id, title, description, starts_at, status, max_members, attendees_can_publish)
			VALUES (?,?,?,?,?,?,?)`, event.ID, event.Title, event.Description, event.StartsAt, event.Status, event.MaxMembers, event.AttendeesCanPublish).Error
		if err != nil {
			return err
		}
		return chat.AddMember(transaction, event.ID, caller.UserID, chat.RoleHost)
	})
	return event, err
}

func (pujaService *Service) List(ctx context.Context, userID string) ([]Puja, error) {
	list := []Puja{}
	err := pujaService.Database.WithContext(ctx).Raw("SELECT "+columns+` FROM pujas p JOIN members m ON m.conversation_id = p.id
		AND m.user_id = ? AND m.removed_at IS NULL ORDER BY p.starts_at DESC`, userID).Scan(&list).Error
	return list, err
}

func (pujaService *Service) Get(ctx context.Context, userID, pujaID string) (Puja, error) {
	return get(pujaService.Database.WithContext(ctx), pujaID, userID)
}

func (pujaService *Service) Update(ctx context.Context, caller identity.Session, pujaID string, input Input) (Puja, error) {
	var event Puja
	err := pujaService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) (err error) {
		if event, err = manage(transaction, pujaID, caller.UserID); err != nil {
			return err
		}
		if err := input.apply(&event); err != nil {
			return err
		}
		return transaction.Exec(`UPDATE pujas SET title = ?, description = ?, starts_at = ?, status = ?, max_members = ?,
			attendees_can_publish = ? WHERE id = ?`, event.Title, event.Description, event.StartsAt, event.Status, event.MaxMembers, event.AttendeesCanPublish, event.ID).Error
	})
	if err != nil {
		return Puja{}, err
	}
	if event.Status == StatusEnded && pujaService.Ended != nil {
		pujaService.Ended(ctx, event.ID)
	}
	pujaService.Chat.Broadcast(ctx, event.ID, "puja.changed", map[string]any{"id": event.ID, "status": event.Status})
	return event, nil
}

// join adds a user within the size limit. The caller holds the conversation lock.
func join(transaction *gorm.DB, pujaID, userID string) (bool, error) {
	var state struct {
		Members, MaxMembers int
		Present             bool
		Status              string
	}
	err := transaction.Raw(`SELECT p.max_members, p.status,
		(SELECT count(*) FROM members WHERE conversation_id = p.id AND removed_at IS NULL) AS members,
		EXISTS (SELECT 1 FROM members WHERE conversation_id = p.id AND user_id = ? AND removed_at IS NULL) AS present
		FROM pujas p WHERE p.id = ?`, userID, pujaID).Scan(&state).Error
	switch {
	case err != nil:
		return false, err
	case state.Present:
		return false, nil
	case state.Status == StatusEnded:
		return false, apperr.Conflict("PUJA_ENDED", "This puja has ended")
	case state.Members >= state.MaxMembers:
		return false, apperr.Conflict("PUJA_FULL", "This puja is full")
	}
	if err := chat.AddMember(transaction, pujaID, userID, chat.RoleMember); err != nil {
		return false, err
	}
	// Joining keeps the epoch: senders share only their current state with a newcomer.
	return true, chat.Changed(transaction, pujaID, false)
}

// Add puts users in by username or mobile number.
func (pujaService *Service) Add(ctx context.Context, caller identity.Session, pujaID string, users []string) error {
	if len(users) == 0 || len(users) > 100 {
		return apperr.Invalid("Add 1 to 100 users")
	}
	err := pujaService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if _, err := manage(transaction, pujaID, caller.UserID); err != nil {
			return err
		}
		for _, identifier := range users {
			id, err := chat.UserID(transaction, identifier)
			if err != nil {
				return err
			}
			if blocked, err := chat.Blocked(transaction, caller.UserID, id); err != nil {
				return err
			} else if blocked {
				return apperr.NotFound()
			}
			if _, err := join(transaction, pujaID, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		pujaService.Chat.Broadcast(ctx, pujaID, "roster.changed", map[string]any{"conversation_id": pujaID})
	}
	return err
}

// Remove takes a member out, or lets one leave, and forces new keys.
func (pujaService *Service) Remove(ctx context.Context, caller identity.Session, pujaID, userID string) error {
	err := pujaService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		conversation, err := chat.Lock(transaction, pujaID, caller.UserID, "UPDATE")
		if err != nil {
			return err
		}
		if _, err := get(transaction, pujaID, caller.UserID); err != nil {
			return err
		}
		target, err := get(transaction, pujaID, userID)
		if err != nil {
			return err
		}
		switch {
		case target.Role == chat.RoleHost:
			return apperr.Forbidden("The host cannot leave; end the puja instead")
		case userID != caller.UserID && !manages(conversation.Role):
			return apperr.Forbidden("Only a host can remove others")
		}
		if err := transaction.Exec("UPDATE members SET removed_at = now(), banned = ? WHERE conversation_id = ? AND user_id = ?",
			userID != caller.UserID, pujaID, userID).Error; err != nil {
			return err
		}
		return chat.Changed(transaction, pujaID, true)
	})
	if err != nil {
		return err
	}
	if pujaService.Removed != nil {
		pujaService.Removed(ctx, pujaID, userID)
	}
	pujaService.Chat.Broadcast(ctx, pujaID, "roster.changed", map[string]any{"conversation_id": pujaID, "removed": userID})
	return nil
}

// SetRole lets the host make or unmake a co-host.
func (pujaService *Service) SetRole(ctx context.Context, caller identity.Session, pujaID, userID, role string) error {
	if role != chat.RoleCohost && role != chat.RoleMember {
		return apperr.Invalid("role must be cohost or member")
	}
	err := pujaService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		event, err := manage(transaction, pujaID, caller.UserID)
		if err != nil {
			return err
		}
		if event.Role != chat.RoleHost || userID == caller.UserID {
			return apperr.Forbidden("Only the host changes other roles")
		}
		if _, err := get(transaction, pujaID, userID); err != nil {
			return err
		}
		if err := chat.AddMember(transaction, pujaID, userID, role); err != nil {
			return err
		}
		return chat.Changed(transaction, pujaID, false)
	})
	if err != nil {
		return err
	}
	// Reconnecting gives the call token that matches the new role.
	if pujaService.Removed != nil {
		pujaService.Removed(ctx, pujaID, userID)
	}
	pujaService.Chat.Broadcast(ctx, pujaID, "roster.changed", map[string]any{"conversation_id": pujaID})
	return nil
}

type Invite struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	MaxUses   int       `json:"max_uses"`
	ExpiresAt time.Time `json:"expires_at"`
}

func hash(code string) []byte {
	digest := sha256.Sum256([]byte(code))
	return digest[:]
}

// NewInvite makes a code the host can share. Only its hash is stored.
func (pujaService *Service) NewInvite(ctx context.Context, caller identity.Session, pujaID string, maxUses, hours int) (Invite, error) {
	if maxUses < 1 || maxUses > maxMembers || hours < 1 || hours > 24*30 {
		return Invite{}, apperr.Invalid("max_uses must be 1 to 1000 and expires_in_hours 1 to 720")
	}
	invite := Invite{ID: rand.Text(), Code: rand.Text(), MaxUses: maxUses,
		ExpiresAt: time.Now().Add(time.Duration(hours) * time.Hour).UTC()}
	err := pujaService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if _, err := manage(transaction, pujaID, caller.UserID); err != nil {
			return err
		}
		return transaction.Exec("INSERT INTO invites (id, puja_id, code_hash, max_uses, expires_at) VALUES (?,?,?,?,?)",
			invite.ID, pujaID, hash(invite.Code), maxUses, invite.ExpiresAt).Error
	})
	return invite, err
}

func (pujaService *Service) RevokeInvite(ctx context.Context, caller identity.Session, pujaID, inviteID string) error {
	return pujaService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if _, err := manage(transaction, pujaID, caller.UserID); err != nil {
			return err
		}
		return transaction.Exec("DELETE FROM invites WHERE id = ? AND puja_id = ?", inviteID, pujaID).Error
	})
}

// Join uses an invite code.
func (pujaService *Service) Join(ctx context.Context, caller identity.Session, code string) (Puja, error) {
	var event Puja
	joined := false
	err := pujaService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		var invite struct{ ID, PujaID string }
		query := transaction.Raw("SELECT id, puja_id FROM invites WHERE code_hash = ? AND expires_at > now() AND uses < max_uses", hash(code)).Scan(&invite)
		if query.Error != nil {
			return query.Error
		}
		if query.RowsAffected == 0 {
			return apperr.NotFound()
		}
		// Conversation first, then invite: the same order as every other change.
		if err := transaction.Exec("SELECT 1 FROM conversations WHERE id = ? FOR UPDATE", invite.PujaID).Error; err != nil {
			return err
		}
		// Someone a host removed cannot come back with a code; a host must add them.
		var banned bool
		if err := transaction.Raw("SELECT banned FROM members WHERE conversation_id = ? AND user_id = ?", invite.PujaID, caller.UserID).Scan(&banned).Error; err != nil {
			return err
		}
		if banned {
			return apperr.Forbidden("The host removed you from this puja")
		}
		var err error
		if joined, err = join(transaction, invite.PujaID, caller.UserID); err != nil {
			return err
		}
		if joined {
			used := transaction.Exec("UPDATE invites SET uses = uses + 1 WHERE id = ? AND uses < max_uses", invite.ID)
			if used.Error != nil {
				return used.Error
			}
			if used.RowsAffected == 0 {
				return apperr.NotFound()
			}
		}
		event, err = get(transaction, invite.PujaID, caller.UserID)
		return err
	})
	if err == nil && joined {
		pujaService.Chat.Broadcast(ctx, event.ID, "roster.changed", map[string]any{"conversation_id": event.ID})
	}
	return event, err
}
