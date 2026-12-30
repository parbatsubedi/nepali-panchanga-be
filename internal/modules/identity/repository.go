package identity

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	FullName  string  `json:"full_name" gorm:"->"`
	Initials  string  `json:"initials" gorm:"-"`
	Phone     *string `json:"phone,omitempty"`
	Email     string  `json:"email,omitempty"`
	// CountryCode is the calling code at the start of Phone, when it is one we list.
	CountryCode     *string `json:"country_code,omitempty"`
	GoogleSub       *string `json:"-"`
	PasswordHash    *string `json:"-"`
	IdentityKey     []byte  `json:"identity_key"`
	IdentityVersion int     `json:"identity_version"`
	Role            Role    `json:"role"`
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
	Role     Role
}

func (session Session) Active() bool { return session.Status == "active" }

const userColumns = "id, username, first_name, last_name, full_name, phone, country_code, email, google_sub, password_hash, identity_key, identity_version, role"
const deviceColumns = "id, user_id, name, signing_key, dh_key, identity_signature, status, created_at"

// one scans a single row and reports whether there was one.
func one(database *gorm.DB, destination any, query string, args ...any) (bool, error) {
	scan := database.Raw(query, args...).Scan(destination)
	return scan.RowsAffected > 0, scan.Error
}

func findUser(database *gorm.DB, column string, value any) (User, bool, error) {
	var user User
	// column is always a constant from this package.
	ok, err := one(database, &user, "SELECT "+userColumns+" FROM users WHERE "+column+" = ?", value)
	user.Initials = Initials(user.FullName, user.Username)
	return user, ok, err
}

func insertDevice(database *gorm.DB, device Device) error {
	return database.Exec("INSERT INTO devices (id, user_id, name, signing_key, dh_key, identity_signature, status) VALUES (?,?,?,?,?,?,?)",
		device.ID, device.UserID, device.Name, device.SigningKey, device.DHKey, device.IdentitySignature, device.Status).Error
}

func activeDevice(database *gorm.DB, userID, deviceID string) (Device, error) {
	var device Device
	ok, err := one(database, &device, "SELECT "+deviceColumns+" FROM devices WHERE id = ? AND user_id = ? AND status <> 'revoked'", deviceID, userID)
	if err == nil && !ok {
		err = errNoDevice
	}
	return device, err
}

var errNoDevice = errors.New("no such device")

// revokeDevices cuts sessions and keys and returns the ids it revoked.
func revokeDevices(transaction *gorm.DB, userID, onlyDevice string) ([]string, error) {
	query := "UPDATE devices SET status = 'revoked' WHERE user_id = ? AND status <> 'revoked'"
	args := []any{userID}
	if onlyDevice != "" {
		query, args = query+" AND id = ?", append(args, onlyDevice)
	}
	var ids []string
	if err := transaction.Raw(query+" RETURNING id", args...).Scan(&ids).Error; err != nil || len(ids) == 0 {
		return ids, err
	}
	for _, table := range []string{"sessions", "signed_prekeys", "one_time_prekeys", "inbox", "login_challenges"} {
		if err := transaction.Exec("DELETE FROM "+table+" WHERE device_id IN ?", ids).Error; err != nil {
			return nil, err
		}
	}
	return ids, nil
}
