// Package keys is the public key directory. A sender claims one bundle per device
// of the recipient and derives the secret on their own device (PQXDH-style, X25519
// with ML-KEM-768). The server never holds anything that can decrypt.
package keys

import (
	"context"
	"crypto/mlkem"
	"encoding/binary"
	"time"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/platform/apperr"
)

// Suite names the key agreement the apps use; it is part of every signature.
const Suite = "pqxdh-x25519-mlkem768-v1"

const (
	KindEC  = "ec"
	KindKEM = "kem"

	maxUpload = 100
	maxStored = 200
	lowStock  = 20
)

type Prekey struct {
	KeyID     int64  `json:"key_id"`
	PublicKey []byte `json:"public_key"`
	Signature []byte `json:"signature,omitempty"`
}

// SignedBytes is what the device signing key signs for a prekey. class is "signed"
// for the reusable key and "one-time" for the others.
func SignedBytes(class, kind string, keyID int64, publicKey []byte) []byte {
	id := binary.BigEndian.AppendUint64(nil, uint64(keyID))
	return identity.SignedBytes("prekey", []byte(Suite), []byte(class), []byte(kind), id, publicKey)
}

// check validates a key, and its signature unless it is a one-time EC key.
func check(signingKey []byte, class, kind string, k Prekey) error {
	switch kind {
	case KindEC:
		if !identity.ValidX25519(k.PublicKey) {
			return apperr.Invalid("Invalid X25519 prekey")
		}
	case KindKEM:
		if _, err := mlkem.NewEncapsulationKey768(k.PublicKey); err != nil {
			return apperr.Invalid("Invalid ML-KEM-768 prekey")
		}
	}
	mustSign := class == "signed" || kind == KindKEM
	if k.KeyID < 1 || mustSign && !identity.Verify(signingKey, SignedBytes(class, kind, k.KeyID, k.PublicKey), k.Signature) {
		return apperr.Invalid("Invalid prekey id or signature")
	}
	return nil
}

type Upload struct {
	SignedEC      *Prekey  `json:"signed_ec"`
	LastResortKEM *Prekey  `json:"last_resort_kem"`
	OneTimeEC     []Prekey `json:"one_time_ec"`
	OneTimeKEM    []Prekey `json:"one_time_kem"`
}

type Count struct {
	EC  int64 `json:"one_time_ec"`
	KEM int64 `json:"one_time_kem"`
}

type Service struct{ DB *gorm.DB }

// Store saves the caller's public prekeys.
func (s *Service) Store(ctx context.Context, by identity.Session, u Upload) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// A struct, because GORM reads a bare []byte as a list of rows.
		var device struct{ SigningKey []byte }
		// The row lock serialises uploads of one device.
		if err := tx.Raw("SELECT signing_key FROM devices WHERE id = ? FOR UPDATE", by.DeviceID).Scan(&device).Error; err != nil {
			return err
		}
		signingKey := device.SigningKey
		for kind, k := range map[string]*Prekey{KindEC: u.SignedEC, KindKEM: u.LastResortKEM} {
			if k == nil {
				continue
			}
			if err := check(signingKey, "signed", kind, *k); err != nil {
				return err
			}
			err := tx.Exec(`INSERT INTO signed_prekeys (device_id, kind, key_id, public_key, signature) VALUES (?,?,?,?,?)
				ON CONFLICT (device_id, kind) DO UPDATE SET key_id = excluded.key_id, public_key = excluded.public_key, signature = excluded.signature`,
				by.DeviceID, kind, k.KeyID, k.PublicKey, k.Signature).Error
			if err != nil {
				return err
			}
		}
		for kind, list := range map[string][]Prekey{KindEC: u.OneTimeEC, KindKEM: u.OneTimeKEM} {
			if err := storeOneTime(tx, by.DeviceID, signingKey, kind, list); err != nil {
				return err
			}
		}
		return nil
	})
}

func storeOneTime(tx *gorm.DB, deviceID string, signingKey []byte, kind string, list []Prekey) error {
	if len(list) == 0 {
		return nil
	}
	var highest, stored int64
	if err := tx.Raw("SELECT highest FROM prekey_counters WHERE device_id = ? AND kind = ?", deviceID, kind).Scan(&highest).Error; err != nil {
		return err
	}
	if err := tx.Raw("SELECT count(*) FROM one_time_prekeys WHERE device_id = ? AND kind = ?", deviceID, kind).Scan(&stored).Error; err != nil {
		return err
	}
	if len(list) > maxUpload || stored+int64(len(list)) > maxStored {
		return apperr.Invalid("Too many prekeys")
	}
	for _, k := range list {
		// Ids only rise, so a used key can never be uploaded again.
		if k.KeyID <= highest {
			return apperr.Conflict("KEY_ID_REUSED", "Prekey ids must increase")
		}
		if err := check(signingKey, "one-time", kind, k); err != nil {
			return err
		}
		highest = k.KeyID
		if err := tx.Exec("INSERT INTO one_time_prekeys (device_id, kind, key_id, public_key, signature) VALUES (?,?,?,?,?)",
			deviceID, kind, k.KeyID, k.PublicKey, k.Signature).Error; err != nil {
			return err
		}
	}
	return tx.Exec(`INSERT INTO prekey_counters (device_id, kind, highest) VALUES (?,?,?)
		ON CONFLICT (device_id, kind) DO UPDATE SET highest = excluded.highest`, deviceID, kind, highest).Error
}

