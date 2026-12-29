package identity

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/events"
	"nepali-panchanga-be/internal/platform/google"
	"nepali-panchanga-be/internal/platform/mailcheck"
	"nepali-panchanga-be/internal/platform/notify"
)

const (
	sessionTTL      = 90 * 24 * time.Hour
	codeTTL         = 10 * time.Minute
	maxCodeAttempts = 5
)

// GoogleVerifier is the part of google.Verifier this module needs.
type GoogleVerifier interface {
	Verify(ctx context.Context, idToken string) (google.Identity, error)
}

type Service struct {
	DB     *gorm.DB
	Mail   *mailcheck.Checker
	Send   notify.Sender
	Google GoogleVerifier // nil when no client id is configured
	Events events.Notifier
	// DevicesRevoked, when set, lets calls drop the devices that lost access.
	DevicesRevoked func(ctx context.Context, userID string, deviceIDs []string)
	// MembershipChanged rotates the epoch of every conversation of a user.
	MembershipChanged func(tx *gorm.DB, userID string, rekey bool) error

	// hashing bounds how many password hashes use memory at once.
	hashing chan struct{}
	targets *apperr.Limiter
}

func NewService(db *gorm.DB, mail *mailcheck.Checker, send notify.Sender, events events.Notifier) *Service {
	return &Service{DB: db, Mail: mail, Send: send, Events: events,
		hashing: make(chan struct{}, 4), targets: apperr.NewLimiter(5, 15*time.Minute)}
}

// Result is what every sign-in returns.
type Result struct {
	Token  string `json:"token"`
	User   User   `json:"user"`
	Device Device `json:"device"`
}

func (s *Service) hash(password string) string {
	s.hashing <- struct{}{}
	defer func() { <-s.hashing }()
	return hashPassword(password)
}

func (s *Service) matches(stored *string, password string) bool {
	s.hashing <- struct{}{}
	defer func() { <-s.hashing }()
	if stored == nil {
		// Spend the same time, so a missing account looks like a wrong password.
		hashPassword(password)
		return false
	}
	return passwordMatches(*stored, password)
}

func code() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	digits := "000000" + n.String()
	return digits[len(digits)-6:], nil
}

// StartPhone checks the address and sends one code to the phone and one to the email.
func (s *Service) StartPhone(ctx context.Context, phone, email string) (string, error) {
	if !phonePattern.MatchString(phone) {
		return "", apperr.Invalid("Enter the mobile number with its country code, like +9779812345678")
	}
	email, err := s.Mail.Check(ctx, email)
	if err != nil {
		return "", apperr.New(http.StatusBadRequest, "EMAIL_REJECTED", err.Error())
	}
	// Per target as well as per IP, so nobody can flood someone else's phone or inbox.
	if !s.targets.Allow("p:"+phone) || !s.targets.Allow("e:"+email) {
		return "", apperr.TooMany()
	}
	phoneCode, err := code()
	if err != nil {
		return "", err
	}
	emailCode, err := code()
	if err != nil {
		return "", err
	}
	id := rand.Text()
	db := s.DB.WithContext(ctx)
	if err := db.Exec("DELETE FROM verifications WHERE expires_at < now()").Error; err != nil {
		return "", err
	}
	err = db.Exec("INSERT INTO verifications (id, phone, email, phone_code, email_code, expires_at) VALUES (?,?,?,?,?,?)",
		id, phone, email, hash(phoneCode), hash(emailCode), time.Now().Add(codeTTL)).Error
	if err != nil {
		return "", err
	}
	if err := s.Send.SMS(ctx, phone, "Your puja verification code is "+phoneCode); err != nil {
		return "", err
	}
	err = s.Send.Email(ctx, email, "Verify your email", "Your puja email verification code is "+emailCode)
	return id, err
}

type PhoneRegistration struct {
	RegistrationID string    `json:"registration_id"`
	PhoneCode      string    `json:"phone_code"`
	EmailCode      string    `json:"email_code"`
	Username       string    `json:"username"`
	Password       string    `json:"password"`
	IdentityKey    []byte    `json:"identity_key"`
	Device         NewDevice `json:"device"`
}

