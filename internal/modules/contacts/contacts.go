// Package contacts keeps who a user has agreed to know, found by username.
package contacts

import (
	"context"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/events"
)

const (
	StatusAccepted = "accepted"
	StatusIncoming = "incoming"
	StatusOutgoing = "outgoing"
)

type Contact struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Initials string `json:"initials" gorm:"-"`
	Status   string `json:"status"`
}

type Service struct {
	Database *gorm.DB
	Events   events.Notifier
}

// List returns accepted contacts and the requests waiting on either side.
func (contactService *Service) List(ctx context.Context, userID string) ([]Contact, error) {
	contacts := []Contact{}
	err := contactService.Database.WithContext(ctx).Raw(`SELECT users.id AS user_id, users.username, users.full_name,
		CASE WHEN contacts.accepted THEN 'accepted' WHEN contacts.addressee_id = ? THEN 'incoming' ELSE 'outgoing' END AS status
		FROM contacts JOIN users ON users.id = CASE WHEN contacts.requester_id = ? THEN contacts.addressee_id ELSE contacts.requester_id END
		WHERE contacts.requester_id = ? OR contacts.addressee_id = ? ORDER BY users.username`,
		userID, userID, userID, userID).Scan(&contacts).Error
	return withInitials(contacts), err
}

// Request asks a user to become a contact. Asking someone who already asked accepts.
func (contactService *Service) Request(ctx context.Context, caller identity.Session, username string) (Contact, error) {
	contact := Contact{}
	err := contactService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		otherID, err := chat.UserID(transaction, username)
		if err != nil {
			return err
		}
		if otherID == caller.UserID {
			return apperr.Invalid("Choose another user")
		}
		// A block looks like an unknown user, so it is not revealed.
		if blocked, err := chat.Blocked(transaction, caller.UserID, otherID); err != nil {
			return err
		} else if blocked {
			return apperr.NotFound()
		}
		accepted := transaction.Exec("UPDATE contacts SET accepted = true WHERE requester_id = ? AND addressee_id = ?", otherID, caller.UserID)
		if accepted.Error != nil {
			return accepted.Error
		}
		if accepted.RowsAffected == 0 {
			err := transaction.Exec("INSERT INTO contacts (requester_id, addressee_id) VALUES (?,?) ON CONFLICT DO NOTHING", caller.UserID, otherID).Error
			if err != nil {
				return err
			}
		}
		return transaction.Raw(`SELECT users.id AS user_id, users.username, users.full_name,
			CASE WHEN contacts.accepted THEN 'accepted' ELSE 'outgoing' END AS status
			FROM contacts JOIN users ON users.id = ?
			WHERE (requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)`,
			otherID, caller.UserID, otherID, otherID, caller.UserID).Scan(&contact).Error
	})
	if err == nil {
		contact.Initials = identity.Initials(contact.FullName, contact.Username)
		contactService.notify(ctx, contact.UserID)
		if contact.Status == StatusOutgoing {
			contactService.tell(ctx, contact.UserID, "contacts.requested")
		}
	}
	return contact, err
}

// Accept agrees to a request the other user made.
func (contactService *Service) Accept(ctx context.Context, caller identity.Session, userID string) error {
	accepted := contactService.Database.WithContext(ctx).Exec(
		"UPDATE contacts SET accepted = true WHERE requester_id = ? AND addressee_id = ?", userID, caller.UserID)
	if accepted.Error != nil {
		return accepted.Error
	}
	if accepted.RowsAffected == 0 {
		return apperr.NotFound()
	}
	contactService.notify(ctx, userID)
	return nil
}

// Remove drops a contact, refuses a request or withdraws one.
func (contactService *Service) Remove(ctx context.Context, caller identity.Session, userID string) error {
	err := contactService.Database.WithContext(ctx).Exec(`DELETE FROM contacts
		WHERE (requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)`,
		caller.UserID, userID, userID, caller.UserID).Error
	if err == nil {
		contactService.notify(ctx, userID)
	}
	return err
}

func (contactService *Service) notify(ctx context.Context, userID string) {
	contactService.tell(ctx, userID, "contacts.changed")
}

func (contactService *Service) tell(ctx context.Context, userID, event string) {
	var deviceIDs []string
	err := contactService.Database.WithContext(ctx).Raw("SELECT id FROM devices WHERE user_id = ? AND status = 'active'", userID).Scan(&deviceIDs).Error
	if err == nil {
		contactService.Events.Notify(deviceIDs, event, nil)
	}
}

// Accepted reports whether two users are contacts.
func Accepted(database *gorm.DB, userID, otherUserID string) (bool, error) {
	var accepted bool
	err := database.Raw(`SELECT EXISTS (SELECT 1 FROM contacts WHERE accepted
		AND ((requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)))`,
		userID, otherUserID, otherUserID, userID).Scan(&accepted).Error
	return accepted, err
}
