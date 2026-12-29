// Package sealed keeps secrets encrypted at rest with ML-KEM-768 (post-quantum
// key encapsulation) and AES-256-GCM. A sealed value is bound to its name, so it
// cannot be moved to another variable.
package sealed

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/mlkem"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
)

// Prefix marks a sealed value.
const Prefix = "enc:v1:"

var errOpen = errors.New("cannot open the sealed value: wrong key, wrong name or damaged")

// NewKey returns the private seed to keep safe.
func NewKey() ([]byte, error) {
	key, err := mlkem.GenerateKey768()
	if err != nil {
		return nil, err
	}
	return key.Bytes(), nil
}

func gcm(secret []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// Seal encrypts value for the holder of seed.
func Seal(seed []byte, name, value string) (string, error) {
	key, err := mlkem.NewDecapsulationKey768(seed)
	if err != nil {
		return "", err
	}
	secret, encapsulated := key.EncapsulationKey().Encapsulate()
	aead, err := gcm(secret)
	if err != nil {
		return "", err
	}
	box := aead.Seal(encapsulated, nil, []byte(value), []byte(name))
	return Prefix + base64.RawStdEncoding.EncodeToString(box), nil
}

// Open decrypts a value made by Seal for the same name.
func Open(seed []byte, name, sealed string) (string, error) {
	key, err := mlkem.NewDecapsulationKey768(seed)
	if err != nil {
		return "", err
	}
	box, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(sealed, Prefix))
	if err != nil || len(box) < mlkem.CiphertextSize768 {
		return "", errOpen
	}
	secret, err := key.Decapsulate(box[:mlkem.CiphertextSize768])
	if err != nil {
		return "", errOpen
	}
	aead, err := gcm(secret)
	if err != nil {
		return "", err
	}
	value, err := aead.Open(nil, nil, box[mlkem.CiphertextSize768:], []byte(name))
	if err != nil {
		return "", errOpen
	}
	return string(value), nil
}

func split(line string) (name, value string, ok bool) {
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		return "", "", false
	}
	name, value, ok = strings.Cut(line, "=")
	value = strings.TrimSpace(value)
	if len(value) > 1 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		value = value[1 : len(value)-1]
	}
	return strings.TrimSpace(name), value, ok
}

// SealFile encrypts the named variables of an .env file and leaves the rest as
// it was. It reports which ones it sealed.
func SealFile(seed []byte, content string, names []string) (string, []string, error) {
	var done []string
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		name, value, ok := split(line)
		if !ok || value == "" || strings.HasPrefix(value, Prefix) || !slices.Contains(names, name) {
			continue
		}
		sealed, err := Seal(seed, name, value)
		if err != nil {
			return "", nil, err
		}
		if opened, err := Open(seed, name, sealed); err != nil || opened != value {
			return "", nil, errOpen
		}
		lines[i] = name + "=" + sealed
		done = append(done, name)
	}
	return strings.Join(lines, "\n"), done, nil
}

// OpenFile returns the sealed variables of an .env file as NAME=value pairs.
func OpenFile(seed []byte, content string) ([]string, error) {
	var environment []string
	for _, line := range strings.Split(content, "\n") {
		name, value, ok := split(line)
		if !ok || !strings.HasPrefix(value, Prefix) {
			continue
		}
		opened, err := Open(seed, name, value)
		if err != nil {
			return nil, errors.New(name + ": " + err.Error())
		}
		environment = append(environment, name+"="+opened)
	}
	return environment, nil
}