// RegisterPhone creates the account once both codes are right.
func (s *Service) RegisterPhone(ctx context.Context, r PhoneRegistration) (Result, error) {
	if err := checkPassword(r.Password); err != nil {
		return Result{}, err
	}
	username, err := s.checkNewAccount(r.Username, r.IdentityKey, r.Device)
	if err != nil {
		return Result{}, err
	}
	db := s.DB.WithContext(ctx)
	// The attempt is counted before the codes are compared, and stays counted.
	var v struct {
		Phone, Email         string
		PhoneCode, EmailCode []byte
	}
	ok, err := one(db, &v, `UPDATE verifications SET attempts = attempts + 1
		WHERE id = ? AND expires_at > now() AND attempts < ? RETURNING phone, email, phone_code, email_code`,
		r.RegistrationID, maxCodeAttempts)
	if err != nil {
		return Result{}, err
	}
	if !ok || subtle.ConstantTimeCompare(v.PhoneCode, hash(r.PhoneCode))&subtle.ConstantTimeCompare(v.EmailCode, hash(r.EmailCode)) != 1 {
		return Result{}, apperr.New(http.StatusBadRequest, "CODE_INVALID", "Wrong or expired code")
	}
	passwordHash := s.hash(r.Password)
	user := User{ID: rand.Text(), Username: username, Phone: &v.Phone, Email: v.Email,
		PasswordHash: &passwordHash, IdentityKey: r.IdentityKey, IdentityVersion: 1}
	result, err := s.create(ctx, user, r.Device)
	if err == nil {
		err = db.Exec("DELETE FROM verifications WHERE id = ?", r.RegistrationID).Error
	}
	return result, err
}

type GoogleRegistration struct {
	IDToken     string    `json:"id_token"`
	Username    string    `json:"username"`
	IdentityKey []byte    `json:"identity_key"`
	Device      NewDevice `json:"device"`
}

// RegisterGoogle creates an account for an email Google has verified.
func (s *Service) RegisterGoogle(ctx context.Context, r GoogleRegistration) (Result, error) {
	who, err := s.google(ctx, r.IDToken)
	if err != nil {
		return Result{}, err
	}
	username, err := s.checkNewAccount(r.Username, r.IdentityKey, r.Device)
	if err != nil {
		return Result{}, err
	}
	email, err := s.Mail.Check(ctx, who.Email)
	if err != nil {
		return Result{}, apperr.New(http.StatusBadRequest, "EMAIL_REJECTED", err.Error())
	}
	return s.create(ctx, User{ID: rand.Text(), Username: username, Email: email,
		GoogleSub: &who.Subject, IdentityKey: r.IdentityKey, IdentityVersion: 1}, r.Device)
}

func (s *Service) google(ctx context.Context, idToken string) (google.Identity, error) {
	if s.Google == nil {
		return google.Identity{}, apperr.New(http.StatusServiceUnavailable, "GOOGLE_DISABLED", "Google sign-in is not configured")
	}
	who, err := s.Google.Verify(ctx, idToken)
	if errors.Is(err, google.ErrToken) {
		return who, apperr.Unauthorized()
	}
	return who, err
}

func (s *Service) checkNewAccount(username string, identityKey []byte, d NewDevice) (string, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if !usernamePattern.MatchString(username) {
		return "", apperr.Invalid("Username must be 3 to 30 letters, digits, dots or underscores")
	}
	if err := d.check(); err != nil {
		return "", err
	}
	if !d.signedBy(identityKey, username) {
		return "", apperr.Invalid("The device is not signed by the identity key")
	}
	return username, nil
}

// create stores the account with its first device, which is active.
func (s *Service) create(ctx context.Context, u User, d NewDevice) (Result, error) {
	device := Device{ID: rand.Text(), UserID: u.ID, Name: d.Name, SigningKey: d.SigningKey, DHKey: d.DHKey,
		IdentitySignature: d.IdentitySignature, Status: "active", CreatedAt: time.Now().UTC()}
	var token string
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Exec("INSERT INTO users (id, username, phone, email, google_sub, password_hash, identity_key) VALUES (?,?,?,?,?,?,?)",
			u.ID, u.Username, u.Phone, u.Email, u.GoogleSub, u.PasswordHash, u.IdentityKey).Error
		if err != nil {
			return err
		}
		if err := insertDevice(tx, device); err != nil {
			return err
		}
		token, err = newSession(tx, device.ID)
		return err
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return Result{}, apperr.Conflict("ACCOUNT_EXISTS", "That username, number or email is already registered")
	}
	return Result{Token: token, User: u, Device: device}, err
}

func newSession(tx *gorm.DB, deviceID string) (string, error) {
	token := rand.Text() + rand.Text()
	// GORM spreads a []byte that directly follows "(", so it is never first.
	err := tx.Exec("INSERT INTO sessions (device_id, token_hash, expires_at) VALUES (?,?,?)",
		deviceID, hash(token), time.Now().Add(sessionTTL)).Error
	return token, err
}

// Credential proves who is signing in: a password, or a Google ID token.
type Credential struct {
	Identifier string `json:"identifier"` // username or mobile number
	Password   string `json:"password"`
	IDToken    string `json:"id_token"`
}

