// Package identity owns accounts, devices and sessions. Private keys never reach it:
// it stores public keys and checks signatures made on the user's device.
package identity

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"regexp"
	"runtime"
	"strings"

	"golang.org/x/crypto/argon2"

	"nepali-panchanga-be/internal/platform/apperr"
)

var (
	usernamePattern = regexp.MustCompile(`^[a-z0-9_.]{3,30}$`)
	phonePattern    = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// SignedBytes is the exact message a client signs: a domain label and each field
// preceded by its length, so no two inputs encode alike. See docs/security/e2ee.md.
func SignedBytes(label string, fields ...[]byte) []byte {
	signed := []byte("puja-e2ee-v1\x00" + label + "\x00")
	for _, field := range fields {
		signed = binary.BigEndian.AppendUint32(signed, uint32(len(field)))
		signed = append(signed, field...)
	}
	return signed
}

// Verify reports whether signature is valid Ed25519 over message.
func Verify(publicKey, message, signature []byte) bool {
	return len(publicKey) == ed25519.PublicKeySize && ed25519.Verify(publicKey, message, signature)
}

// ValidX25519 rejects wrong lengths and low-order points.
func ValidX25519(key []byte) bool {
	public, err := ecdh.X25519().NewPublicKey(key)
	if err != nil {
		return false
	}
	private, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return false
	}
	_, err = private.ECDH(public)
	return err == nil
}

// NewDevice is the public half of a device's keys.
type NewDevice struct {
	Name       string `json:"name"`
	SigningKey []byte `json:"signing_key"` // Ed25519
	DHKey      []byte `json:"dh_key"`      // X25519
	// IdentitySignature is the account identity key's signature over
	// SignedBytes("device", username, signing_key, dh_key).
	IdentitySignature []byte `json:"identity_signature"`
}

func (newDevice NewDevice) check() error {
	if len(newDevice.SigningKey) != ed25519.PublicKeySize || !ValidX25519(newDevice.DHKey) || len(newDevice.Name) > 60 {
		return apperr.Invalid("Invalid device keys")
	}
	return nil
}

func (newDevice NewDevice) signedBy(identityKey []byte, username string) bool {
	return Verify(identityKey, SignedBytes("device", []byte(username), newDevice.SigningKey, newDevice.DHKey), newDevice.IdentitySignature)
}

// Each hash takes 19 MiB, so only a few run at a time and the rest wait their
// turn: a rush of sign-ins must not exhaust the memory.
var hashing = make(chan struct{}, max(2, runtime.NumCPU()))

func argon(password string, salt []byte) []byte {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
}

// Argon2id with the OWASP minimum parameters.
func hashPassword(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	key := argon(password, salt)
	return base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key)
}

func passwordMatches(stored, password string) bool {
	salt64, key64, ok := strings.Cut(stored, "$")
	if !ok {
		return false
	}
	salt, errSalt := base64.RawStdEncoding.DecodeString(salt64)
	key, errKey := base64.RawStdEncoding.DecodeString(key64)
	if errSalt != nil || errKey != nil {
		return false
	}
	return subtle.ConstantTimeCompare(key, argon(password, salt)) == 1
}

func checkPassword(password string) error {
	if len(password) < 10 || len(password) > 200 {
		return apperr.Invalid("Password must be 10 to 200 characters")
	}
	return nil
}

func hash(value string) []byte {
	digest := sha256.Sum256([]byte(value))
	return digest[:]
}
