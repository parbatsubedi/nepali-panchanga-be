package identity

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"log/slog"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"nepali-panchanga-be/internal/platform/apperr"
	"nepali-panchanga-be/internal/platform/events"
	"nepali-panchanga-be/internal/platform/google"
	"nepali-panchanga-be/internal/platform/locale"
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
	Database *gorm.DB
	Mail     *mailcheck.Checker
	Send     notify.Sender
	Google   GoogleVerifier // nil when no client id is configured
	Events   events.Notifier
	// DevicesRevoked, when set, lets calls drop the devices that lost access.
	DevicesRevoked func(ctx context.Context, userID string, deviceIDs []string)
	// MembershipChanged rotates the epoch of every conversation of a user.
	MembershipChanged func(transaction *gorm.DB, userID string, rekey bool) error

	// hashing bounds how many password hashes use memory at once.
	hashing chan struct{}
	targets *apperr.Limiter
}

func NewService(database *gorm.DB, mail *mailcheck.Checker, send notify.Sender, events events.Notifier) *Service {
	return &Service{Database: database, Mail: mail, Send: send, Events: events,
		hashing: make(chan struct{}, 4), targets: apperr.NewLimiter(5, 15*time.Minute)}
}

// Result is what every sign-in returns.
type Result struct {
	Token  string `json:"token,omitempty"`
	User   User   `json:"user"`
	Device Device `json:"device"`
}

func (identityService *Service) hash(password string) string {
	identityService.hashing <- struct{}{}
	defer func() { <-identityService.hashing }()
	return hashPassword(password)
}

func (identityService *Service) matches(stored *string, password string) bool {
	identityService.hashing <- struct{}{}
	defer func() { <-identityService.hashing }()
	if stored == nil {
		// Spend the same time, so a missing account looks like a wrong password.
		hashPassword(password)
		return false
	}
	return passwordMatches(*stored, password)
}

func code() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	digits := "000000" + number.String()
	return digits[len(digits)-6:], nil
}

// StartEmail checks the address and sends a code to the email. The mobile number
// is a name to sign in with; it is not verified until SMS codes are turned on.
func (identityService *Service) StartEmail(ctx context.Context, phone, email string) (string, error) {
	if !phonePattern.MatchString(phone) {
		return "", apperr.Invalid("Enter the mobile number with its country code, like +9779812345678")
	}
	email, err := identityService.Mail.Check(ctx, email)
	if err != nil {
		return "", apperr.New(http.StatusBadRequest, "EMAIL_REJECTED", err.Error())
	}
	// Per target as well as per IP, so nobody can flood someone else's phone or inbox.
	if !identityService.targets.Allow("p:"+phone) || !identityService.targets.Allow("e:"+email) {
		return "", apperr.TooMany()
	}
	emailCode, err := code()
	if err != nil {
		return "", err
	}
	id := rand.Text()
	database := identityService.Database.WithContext(ctx)
	if err := database.Exec("DELETE FROM verifications WHERE expires_at < now()").Error; err != nil {
		return "", err
	}
	err = database.Exec("INSERT INTO verifications (id, phone, email, phone_code, email_code, expires_at) VALUES (?,?,?,?,?,?)",
		id, phone, email, hash(""), hash(emailCode), time.Now().Add(codeTTL)).Error
	if err != nil {
		return "", err
	}
	message, err := notify.CodeEmail(locale.Text(ctx, "en", "ne"), emailCode, codeTTL)
	if err != nil {
		return "", err
	}
	err = identityService.Send.Email(ctx, email, message)
	return id, err
}

type EmailRegistration struct {
	RegistrationID string `json:"registration_id"`
	EmailCode      string `json:"email_code"`
	Name
	Username    string    `json:"username"`
	Password    string    `json:"password"`
	IdentityKey []byte    `json:"identity_key"`
	Device      NewDevice `json:"device"`
}

// VerifyEmail says whether the code is right, before the rest of the form is asked for.
func (identityService *Service) VerifyEmail(ctx context.Context, registrationID, emailCode string) error {
	_, _, err := identityService.verification(ctx, registrationID, emailCode)
	return err
}

