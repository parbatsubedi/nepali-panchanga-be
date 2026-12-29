// Package group lets users make their own groups out of their contacts. The
// creator is the host; hosts and co-hosts are the group's admins.
package group

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/contacts"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
)

const maxMembers = 256

type Group struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Initials  string    `json:"initials" gorm:"-"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type Service struct {
	Database *gorm.DB
	Chat     *chat.Service
	// Removed drops a user from a running call.
	Removed func(ctx context.Context, conversationID, userID string)
}

const columns = "groups.id, groups.name, groups.created_at, members.role"

func admin(role string) bool { return role == chat.RoleHost || role == chat.RoleCohost }

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 200 {
		return "", apperr.Invalid("A group needs a name of at most 200 bytes")
	}
	return name, nil
}

func get(database *gorm.DB, groupID, userID string) (Group, error) {
	var group Group
	query := database.Raw("SELECT "+columns+` FROM groups JOIN members ON members.conversation_id = groups.id
		AND members.user_id = ? AND members.removed_at IS NULL WHERE groups.id = ?`, userID, groupID).Scan(&group)
	if query.Error == nil && query.RowsAffected == 0 {
		return group, apperr.NotFound()
	}
	return group, query.Error
}

// lockAsAdmin locks the group for a change and requires one of its admins.
func lockAsAdmin(transaction *gorm.DB, groupID, userID string) (Group, error) {
	if _, err := chat.Lock(transaction, groupID, userID, "UPDATE"); err != nil {
		return Group{}, err
	}
	group, err := get(transaction, groupID, userID)
	if err == nil && !admin(group.Role) {
		err = apperr.Forbidden("Only a group admin can do this")
	}
	return group, err
}

// add puts the caller's contacts into the group. The caller holds the lock.
func add(transaction *gorm.DB, groupID, callerID string, usernames []string) error {
	if len(usernames) > maxMembers {
		return apperr.Invalid("Too many users")
	}
	added := false
	for _, username := range usernames {
		userID, err := chat.UserID(transaction, username)
		if err != nil {
			return err
		}
		if userID == callerID {
			continue
		}
		accepted, err := contacts.Accepted(transaction, callerID, userID)
		if err != nil {
			return err
		}
		blocked, err := chat.Blocked(transaction, callerID, userID)
		if err != nil {
			return err
		}
		if !accepted || blocked {
			return apperr.New(403, "NOT_A_CONTACT", "You can only add your contacts: "+username)
		}
		var present bool
		err = transaction.Raw("SELECT EXISTS (SELECT 1 FROM members WHERE conversation_id = ? AND user_id = ? AND removed_at IS NULL)",
			groupID, userID).Scan(&present).Error
		if err != nil {
			return err
		}
		if present {
			continue
		}
		if err := chat.AddMember(transaction, groupID, userID, chat.RoleMember); err != nil {
			return err
		}
		added = true
	}
	var count int
	if err := transaction.Raw("SELECT count(*) FROM members WHERE conversation_id = ? AND removed_at IS NULL", groupID).Scan(&count).Error; err != nil {
		return err
	}
	if count > maxMembers {
		return apperr.Conflict("GROUP_FULL", "A group holds 256 members")
	}
	if !added {
		return nil
	}
	return chat.Changed(transaction, groupID, false)
}

func (groupService *Service) Create(ctx context.Context, caller identity.Session, name string, usernames []string) (Group, error) {
	name, err := checkName(name)
	if err != nil {
		return Group{}, err
	}
	groupID := rand.Text()
	var group Group
	err = groupService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("INSERT INTO conversations (id, kind) VALUES (?, 'group')", groupID).Error; err != nil {
			return err
		}
		if err := transaction.Exec("INSERT INTO groups (id, name) VALUES (?,?)", groupID, name).Error; err != nil {
			return err
		}
		if err := chat.AddMember(transaction, groupID, caller.UserID, chat.RoleHost); err != nil {
			return err
		}
		if err := add(transaction, groupID, caller.UserID, usernames); err != nil {
			return err
		}
		group, err = get(transaction, groupID, caller.UserID)
		return err
	})
	if err == nil {
		groupService.changed(ctx, groupID)
	}
	return group, err
}

func (groupService *Service) List(ctx context.Context, userID string) ([]Group, error) {
	groups := []Group{}
	err := groupService.Database.WithContext(ctx).Raw("SELECT "+columns+` FROM groups JOIN members ON members.conversation_id = groups.id
		AND members.user_id = ? AND members.removed_at IS NULL ORDER BY groups.created_at DESC`, userID).Scan(&groups).Error
	for i := range groups {
		groups[i].Initials = identity.Initials(groups[i].Name, "")
	}
	return groups, err
}

func (groupService *Service) Rename(ctx context.Context, caller identity.Session, groupID, name string) error {
	name, err := checkName(name)
	if err != nil {
		return err
	}
	err = groupService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if _, err := lockAsAdmin(transaction, groupID, caller.UserID); err != nil {
			return err
		}
		return transaction.Exec("UPDATE groups SET name = ? WHERE id = ?", name, groupID).Error
	})
	if err == nil {
		groupService.changed(ctx, groupID)
	}
	return err
}

// Add lets an admin bring in more of their own contacts.
func (groupService *Service) Add(ctx context.Context, caller identity.Session, groupID string, usernames []string) error {
	err := groupService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if _, err := lockAsAdmin(transaction, groupID, caller.UserID); err != nil {
			return err
		}
		return add(transaction, groupID, caller.UserID, usernames)
	})
	if err == nil {
		groupService.changed(ctx, groupID)
	}
	return err
}

// Remove takes a member out, or lets one leave, and forces new keys. When the
// host leaves, an admin (or else any member) takes over.
func (groupService *Service) Remove(ctx context.Context, caller identity.Session, groupID, userID string) error {
	err := groupService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if _, err := chat.Lock(transaction, groupID, caller.UserID, "UPDATE"); err != nil {
			return err
		}
		own, err := get(transaction, groupID, caller.UserID)
		if err != nil {
			return err
		}
		target, err := get(transaction, groupID, userID)
		if err != nil {
			return err
		}
		if userID != caller.UserID && (!admin(own.Role) || target.Role == chat.RoleHost) {
			return apperr.Forbidden("Only an admin can remove others, and not the creator")
		}
		if err := transaction.Exec("UPDATE members SET removed_at = now() WHERE conversation_id = ? AND user_id = ?", groupID, userID).Error; err != nil {
			return err
		}
		if target.Role == chat.RoleHost {
			err := transaction.Exec(`UPDATE members SET role = 'host' WHERE conversation_id = ? AND user_id =
				(SELECT user_id FROM members WHERE conversation_id = ? AND removed_at IS NULL
				ORDER BY (role = 'cohost') DESC, user_id LIMIT 1)`, groupID, groupID).Error
			if err != nil {
				return err
			}
		}
		return chat.Changed(transaction, groupID, true)
	})
	if err != nil {
		return err
	}
	if groupService.Removed != nil {
		groupService.Removed(ctx, groupID, userID)
	}
	groupService.changed(ctx, groupID)
	return nil
}

// SetRole makes or unmakes an admin.
func (groupService *Service) SetRole(ctx context.Context, caller identity.Session, groupID, userID, role string) error {
	if role != chat.RoleCohost && role != chat.RoleMember {
		return apperr.Invalid("role must be cohost or member")
	}
	err := groupService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if _, err := lockAsAdmin(transaction, groupID, caller.UserID); err != nil {
			return err
		}
		target, err := get(transaction, groupID, userID)
		if err != nil {
			return err
		}
		if target.Role == chat.RoleHost {
			return apperr.Forbidden("The creator's role cannot change")
		}
		if err := chat.AddMember(transaction, groupID, userID, role); err != nil {
			return err
		}
		return chat.Changed(transaction, groupID, false)
	})
	if err == nil {
		groupService.changed(ctx, groupID)
	}
	return err
}

func (groupService *Service) changed(ctx context.Context, groupID string) {
	groupService.Chat.Broadcast(ctx, groupID, "roster.changed", map[string]any{"conversation_id": groupID})
}
