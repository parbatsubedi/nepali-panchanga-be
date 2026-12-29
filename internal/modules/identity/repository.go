package identity

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID              string  `json:"id"`
	Username        string  `json:"username"`
	Phone           *string `json:"phone,omitempty"`
	Email           string  `json:"email,omitempty"`
	GoogleSub       *string `json:"-"`
	PasswordHash    *string `json:"-"`
	IdentityKey     []byte  `json:"identity_key"`
	IdentityVersion int     `json:"identity_version"`
}

type Device struct {
	ID                string    `json:"id"`
	UserID            string    `json:"user_id"`
	Name              string    `json:"name"`
	SigningKey        []byte    `json:"signing_key"`
	DHKey             []byte    `json:"dh_key" gorm:"column:dh_key"`
	IdentitySignature []byte    `json:"identity_signature"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
}

// Session is the authenticated device of a request.
type Session struct {
	UserID   string
	Username string
	DeviceID string
	Status   string
}

func (s Session) Active() bool { return s.Status == "active" }

const userColumns = "id, username, phone, email, google_sub, password_hash, identity_key, identity_version"
const deviceColumns = "id, user_id, name, signing_key, dh_key, identity_signature, status, created_at"

// one scans a single row and reports whether there was one.
func one(db *gorm.DB, dst any, query string, args ...any) (bool, error) {
	res := db.Raw(query, args...).Scan(dst)
	return res.RowsAffected > 0, res.Error
}

func findUser(db *gorm.DB, column string, value any) (User, bool, error) {
	var u User
	// column is always a constant from this package.
	ok, err := one(db, &u, "SELECT "+userColumns+" FROM users WHERE "+column+" = ?", value)
	return u, ok, err
}

func insertDevice(db *gorm.DB, d Device) error {
	return db.Exec("INSERT INTO devices (id, user_id, name, signing_key, dh_key, identity_signature, status) VALUES (?,?,?,?,?,?,?)",
		d.ID, d.UserID, d.Name, d.SigningKey, d.DHKey, d.IdentitySignature, d.Status).Error
}

func activeDevice(db *gorm.DB, userID, deviceID string) (Device, error) {
	var d Device
	ok, err := one(db, &d, "SELECT "+deviceColumns+" FROM devices WHERE id = ? AND user_id = ? AND status <> 'revoked'", deviceID, userID)
	if err == nil && !ok {
		err = errNoDevice
	}
	return d, err
}

var errNoDevice = errors.New("no such device")

// revokeDevices cuts sessions and keys and returns the ids it revoked.
func revokeDevices(tx *gorm.DB, userID, onlyDevice string) ([]string, error) {
	query := "UPDATE devices SET status = 'revoked' WHERE user_id = ? AND status <> 'revoked'"
	args := []any{userID}
	if onlyDevice != "" {
		query, args = query+" AND id = ?", append(args, onlyDevice)
	}
	var ids []string
	if err := tx.Raw(query+" RETURNING id", args...).Scan(&ids).Error; err != nil || len(ids) == 0 {
		return ids, err
	}
	for _, table := range []string{"sessions", "signed_prekeys", "one_time_prekeys", "inbox", "login_challenges"} {
		if err := tx.Exec("DELETE FROM "+table+" WHERE device_id IN ?", ids).Error; err != nil {
			return nil, err
		}
	}
	return ids, nil
}