// verification counts the attempt before comparing, and gives it back when the code is right.
func (identityService *Service) verification(ctx context.Context, registrationID, emailCode string) (phone, email string, err error) {
	database := identityService.Database.WithContext(ctx)
	var verification struct {
		Phone, Email string
		EmailCode    []byte
	}
	ok, err := one(database, &verification, `UPDATE verifications SET attempts = attempts + 1
		WHERE id = ? AND expires_at > now() AND attempts < ? RETURNING phone, email, email_code`,
		registrationID, maxCodeAttempts)
	if err != nil {
		return "", "", err
	}
	if !ok || subtle.ConstantTimeCompare(verification.EmailCode, hash(emailCode)) != 1 {
		return "", "", apperr.New(http.StatusBadRequest, "CODE_INVALID", "Wrong or expired code")
	}
	err = database.Exec("UPDATE verifications SET attempts = attempts - 1 WHERE id = ?", registrationID).Error
	return verification.Phone, verification.Email, err
}

// RegisterEmail creates the account once the email code is right. It does not
// sign in: the person does that next.
func (identityService *Service) RegisterEmail(ctx context.Context, registration EmailRegistration) (Result, error) {
	if err := checkPassword(registration.Password); err != nil {
		return Result{}, err
	}
	name, err := registration.Name.tidy()
	if err != nil {
		return Result{}, err
	}
	username, err := identityService.checkNewAccount(registration.Username, registration.IdentityKey, registration.Device)
	if err != nil {
		return Result{}, err
	}
	database := identityService.Database.WithContext(ctx)
	phone, email, err := identityService.verification(ctx, registration.RegistrationID, registration.EmailCode)
	if err != nil {
		return Result{}, err
	}
	passwordHash := identityService.hash(registration.Password)
	user := User{ID: rand.Text(), Username: username, FirstName: name.FirstName, LastName: name.LastName, Phone: &phone, Email: email,
		PasswordHash: &passwordHash, IdentityKey: registration.IdentityKey, IdentityVersion: 1}
	result, err := identityService.create(ctx, user, registration.Device, false)
	if err == nil {
		err = database.Exec("DELETE FROM verifications WHERE id = ?", registration.RegistrationID).Error
	}
	return result, err
}

type GoogleRegistration struct {
	Name
	IDToken     string    `json:"id_token"`
	Username    string    `json:"username"`
	IdentityKey []byte    `json:"identity_key"`
	Device      NewDevice `json:"device"`
}

// RegisterGoogle creates an account for an email Google has verified.
func (identityService *Service) RegisterGoogle(ctx context.Context, registration GoogleRegistration) (Result, error) {
	googleAccount, err := identityService.google(ctx, registration.IDToken)
	if err != nil {
		return Result{}, err
	}
	name, err := registration.Name.tidy()
	if err != nil {
		return Result{}, err
	}
	username, err := identityService.checkNewAccount(registration.Username, registration.IdentityKey, registration.Device)
	if err != nil {
		return Result{}, err
	}
	email, err := identityService.Mail.Check(ctx, googleAccount.Email)
	if err != nil {
		return Result{}, apperr.New(http.StatusBadRequest, "EMAIL_REJECTED", err.Error())
	}
	return identityService.create(ctx, User{ID: rand.Text(), Username: username, FirstName: name.FirstName, LastName: name.LastName, Email: email,
		GoogleSub: &googleAccount.Subject, IdentityKey: registration.IdentityKey, IdentityVersion: 1}, registration.Device, true)
}

func (identityService *Service) google(ctx context.Context, idToken string) (google.Identity, error) {
	if identityService.Google == nil {
		return google.Identity{}, apperr.New(http.StatusServiceUnavailable, "GOOGLE_DISABLED", "Google sign-in is not configured")
	}
	googleAccount, err := identityService.Google.Verify(ctx, idToken)
	if errors.Is(err, google.ErrToken) {
		return googleAccount, apperr.Unauthorized()
	}
	return googleAccount, err
}

func (identityService *Service) checkNewAccount(username string, identityKey []byte, newDevice NewDevice) (string, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if !usernamePattern.MatchString(username) {
		return "", apperr.Invalid("Username must be 3 to 30 letters, digits, dots or underscores")
	}
	if err := newDevice.check(); err != nil {
		return "", err
	}
	if !newDevice.signedBy(identityKey, username) {
		return "", apperr.Invalid("The device is not signed by the identity key")
	}
	return username, nil
}