func (s *Service) authenticate(ctx context.Context, c Credential) (User, error) {
	db := s.DB.WithContext(ctx)
	if c.IDToken != "" {
		who, err := s.google(ctx, c.IDToken)
		if err != nil {
			return User{}, err
		}
		u, ok, err := findUser(db, "google_sub", who.Subject)
		if err == nil && !ok {
			err = apperr.New(http.StatusNotFound, "NOT_REGISTERED", "Register this Google account first")
		}
		return u, err
	}
	identifier := strings.ToLower(strings.TrimSpace(c.Identifier))
	if !s.targets.Allow("l:" + identifier) {
		return User{}, apperr.TooMany()
	}
	column := "username"
	if strings.HasPrefix(identifier, "+") {
		column = "phone"
	}
	u, _, err := findUser(db, column, identifier)
	if err != nil {
		return User{}, err
	}
	if !s.matches(u.PasswordHash, c.Password) {
		return User{}, apperr.New(http.StatusUnauthorized, "LOGIN_FAILED", "Wrong sign-in details")
	}
	return u, nil
}

// Challenge returns a single-use nonce for a known device to sign.
func (s *Service) Challenge(ctx context.Context, deviceID string) ([]byte, error) {
	nonce := make([]byte, 32)
	rand.Read(nonce)
	err := s.DB.WithContext(ctx).Exec(`INSERT INTO login_challenges (device_id, nonce, expires_at)
		SELECT id, ?, ? FROM devices WHERE id = ? AND status <> 'revoked'
		ON CONFLICT (device_id) DO UPDATE SET nonce = excluded.nonce, expires_at = excluded.expires_at`,
		nonce, time.Now().Add(5*time.Minute), deviceID).Error
	// The same answer for an unknown device, so ids cannot be probed.
	return nonce, err
}

type Login struct {
	Credential
	// A known device sends its id and a signature over SignedBytes("login", device_id, nonce).
	DeviceID  string `json:"device_id"`
	Signature []byte `json:"signature"`
	// A new device sends its keys instead and waits for approval.
	Device *NewDevice `json:"device"`
}

// SignIn never makes a new device trusted: that takes the identity key.
func (s *Service) SignIn(ctx context.Context, l Login) (Result, error) {
	user, err := s.authenticate(ctx, l.Credential)
	if err != nil {
		return Result{}, err
	}
	var result Result
	result.User = user
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		switch {
		case l.Device != nil:
			if err := l.Device.check(); err != nil {
				return err
			}
			var pending int64
			if err := tx.Raw("SELECT count(*) FROM devices WHERE user_id = ? AND status <> 'revoked'", user.ID).Scan(&pending).Error; err != nil {
				return err
			}
			if pending >= 5 {
				return apperr.Conflict("TOO_MANY_DEVICES", "Remove a device first")
			}
			result.Device = Device{ID: rand.Text(), UserID: user.ID, Name: l.Device.Name, SigningKey: l.Device.SigningKey,
				DHKey: l.Device.DHKey, Status: "pending", CreatedAt: time.Now().UTC()}
			if err := insertDevice(tx, result.Device); err != nil {
				return err
			}
		default:
			device, err := activeDevice(tx, user.ID, l.DeviceID)
			if errors.Is(err, errNoDevice) {
				return apperr.Unauthorized()
			} else if err != nil {
				return err
			}
			var challenge struct{ Nonce []byte }
			ok, err := one(tx, &challenge, "DELETE FROM login_challenges WHERE device_id = ? AND expires_at > now() RETURNING nonce", device.ID)
			if err != nil {
				return err
			}
			if !ok || !Verify(device.SigningKey, SignedBytes("login", []byte(device.ID), challenge.Nonce), l.Signature) {
				return apperr.Unauthorized()
			}
			result.Device = device
		}
		result.Token, err = newSession(tx, result.Device.ID)
		return err
	})
	if err == nil && l.Device != nil {
		s.notifyOwn(ctx, user.ID, "device.changed", result.Device)
	}
	return result, err
}