func (s *Service) Count(ctx context.Context, deviceID string) (Count, error) {
	var c Count
	err := s.DB.WithContext(ctx).Raw(`SELECT count(*) FILTER (WHERE kind = 'ec') AS ec,
		count(*) FILTER (WHERE kind = 'kem') AS kem FROM one_time_prekeys WHERE device_id = ?`, deviceID).Scan(&c).Error
	return c, err
}

// Bundle is what a sender needs to open a session with one device.
type Bundle struct {
	DeviceID          string    `json:"device_id"`
	SigningKey        []byte    `json:"signing_key"`
	DHKey             []byte    `json:"dh_key" gorm:"column:dh_key"`
	IdentitySignature []byte    `json:"identity_signature"`
	CreatedAt         time.Time `json:"-"`
	SignedEC          *Prekey   `json:"signed_ec" gorm:"-"`
	KEM               *Prekey   `json:"kem" gorm:"-"`
	KEMIsLastResort   bool      `json:"kem_is_last_resort" gorm:"-"`
	OneTimeEC         *Prekey   `json:"one_time_ec,omitempty" gorm:"-"`
}

type Claim struct {
	UserID          string   `json:"user_id"`
	Suite           string   `json:"suite"`
	IdentityKey     []byte   `json:"identity_key"`
	IdentityVersion int      `json:"identity_version"`
	Devices         []Bundle `json:"devices" gorm:"-"`
}

// Claim hands out one-time keys once each. Only someone in a conversation with the
// target, or the target's own devices, may ask.
func (s *Service) Claim(ctx context.Context, by identity.Session, userID string) (Claim, []string, error) {
	claim := Claim{UserID: userID, Suite: Suite, Devices: []Bundle{}}
	var low []string
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var allowed bool
		err := tx.Raw(`SELECT ? = ? OR EXISTS (SELECT 1 FROM members a JOIN members b USING (conversation_id)
			WHERE a.user_id = ? AND b.user_id = ? AND a.removed_at IS NULL AND b.removed_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM blocks WHERE blocker_id = b.user_id AND blocked_id = a.user_id))`,
			by.UserID, userID, by.UserID, userID).Scan(&allowed).Error
		if err != nil {
			return err
		}
		if !allowed {
			return apperr.NotFound()
		}
		if err := tx.Raw("SELECT identity_key, identity_version FROM users WHERE id = ?", userID).Scan(&claim).Error; err != nil {
			return err
		}
		err = tx.Raw(`SELECT id AS device_id, signing_key, dh_key, identity_signature, created_at FROM devices
			WHERE user_id = ? AND status = 'active' AND id <> ? ORDER BY created_at`, userID, by.DeviceID).Scan(&claim.Devices).Error
		if err != nil {
			return err
		}
		for i := range claim.Devices {
			b := &claim.Devices[i]
			if b.SignedEC, err = signed(tx, b.DeviceID, KindEC); err != nil {
				return err
			}
			if b.KEM, err = take(tx, b.DeviceID, KindKEM); err != nil {
				return err
			}
			if b.KEM == nil {
				b.KEMIsLastResort = true
				if b.KEM, err = signed(tx, b.DeviceID, KindKEM); err != nil {
					return err
				}
			}
			if b.OneTimeEC, err = take(tx, b.DeviceID, KindEC); err != nil {
				return err
			}
			var left int64
			if err := tx.Raw("SELECT count(*) FROM one_time_prekeys WHERE device_id = ? AND kind = 'kem'", b.DeviceID).Scan(&left).Error; err != nil {
				return err
			}
			if left < lowStock {
				low = append(low, b.DeviceID)
			}
		}
		return nil
	})
	return claim, low, err
}

func signed(tx *gorm.DB, deviceID, kind string) (*Prekey, error) {
	var k Prekey
	res := tx.Raw("SELECT key_id, public_key, signature FROM signed_prekeys WHERE device_id = ? AND kind = ?", deviceID, kind).Scan(&k)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil, res.Error
	}
	return &k, nil
}

// take removes and returns one key; SKIP LOCKED keeps two claimers off the same row.
func take(tx *gorm.DB, deviceID, kind string) (*Prekey, error) {
	var k Prekey
	res := tx.Raw(`DELETE FROM one_time_prekeys WHERE (device_id, kind, key_id) =
		(SELECT device_id, kind, key_id FROM one_time_prekeys WHERE device_id = ? AND kind = ?
		ORDER BY key_id LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING key_id, public_key, signature`, deviceID, kind).Scan(&k)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil, res.Error
	}
	return &k, nil
}