// create stores the account with its first device, which is active, and starts
// a session on it when signIn is set.
func (identityService *Service) create(ctx context.Context, user User, newDevice NewDevice, signIn bool) (Result, error) {
	device := Device{ID: rand.Text(), UserID: user.ID, Name: newDevice.Name, SigningKey: newDevice.SigningKey, DHKey: newDevice.DHKey,
		IdentitySignature: newDevice.IdentitySignature, Status: "active", CreatedAt: time.Now().UTC()}
	user.Role = RoleUser // the database default; told to the client
	user.FullName = strings.TrimSpace(user.FirstName + " " + user.LastName)
	user.Initials = Initials(user.FullName, user.Username)
	var token string
	err := identityService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		var inserted struct{ CountryCode *string }
		_, err := one(transaction, &inserted, `INSERT INTO users (id, username, first_name, last_name, phone, email, google_sub, password_hash, identity_key, country_code)
			VALUES (?,?,?,?,?,?,?,?,?, (SELECT dial_code FROM country_codes WHERE starts_with(?, dial_code) ORDER BY length(dial_code) DESC LIMIT 1))
			RETURNING country_code`,
			user.ID, user.Username, user.FirstName, user.LastName, user.Phone, user.Email, user.GoogleSub, user.PasswordHash, user.IdentityKey, user.Phone)
		user.CountryCode = inserted.CountryCode
		if err != nil {
			return err
		}
		if err := insertDevice(transaction, device); err != nil || !signIn {
			return err
		}
		token, err = newSession(transaction, device.ID)
		return err
	})
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return Result{}, apperr.Conflict("ACCOUNT_EXISTS", "That username, number or email is already registered")
	}
	if err == nil {
		identityService.record(ctx, user.ID, ActionRegistered, device.ID, "")
		identityService.welcome(ctx, user)
	}
	return Result{Token: token, User: user, Device: device}, err
}

// welcome emails the username the server made. The account exists either way,
// so a mail server that is slow or down does not hold up or fail registration.
func (identityService *Service) welcome(ctx context.Context, user User) {
	message, err := notify.WelcomeEmail(locale.Text(ctx, "en", "ne"), user.Username)
	if err != nil {
		slog.Error("welcome email", "error", err)
		return
	}
	go func() {
		if err := identityService.Send.Email(context.WithoutCancel(ctx), user.Email, message); err != nil {
			slog.Error("welcome email", "error", err)
		}
	}()
}

func newSession(transaction *gorm.DB, deviceID string) (string, error) {
	token := rand.Text() + rand.Text()
	// GORM spreads a []byte that directly follows "(", so it is never first.
	err := transaction.Exec("INSERT INTO sessions (device_id, token_hash, expires_at) VALUES (?,?,?)",
		deviceID, hash(token), time.Now().Add(sessionTTL)).Error
	return token, err
}

// Credential proves who is signing in: a password, or a Google ID token.
type Credential struct {
	Identifier string `json:"identifier"` // username or mobile number
	Password   string `json:"password"`
	IDToken    string `json:"id_token"`
}

func (identityService *Service) authenticate(ctx context.Context, credential Credential) (User, error) {
	database := identityService.Database.WithContext(ctx)
	if credential.IDToken != "" {
		googleAccount, err := identityService.google(ctx, credential.IDToken)
		if err != nil {
			return User{}, err
		}
		user, ok, err := findUser(database, "google_sub", googleAccount.Subject)
		if err == nil && !ok {
			err = apperr.New(http.StatusNotFound, "NOT_REGISTERED", "Register this Google account first")
		}
		return user, err
	}
	identifier := strings.ToLower(strings.TrimSpace(credential.Identifier))
	if !identityService.targets.Allow("l:" + identifier) {
		return User{}, apperr.TooMany()
	}
	column := "username"
	if strings.HasPrefix(identifier, "+") {
		column = "phone"
	}
	user, _, err := findUser(database, column, identifier)
	if err != nil {
		return User{}, err
	}
	if !identityService.matches(user.PasswordHash, credential.Password) {
		if user.ID != "" {
			identityService.record(ctx, user.ID, ActionSignInFailed, "", "")
		}
		return User{}, apperr.New(http.StatusUnauthorized, "LOGIN_FAILED", "Wrong sign-in details")
	}
	return user, nil
}

