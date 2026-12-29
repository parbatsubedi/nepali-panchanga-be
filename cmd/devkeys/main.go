// Command devkeys makes the keys and signatures that the account endpoints need,
// for trying the API from Postman with a test account. The apps make their own on
// the device; never use these keys for a real account.
//
//	go run ./cmd/devkeys device <username>
//	go run ./cmd/devkeys login <signing_seed> <device_id> <nonce>
//	go run ./cmd/devkeys approve <identity_seed> <username> <signing_key> <dh_key>
package main

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/mlkem"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/modules/keys"
)

var encode = base64.StdEncoding.EncodeToString

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(arguments []string) error {
	switch {
	case len(arguments) == 2 && arguments[0] == "device":
		return device(arguments[1])
	case len(arguments) == 4 && arguments[0] == "login":
		return login(arguments[1], arguments[2], arguments[3])
	case len(arguments) == 5 && arguments[0] == "approve":
		return approve(arguments[1], arguments[2], arguments[3], arguments[4])
	}
	return errors.New("usage: devkeys device <username> | devkeys login <signing_seed> <device_id> <nonce> | devkeys approve <identity_seed> <username> <signing_key> <dh_key>")
}

// device prints values named like the variables of the Postman collection.
func device(username string) error {
	identityPublic, identityPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	signingPublic, signingPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	dh, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	oneTime, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	kem, err := mlkem.GenerateKey768()
	if err != nil {
		return err
	}
	kemPublic := kem.EncapsulationKey().Bytes()
	signed := func(class, kind string, id int64, public []byte) string {
		return encode(ed25519.Sign(signingPrivate, keys.SignedBytes(class, kind, id, public)))
	}
	record := identity.SignedBytes("device", []byte(username), signingPublic, dh.PublicKey().Bytes())
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(map[string]string{
		"identity_key":       encode(identityPublic),
		"signing_key":        encode(signingPublic),
		"dh_key":             encode(dh.PublicKey().Bytes()),
		"identity_signature": encode(ed25519.Sign(identityPrivate, record)),
		"ec_public_key":      encode(dh.PublicKey().Bytes()),
		"ec_signature":       signed("signed", keys.KindEC, 1, dh.PublicKey().Bytes()),
		"one_time_ec_key":    encode(oneTime.PublicKey().Bytes()),
		"kem_public_key":     encode(kemPublic),
		"kem_signature":      signed("signed", keys.KindKEM, 1, kemPublic),
		"one_time_kem_sig":   signed("one-time", keys.KindKEM, 2, kemPublic),
		// Keep these: one signs later logins, the other approves new devices.
		"identity_seed": encode(identityPrivate.Seed()),
		"signing_seed":  encode(signingPrivate.Seed()),
	})
}

func login(seed, deviceID, nonce string) error {
	private, err := base64.StdEncoding.DecodeString(seed)
	if err != nil || len(private) != ed25519.SeedSize {
		return errors.New("signing_seed is not a base64 Ed25519 seed")
	}
	challenge, err := base64.StdEncoding.DecodeString(nonce)
	if err != nil {
		return errors.New("nonce is not base64")
	}
	message := identity.SignedBytes("login", []byte(deviceID), challenge)
	fmt.Println(encode(ed25519.Sign(ed25519.NewKeyFromSeed(private), message)))
	return nil
}

// approve signs another device's public keys with the account's identity key.
func approve(seed, username, signingKey, dhKey string) error {
	private, err := base64.StdEncoding.DecodeString(seed)
	if err != nil || len(private) != ed25519.SeedSize {
		return errors.New("identity_seed is not a base64 Ed25519 seed")
	}
	signing, errSigning := base64.StdEncoding.DecodeString(signingKey)
	dh, errDH := base64.StdEncoding.DecodeString(dhKey)
	if errSigning != nil || errDH != nil {
		return errors.New("the keys are not base64")
	}
	record := identity.SignedBytes("device", []byte(username), signing, dh)
	fmt.Println(encode(ed25519.Sign(ed25519.NewKeyFromSeed(private), record)))
	return nil
}
