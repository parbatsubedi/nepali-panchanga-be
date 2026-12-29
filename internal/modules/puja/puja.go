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

func (in Input) apply(p *Puja) error {
	if in.Title != nil {
		p.Title = strings.TrimSpace(*in.Title)
	}
	if in.Description != nil {
		p.Description = *in.Description
	}
	if in.StartsAt != nil {
		p.StartsAt = in.StartsAt.UTC()
	}
	if in.Status != nil {
		p.Status = *in.Status
	}
	if in.MaxMembers != nil {
		p.MaxMembers = *in.MaxMembers
	}
	if in.AttendeesCanPublish != nil {
		p.AttendeesCanPublish = *in.AttendeesCanPublish
	}
	switch {
	case p.Title == "" || len(p.Title) > 200 || len(p.Description) > 5000 || p.StartsAt.IsZero():
		return apperr.Invalid("A puja needs a title and starts_at")
	case p.MaxMembers < 2 || p.MaxMembers > maxMembers:
		return apperr.Invalid("max_members must be 2 to 1000")
	case p.Status != StatusScheduled && p.Status != StatusLive && p.Status != StatusEnded:
		return apperr.Invalid("status must be scheduled, live or ended")
	}
	return nil
}

type Service struct {
	DB     *gorm.DB
	Chat   *chat.Service
	Events events.Notifier
	// Removed drops a user from running calls; Ended closes them.
	Removed func(ctx context.Context, conversationID, userID string)
	Ended   func(ctx context.Context, conversationID string)
}

const columns = "p.id, p.title, p.description, p.starts_at, p.status, p.max_members, p.attendees_can_publish, m.role"

func get(tx *gorm.DB, pujaID, userID string) (Puja, error) {
	var p Puja
	res := tx.Raw("SELECT "+columns+` FROM pujas p JOIN members m ON m.conversation_id = p.id
		AND m.user_id = ? AND m.removed_at IS NULL WHERE p.id = ?`, userID, pujaID).Scan(&p)
	if res.Error == nil && res.RowsAffected == 0 {
		return p, apperr.NotFound()
	}
	return p, res.Error
}

func manages(role string) bool { return role == chat.RoleHost || role == chat.RoleCohost }

// manage locks the puja for a change and requires one of its hosts.
func manage(tx *gorm.DB, pujaID, userID string) (Puja, error) {
	c, err := chat.Lock(tx, pujaID, userID, "UPDATE")
	if err != nil {
		return Puja{}, err
	}
	if !manages(c.Role) {
		return Puja{}, apperr.Forbidden("Only a host can do this")
	}
	return get(tx, pujaID, userID)
}

func (s *Service) Create(ctx context.Context, by identity.Session, in Input) (Puja, error) {
	p := Puja{ID: rand.Text(), Status: StatusScheduled, MaxMembers: defaultMembers, Role: chat.RoleHost}
	in.Status = nil
	if err := in.apply(&p); err != nil {
		return Puja{}, err
	}
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("INSERT INTO conversations (id, kind) VALUES (?, 'puja')", p.ID).Error; err != nil {
			return err
		}
		err := tx.Exec(`INSERT INTO pujas (id, title, description, starts_at, status, max_members, attendees_can_publish)
			VALUES (?,?,?,?,?,?,?)`, p.ID, p.Title, p.Description, p.StartsAt, p.Status, p.MaxMembers, p.AttendeesCanPublish).Error
		if err != nil {
			return err
		}
		return chat.AddMember(tx, p.ID, by.UserID, chat.RoleHost)
	})
	return p, err
}

func (s *Service) List(ctx context.Context, userID string) ([]Puja, error) {
	list := []Puja{}
	err := s.DB.WithContext(ctx).Raw("SELECT "+columns+` FROM pujas p JOIN members m ON m.conversation_id = p.id
		AND m.user_id = ? AND m.removed_at IS NULL ORDER BY p.starts_at DESC`, userID).Scan(&list).Error
	return list, err
}