// Challenge returns a single-use nonce for a known device to sign.
func (identityService *Service) Challenge(ctx context.Context, deviceID string) ([]byte, error) {
	nonce := make([]byte, 32)
	rand.Read(nonce)
	err := identityService.Database.WithContext(ctx).Exec(`INSERT INTO login_challenges (device_id, nonce, expires_at)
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
func (identityService *Service) SignIn(ctx context.Context, login Login) (Result, error) {
	user, err := identityService.authenticate(ctx, login.Credential)
	if err != nil {
		return Result{}, err
	}
	var result Result
	result.User = user
	err = identityService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		switch {
		case login.Device != nil:
			if err := login.Device.check(); err != nil {
				return err
			}
			var pending int64
			if err := transaction.Raw("SELECT count(*) FROM devices WHERE user_id = ? AND status <> 'revoked'", user.ID).Scan(&pending).Error; err != nil {
				return err
			}
			if pending >= 5 {
				return apperr.Conflict("TOO_MANY_DEVICES", "Remove a device first")
			}
			result.Device = Device{ID: rand.Text(), UserID: user.ID, Name: login.Device.Name, SigningKey: login.Device.SigningKey,
				DHKey: login.Device.DHKey, Status: "pending", CreatedAt: time.Now().UTC()}
			if err := insertDevice(transaction, result.Device); err != nil {
				return err
			}
		default:
			device, err := activeDevice(transaction, user.ID, login.DeviceID)
			if errors.Is(err, errNoDevice) {
				return apperr.Unauthorized()
			} else if err != nil {
				return err
			}
			var challenge struct{ Nonce []byte }
			ok, err := one(transaction, &challenge, "DELETE FROM login_challenges WHERE device_id = ? AND expires_at > now() RETURNING nonce", device.ID)
			if err != nil {
				return err
			}
			if !ok || !Verify(device.SigningKey, SignedBytes("login", []byte(device.ID), challenge.Nonce), login.Signature) {
				return apperr.Unauthorized()
			}
			result.Device = device
		}
		result.Token, err = newSession(transaction, result.Device.ID)
		return err
	})
	if err != nil {
		return result, err
	}
	detail := ""
	if login.Device != nil {
		detail = "new device"
	}
	identityService.record(ctx, user.ID, ActionSignedIn, result.Device.ID, detail)
	if login.Device != nil {
		identityService.notifyOwn(ctx, user.ID, "device.changed", result.Device)
	}
	return result, err
}

// Reset is for a lost phone: a new identity key, every old device revoked. Old
// messages cannot be recovered, and contacts see that the key changed.
func (identityService *Service) Reset(ctx context.Context, credential Credential, identityKey []byte, newDevice NewDevice) (Result, error) {
	user, err := identityService.authenticate(ctx, credential)
	if err != nil {
		return Result{}, err
	}
	if _, err := identityService.checkNewAccount(user.Username, identityKey, newDevice); err != nil {
		return Result{}, err
	}
	device := Device{ID: rand.Text(), UserID: user.ID, Name: newDevice.Name, SigningKey: newDevice.SigningKey, DHKey: newDevice.DHKey,
		IdentitySignature: newDevice.IdentitySignature, Status: "active", CreatedAt: time.Now().UTC()}
	result := Result{Device: device}
	var revoked []string
	err = identityService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if revoked, err = revokeDevices(transaction, user.ID, ""); err != nil {
			return err
		}
		if err := transaction.Exec("UPDATE users SET identity_key = ?, identity_version = identity_version + 1 WHERE id = ?", identityKey, user.ID).Error; err != nil {
			return err
		}
		if err := insertDevice(transaction, device); err != nil {
			return err
		}
		if err := identityService.membershipChanged(transaction, user.ID, true); err != nil {
			return err
		}
		result.Token, err = newSession(transaction, device.ID)
		return err
	})
	if err != nil {
		return Result{}, err
	}
	identityService.record(ctx, user.ID, ActionIdentityReset, device.ID, "")
	identityService.dropped(ctx, user.ID, revoked)
	user.IdentityKey, user.IdentityVersion = identityKey, user.IdentityVersion+1
	result.User = user
	return result, nil
}

// Purge deletes sessions that have run out (only signing out removes them
// otherwise) and activity older than a year.
func (identityService *Service) Purge(ctx context.Context) error {
	database := identityService.Database.WithContext(ctx)
	if err := database.Exec("DELETE FROM user_activity WHERE created_at < ?", time.Now().Add(-activityTTL)).Error; err != nil {
		return err
	}
	return database.Exec("DELETE FROM sessions WHERE expires_at < now()").Error
}

// Session resolves a bearer token on every request, so revocation is immediate.
func (identityService *Service) Session(ctx context.Context, token string) (Session, error) {
	var session Session
	ok, err := one(identityService.Database.WithContext(ctx), &session, `SELECT u.id AS user_id, u.username, d.id AS device_id, d.status, u.role
		FROM sessions s JOIN devices d ON d.id = s.device_id JOIN users u ON u.id = d.user_id
		WHERE s.token_hash = ? AND s.expires_at > now() AND d.status <> 'revoked'`, hash(token))
	if err == nil && !ok {
		err = apperr.Unauthorized()
	}
	return session, err
}

func (identityService *Service) Logout(ctx context.Context, token string, caller Session) error {
	err := identityService.Database.WithContext(ctx).Exec("DELETE FROM sessions WHERE token_hash = ?", hash(token)).Error
	if err == nil {
		identityService.record(ctx, caller.UserID, ActionSignedOut, caller.DeviceID, "")
	}
	return err
}

type Account struct {
	User        User         `json:"user"`
	Devices     []Device     `json:"devices"`
	Permissions []Permission `json:"permissions"`
}

func (identityService *Service) Account(ctx context.Context, userID string) (Account, error) {
	database := identityService.Database.WithContext(ctx)
	user, _, err := findUser(database, "id", userID)
	if err != nil {
		return Account{}, err
	}
	account := Account{User: user, Devices: []Device{}, Permissions: user.Role.Permissions()}
	err = database.Raw("SELECT "+deviceColumns+" FROM devices WHERE user_id = ? AND status <> 'revoked' ORDER BY created_at", userID).Scan(&account.Devices).Error
	return account, err
}

// Approve activates a pending device with the identity key's signature over it.
func (identityService *Service) Approve(ctx context.Context, caller Session, deviceID string, signature []byte) error {
	err := identityService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		user, _, err := findUser(transaction, "id", caller.UserID)
		if err != nil {
			return err
		}
		device, err := activeDevice(transaction, caller.UserID, deviceID)
		if errors.Is(err, errNoDevice) || (err == nil && device.Status != "pending") {
			return apperr.NotFound()
		} else if err != nil {
			return err
		}
		newDevice := NewDevice{SigningKey: device.SigningKey, DHKey: device.DHKey, IdentitySignature: signature}
		if !newDevice.signedBy(user.IdentityKey, user.Username) {
			return apperr.Invalid("The device is not signed by the identity key")
		}
		if err := transaction.Exec("UPDATE devices SET status = 'active', identity_signature = ? WHERE id = ?", signature, device.ID).Error; err != nil {
			return err
		}
		return identityService.membershipChanged(transaction, caller.UserID, false)
	})
	if err == nil {
		identityService.record(ctx, caller.UserID, ActionDeviceApproved, deviceID, "")
		identityService.notifyOwn(ctx, caller.UserID, "device.changed", map[string]any{"id": deviceID, "status": "active"})
	}
	return err
}

// Revoke removes one device; every conversation must then use new keys.
func (identityService *Service) Revoke(ctx context.Context, caller Session, deviceID string) error {
	var revoked []string
	err := identityService.Database.WithContext(ctx).Transaction(func(transaction *gorm.DB) (err error) {
		if revoked, err = revokeDevices(transaction, caller.UserID, deviceID); err != nil {
			return err
		}
		if len(revoked) == 0 {
			return apperr.NotFound()
		}
		return identityService.membershipChanged(transaction, caller.UserID, true)
	})
	if err == nil {
		identityService.record(ctx, caller.UserID, ActionDeviceRemoved, deviceID, "")
		identityService.dropped(ctx, caller.UserID, revoked)
	}
	return err
}

func (identityService *Service) membershipChanged(transaction *gorm.DB, userID string, rekey bool) error {
	if identityService.MembershipChanged == nil {
		return nil
	}
	return identityService.MembershipChanged(transaction, userID, rekey)
}

func (identityService *Service) dropped(ctx context.Context, userID string, deviceIDs []string) {
	for _, id := range deviceIDs {
		identityService.Events.Disconnect(id)
	}
	if identityService.DevicesRevoked != nil {
		identityService.DevicesRevoked(ctx, userID, deviceIDs)
	}
}

func (identityService *Service) notifyOwn(ctx context.Context, userID, event string, data any) {
	var ids []string
	if err := identityService.Database.WithContext(ctx).Raw("SELECT id FROM devices WHERE user_id = ? AND status = 'active'", userID).Scan(&ids).Error; err == nil {
		identityService.Events.Notify(ids, event, data)
	}
}
