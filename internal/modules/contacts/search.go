package contacts

import (
	"context"
	"net/http"
	"strings"

	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
)

const (
	// A shorter search would list strangers rather than find someone.
	minSearch  = 3
	maxSearch  = 60
	maxResults = 20
)

// Search finds users by part of their username or name. Status is empty for one
// who is not yet a contact. Blocked users do not appear, in either direction.
func (contactService *Service) Search(ctx context.Context, userID, text string) ([]Contact, error) {
	text = strings.Join(strings.Fields(text), " ")
	if length := len([]rune(text)); length < minSearch || length > maxSearch {
		return nil, apperr.New(http.StatusBadRequest, "SEARCH_TOO_SHORT", "Type at least 3 letters")
	}
	// The reader's % and _ are letters, not wildcards.
	pattern := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(text) + "%"
	found := []Contact{}
	err := contactService.Database.WithContext(ctx).Raw(`SELECT users.id AS user_id, users.username, users.full_name,
		CASE WHEN contacts.accepted THEN 'accepted' WHEN contacts.addressee_id = ? THEN 'incoming'
			WHEN contacts.requester_id = ? THEN 'outgoing' ELSE '' END AS status
		FROM users LEFT JOIN contacts ON (contacts.requester_id = users.id AND contacts.addressee_id = ?)
			OR (contacts.addressee_id = users.id AND contacts.requester_id = ?)
		WHERE users.id <> ? AND (users.username ILIKE ? OR users.full_name ILIKE ?)
			AND NOT EXISTS (SELECT 1 FROM blocks WHERE (blocker_id = ? AND blocked_id = users.id) OR (blocker_id = users.id AND blocked_id = ?))
		ORDER BY users.full_name, users.username LIMIT ?`,
		userID, userID, userID, userID, userID, pattern, pattern, userID, userID, maxResults).Scan(&found).Error
	return withInitials(found), err
}

func withInitials(list []Contact) []Contact {
	for i := range list {
		list[i].Initials = identity.Initials(list[i].FullName, list[i].Username)
	}
	return list
}