func (s *Service) Get(ctx context.Context, userID, pujaID string) (Puja, error) {
	return get(s.DB.WithContext(ctx), pujaID, userID)
}

func (s *Service) Update(ctx context.Context, by identity.Session, pujaID string, in Input) (Puja, error) {
	var p Puja
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		if p, err = manage(tx, pujaID, by.UserID); err != nil {
			return err
		}
		if err := in.apply(&p); err != nil {
			return err
		}
		return tx.Exec(`UPDATE pujas SET title = ?, description = ?, starts_at = ?, status = ?, max_members = ?,
			attendees_can_publish = ? WHERE id = ?`, p.Title, p.Description, p.StartsAt, p.Status, p.MaxMembers, p.AttendeesCanPublish, p.ID).Error
	})
	if err != nil {
		return Puja{}, err
	}
	if p.Status == StatusEnded && s.Ended != nil {
		s.Ended(ctx, p.ID)
	}
	s.Chat.Broadcast(ctx, p.ID, "puja.changed", map[string]any{"id": p.ID, "status": p.Status})
	return p, nil
}

// join adds a user within the size limit. The caller holds the conversation lock.
func join(tx *gorm.DB, pujaID, userID string) (bool, error) {
	var state struct {
		Members, MaxMembers int
		Present             bool
		Status              string
	}
	err := tx.Raw(`SELECT p.max_members, p.status,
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
	if err := chat.AddMember(tx, pujaID, userID, chat.RoleMember); err != nil {
		return false, err
	}
	// Joining keeps the epoch: senders share only their current state with a newcomer.
	return true, chat.Changed(tx, pujaID, false)
}

// Add puts users in by username or mobile number.
func (s *Service) Add(ctx context.Context, by identity.Session, pujaID string, users []string) error {
	if len(users) == 0 || len(users) > 100 {
		return apperr.Invalid("Add 1 to 100 users")
	}
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := manage(tx, pujaID, by.UserID); err != nil {
			return err
		}
		for _, identifier := range users {
			id, err := chat.UserID(tx, identifier)
			if err != nil {
				return err
			}
			if blocked, err := chat.Blocked(tx, by.UserID, id); err != nil {
				return err
			} else if blocked {
				return apperr.NotFound()
			}
			if _, err := join(tx, pujaID, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		s.Chat.Broadcast(ctx, pujaID, "roster.changed", map[string]any{"conversation_id": pujaID})
	}
	return err
}

// Remove takes a member out, or lets one leave, and forces new keys.
func (s *Service) Remove(ctx context.Context, by identity.Session, pujaID, userID string) error {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c, err := chat.Lock(tx, pujaID, by.UserID, "UPDATE")
		if err != nil {
			return err
		}
		if _, err := get(tx, pujaID, by.UserID); err != nil {
			return err
		}
		target, err := get(tx, pujaID, userID)
		if err != nil {
			return err
		}
		switch {
		case target.Role == chat.RoleHost:
			return apperr.Forbidden("The host cannot leave; end the puja instead")
		case userID != by.UserID && !manages(c.Role):
			return apperr.Forbidden("Only a host can remove others")
		}
		if err := tx.Exec("UPDATE members SET removed_at = now(), banned = ? WHERE conversation_id = ? AND user_id = ?",
			userID != by.UserID, pujaID, userID).Error; err != nil {
			return err
		}
		return chat.Changed(tx, pujaID, true)
	})
	if err != nil {
		return err
	}
	if s.Removed != nil {
		s.Removed(ctx, pujaID, userID)
	}
	s.Chat.Broadcast(ctx, pujaID, "roster.changed", map[string]any{"conversation_id": pujaID, "removed": userID})
	return nil
}

// SetRole lets the host make or unmake a co-host.
func (s *Service) SetRole(ctx context.Context, by identity.Session, pujaID, userID, role string) error {
	if role != chat.RoleCohost && role != chat.RoleMember {
		return apperr.Invalid("role must be cohost or member")
	}
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, err := manage(tx, pujaID, by.UserID)
		if err != nil {
			return err
		}
		if p.Role != chat.RoleHost || userID == by.UserID {
			return apperr.Forbidden("Only the host changes other roles")
		}
		if _, err := get(tx, pujaID, userID); err != nil {
			return err
		}
		if err := chat.AddMember(tx, pujaID, userID, role); err != nil {
			return err
		}
		return chat.Changed(tx, pujaID, false)
	})
	if err != nil {
		return err
	}
	// Reconnecting gives the call token that matches the new role.
	if s.Removed != nil {
		s.Removed(ctx, pujaID, userID)
	}
	s.Chat.Broadcast(ctx, pujaID, "roster.changed", map[string]any{"conversation_id": pujaID})
	return nil
}

type Invite struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	MaxUses   int       `json:"max_uses"`
	ExpiresAt time.Time `json:"expires_at"`
}

func hash(code string) []byte {
	sum := sha256.Sum256([]byte(code))
	return sum[:]
}

// NewInvite makes a code the host can share. Only its hash is stored.
func (s *Service) NewInvite(ctx context.Context, by identity.Session, pujaID string, maxUses, hours int) (Invite, error) {
	if maxUses < 1 || maxUses > maxMembers || hours < 1 || hours > 24*30 {
		return Invite{}, apperr.Invalid("max_uses must be 1 to 1000 and expires_in_hours 1 to 720")
	}
	invite := Invite{ID: rand.Text(), Code: rand.Text(), MaxUses: maxUses,
		ExpiresAt: time.Now().Add(time.Duration(hours) * time.Hour).UTC()}
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := manage(tx, pujaID, by.UserID); err != nil {
			return err
		}
		return tx.Exec("INSERT INTO invites (id, puja_id, code_hash, max_uses, expires_at) VALUES (?,?,?,?,?)",
			invite.ID, pujaID, hash(invite.Code), maxUses, invite.ExpiresAt).Error
	})
	return invite, err
}

func (s *Service) RevokeInvite(ctx context.Context, by identity.Session, pujaID, inviteID string) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := manage(tx, pujaID, by.UserID); err != nil {
			return err
		}
		return tx.Exec("DELETE FROM invites WHERE id = ? AND puja_id = ?", inviteID, pujaID).Error
	})
}

// Join uses an invite code.
func (s *Service) Join(ctx context.Context, by identity.Session, code string) (Puja, error) {
	var p Puja
	joined := false
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var invite struct{ ID, PujaID string }
		res := tx.Raw("SELECT id, puja_id FROM invites WHERE code_hash = ? AND expires_at > now() AND uses < max_uses", hash(code)).Scan(&invite)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return apperr.NotFound()
		}
		// Conversation first, then invite: the same order as every other change.
		if err := tx.Exec("SELECT 1 FROM conversations WHERE id = ? FOR UPDATE", invite.PujaID).Error; err != nil {
			return err
		}
		// Someone a host removed cannot come back with a code; a host must add them.
		var banned bool
		if err := tx.Raw("SELECT banned FROM members WHERE conversation_id = ? AND user_id = ?", invite.PujaID, by.UserID).Scan(&banned).Error; err != nil {
			return err
		}
		if banned {
			return apperr.Forbidden("The host removed you from this puja")
		}
		var err error
		if joined, err = join(tx, invite.PujaID, by.UserID); err != nil {
			return err
		}
		if joined {
			used := tx.Exec("UPDATE invites SET uses = uses + 1 WHERE id = ? AND uses < max_uses", invite.ID)
			if used.Error != nil {
				return used.Error
			}
			if used.RowsAffected == 0 {
				return apperr.NotFound()
			}
		}
		p, err = get(tx, invite.PujaID, by.UserID)
		return err
	})
	if err == nil && joined {
		s.Chat.Broadcast(ctx, p.ID, "roster.changed", map[string]any{"conversation_id": p.ID})
	}
	return p, err
}