// Reset is for a lost phone: a new identity key, every old device revoked. Old
// messages cannot be recovered, and contacts see that the key changed.
func (s *Service) Reset(ctx context.Context, c Credential, identityKey []byte, d NewDevice) (Result, error) {
	user, err := s.authenticate(ctx, c)
	if err != nil {
		return Result{}, err
	}
	if _, err := s.checkNewAccount(user.Username, identityKey, d); err != nil {
		return Result{}, err
	}
	device := Device{ID: rand.Text(), UserID: user.ID, Name: d.Name, SigningKey: d.SigningKey, DHKey: d.DHKey,
		IdentitySignature: d.IdentitySignature, Status: "active", CreatedAt: time.Now().UTC()}
	result := Result{Device: device}
	var revoked []string
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if revoked, err = revokeDevices(tx, user.ID, ""); err != nil {
			return err
		}
		if err := tx.Exec("UPDATE users SET identity_key = ?, identity_version = identity_version + 1 WHERE id = ?", identityKey, user.ID).Error; err != nil {
			return err
		}
		if err := insertDevice(tx, device); err != nil {
			return err
		}
		if err := s.membershipChanged(tx, user.ID, true); err != nil {
			return err
		}
		result.Token, err = newSession(tx, device.ID)
		return err
	})
	if err != nil {
		return Result{}, err
	}
	s.dropped(ctx, user.ID, revoked)
	user.IdentityKey, user.IdentityVersion = identityKey, user.IdentityVersion+1
	result.User = user
	return result, nil
}

// Session resolves a bearer token on every request, so revocation is immediate.
func (s *Service) Session(ctx context.Context, token string) (Session, error) {
	var session Session
	ok, err := one(s.DB.WithContext(ctx), &session, `SELECT u.id AS user_id, u.username, d.id AS device_id, d.status
		FROM sessions s JOIN devices d ON d.id = s.device_id JOIN users u ON u.id = d.user_id
		WHERE s.token_hash = ? AND s.expires_at > now() AND d.status <> 'revoked'`, hash(token))
	if err == nil && !ok {
		err = apperr.Unauthorized()
	}
	return session, err
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.DB.WithContext(ctx).Exec("DELETE FROM sessions WHERE token_hash = ?", hash(token)).Error
}

type Account struct {
	User    User     `json:"user"`
	Devices []Device `json:"devices"`
}

func (s *Service) Account(ctx context.Context, userID string) (Account, error) {
	db := s.DB.WithContext(ctx)
	user, _, err := findUser(db, "id", userID)
	if err != nil {
		return Account{}, err
	}
	a := Account{User: user, Devices: []Device{}}
	err = db.Raw("SELECT "+deviceColumns+" FROM devices WHERE user_id = ? AND status <> 'revoked' ORDER BY created_at", userID).Scan(&a.Devices).Error
	return a, err
}

// Approve activates a pending device with the identity key's signature over it.
func (s *Service) Approve(ctx context.Context, by Session, deviceID string, signature []byte) error {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, _, err := findUser(tx, "id", by.UserID)
		if err != nil {
			return err
		}
		device, err := activeDevice(tx, by.UserID, deviceID)
		if errors.Is(err, errNoDevice) || (err == nil && device.Status != "pending") {
			return apperr.NotFound()
		} else if err != nil {
			return err
		}
		d := NewDevice{SigningKey: device.SigningKey, DHKey: device.DHKey, IdentitySignature: signature}
		if !d.signedBy(user.IdentityKey, user.Username) {
			return apperr.Invalid("The device is not signed by the identity key")
		}
		if err := tx.Exec("UPDATE devices SET status = 'active', identity_signature = ? WHERE id = ?", signature, device.ID).Error; err != nil {
			return err
		}
		return s.membershipChanged(tx, by.UserID, false)
	})
	if err == nil {
		s.notifyOwn(ctx, by.UserID, "device.changed", map[string]any{"id": deviceID, "status": "active"})
	}
	return err
}

// Revoke removes one device; every conversation must then use new keys.
func (s *Service) Revoke(ctx context.Context, by Session, deviceID string) error {
	var revoked []string
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		if revoked, err = revokeDevices(tx, by.UserID, deviceID); err != nil {
			return err
		}
		if len(revoked) == 0 {
			return apperr.NotFound()
		}
		return s.membershipChanged(tx, by.UserID, true)
	})
	if err == nil {
		s.dropped(ctx, by.UserID, revoked)
	}
	return err
}

func (s *Service) membershipChanged(tx *gorm.DB, userID string, rekey bool) error {
	if s.MembershipChanged == nil {
		return nil
	}
	return s.MembershipChanged(tx, userID, rekey)
}

func (s *Service) dropped(ctx context.Context, userID string, deviceIDs []string) {
	for _, id := range deviceIDs {
		s.Events.Disconnect(id)
	}
	if s.DevicesRevoked != nil {
		s.DevicesRevoked(ctx, userID, deviceIDs)
	}
}

func (s *Service) notifyOwn(ctx context.Context, userID, event string, data any) {
	var ids []string
	if err := s.DB.WithContext(ctx).Raw("SELECT id FROM devices WHERE user_id = ? AND status = 'active'", userID).Scan(&ids).Error; err == nil {
		s.Events.Notify(ids, event, data)
	}
}
