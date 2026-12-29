// Package google verifies the ID token an app receives from Google Sign-In.
package google

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

const certsURL = "https://www.googleapis.com/oauth2/v3/certs"

var ErrToken = errors.New("invalid Google token")

// Identity is what a verified token proves.
type Identity struct {
	Subject, Email string
}

type Verifier struct {
	// ClientIDs are the OAuth client ids of our own apps; others are refused.
	ClientIDs []string
	CertsURL  string
	Now       func() time.Time

	client  http.Client
	mutex   sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
}

func NewVerifier(clientIDs []string) *Verifier {
	return &Verifier{ClientIDs: clientIDs, CertsURL: certsURL, Now: time.Now,
		client: http.Client{Timeout: 10 * time.Second}}
}

// Verify checks signature, issuer, audience, expiry and that Google verified the email.
func (verifier *Verifier) Verify(ctx context.Context, token string) (Identity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Identity{}, ErrToken
	}
	var header struct{ Alg, Kid string }
	var claims struct {
		Iss, Aud, Sub, Email string
		Exp                  int64
		EmailVerified        bool `json:"email_verified"`
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || decode(parts[0], &header) != nil || decode(parts[1], &claims) != nil || header.Alg != "RS256" {
		return Identity{}, ErrToken
	}
	key, err := verifier.key(ctx, header.Kid)
	if err != nil {
		return Identity{}, err
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature) != nil {
		return Identity{}, ErrToken
	}
	issuer := claims.Iss == "accounts.google.com" || claims.Iss == "https://accounts.google.com"
	if !issuer || !slices.Contains(verifier.ClientIDs, claims.Aud) || verifier.Now().Unix() >= claims.Exp ||
		!claims.EmailVerified || claims.Sub == "" || claims.Email == "" {
		return Identity{}, ErrToken
	}
	return Identity{Subject: claims.Sub, Email: claims.Email}, nil
}

func decode(part string, destination any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, destination)
}

// key returns Google's public key, refetching hourly or for an unknown id at most once a minute.
func (verifier *Verifier) key(ctx context.Context, id string) (*rsa.PublicKey, error) {
	verifier.mutex.Lock()
	defer verifier.mutex.Unlock()
	age := verifier.Now().Sub(verifier.fetched)
	if publicKey, ok := verifier.keys[id]; ok && age < time.Hour {
		return publicKey, nil
	}
	if age < time.Minute {
		return nil, ErrToken
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, verifier.CertsURL, nil)
	if err != nil {
		return nil, err
	}
	response, err := verifier.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch Google keys: %w", err)
	}
	defer response.Body.Close()
	var keySet struct{ Keys []struct{ Kid, N, E string } }
	if response.StatusCode != http.StatusOK || json.NewDecoder(response.Body).Decode(&keySet) != nil {
		return nil, fmt.Errorf("fetch Google keys: %s", response.Status)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, jsonKey := range keySet.Keys {
		modulus, errN := base64.RawURLEncoding.DecodeString(jsonKey.N)
		exponent, errE := base64.RawURLEncoding.DecodeString(jsonKey.E)
		if errN != nil || errE != nil {
			continue
		}
		keys[jsonKey.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(new(big.Int).SetBytes(exponent).Int64())}
	}
	verifier.keys, verifier.fetched = keys, verifier.Now()
	if publicKey, ok := keys[id]; ok {
		return publicKey, nil
	}
	return nil, ErrToken
}
