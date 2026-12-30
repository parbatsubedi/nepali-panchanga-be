package identity

import (
	"context"
	"log/slog"
	"strings"
	"time"
)

// Actions that are kept in the activity record.
const (
	ActionRegistered     = "registered"
	ActionSignedIn       = "signed_in"
	ActionSignInFailed   = "sign_in_failed"
	ActionSignedOut      = "signed_out"
	ActionDeviceApproved = "device_approved"
	ActionDeviceRemoved  = "device_removed"
	ActionIdentityReset  = "identity_reset"
	ActionNameChanged    = "name_changed"
	ActionRoleChanged    = "role_changed"
)

const (
	activityTTL      = 365 * 24 * time.Hour
	activityPageSize = 100
)

// Origin is where a request came from.
type Origin struct{ IP, UserAgent string }

type originKey struct{}

// WithOrigin keeps the request's origin for the activity record.
func WithOrigin(ctx context.Context, origin Origin) context.Context {
	return context.WithValue(ctx, originKey{}, origin)
}

// Activity is one thing an account did.
type Activity struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Action    string    `json:"action"`
	DeviceID  string    `json:"device_id,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	IP        string    `json:"ip,omitempty"`
	UserAgent string    `json:"user_agent,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// record never fails the action it describes: it has already happened.
func (identityService *Service) record(ctx context.Context, userID, action, deviceID, detail string) {
	origin, _ := ctx.Value(originKey{}).(Origin)
	userAgent := strings.ToValidUTF8(origin.UserAgent[:min(len(origin.UserAgent), 200)], "")
	err := identityService.Database.WithContext(context.WithoutCancel(ctx)).Exec(
		"INSERT INTO user_activity (user_id, action, device_id, detail, ip, user_agent) VALUES (?,?,?,?,?,?)",
		userID, action, deviceID, detail, origin.IP, userAgent).Error
	if err != nil {
		slog.Error("record activity", "action", action, "error", err)
	}
}

// ActivityQuery narrows the record. Before is the id of the oldest entry already seen.
type ActivityQuery struct {
	UserID, Username string
	Before           int64
}

// Activity lists the newest entries first, a page at a time.
func (identityService *Service) Activity(ctx context.Context, query ActivityQuery) ([]Activity, error) {
	entries := []Activity{}
	sql := `SELECT a.id, u.username, a.action, a.device_id, a.detail, a.ip, a.user_agent, a.created_at
		FROM user_activity a JOIN users u ON u.id = a.user_id WHERE true`
	args := []any{}
	if query.UserID != "" {
		sql, args = sql+" AND a.user_id = ?", append(args, query.UserID)
	}
	if query.Username != "" {
		sql, args = sql+" AND u.username = ?", append(args, strings.ToLower(strings.TrimSpace(query.Username)))
	}
	if query.Before > 0 {
		sql, args = sql+" AND a.id < ?", append(args, query.Before)
	}
	err := identityService.Database.WithContext(ctx).Raw(sql+" ORDER BY a.id DESC LIMIT ?", append(args, activityPageSize)...).Scan(&entries).Error
	return entries, err
}
