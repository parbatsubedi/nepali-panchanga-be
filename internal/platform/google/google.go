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
	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
}

func NewVerifier(clientIDs []string) *Verifier {
	return &Verifier{ClientIDs: clientIDs, CertsURL: certsURL, Now: time.Now,
		client: http.Client{Timeout: 10 * time.Second}}
}

// Verify checks signature, issuer, audience, expiry and that Google verified the email.
func (v *Verifier) Verify(ctx context.Context, token string) (Identity, error) {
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
	key, err := v.key(ctx, header.Kid)
	if err != nil {
		return Identity{}, err
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature) != nil {
		return Identity{}, ErrToken
	}
	issuer := claims.Iss == "accounts.google.com" || claims.Iss == "https://accounts.google.com"
	if !issuer || !slices.Contains(v.ClientIDs, claims.Aud) || v.Now().Unix() >= claims.Exp ||
		!claims.EmailVerified || claims.Sub == "" || claims.Email == "" {
		return Identity{}, ErrToken
	}
	return Identity{Subject: claims.Sub, Email: claims.Email}, nil
}

func decode(part string, dst any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

// key returns Google's public key, refetching hourly or for an unknown id at most once a minute.
func (v *Verifier) key(ctx context.Context, id string) (*rsa.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	age := v.Now().Sub(v.fetched)
	if k, ok := v.keys[id]; ok && age < time.Hour {
		return k, nil
	}
	if age < time.Minute {
		return nil, ErrToken
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.CertsURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch Google keys: %w", err)
	}
	defer res.Body.Close()
	var set struct{ Keys []struct{ Kid, N, E string } }
	if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&set) != nil {
		return nil, fmt.Errorf("fetch Google keys: %s", res.Status)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		n, errN := base64.RawURLEncoding.DecodeString(k.N)
		e, errE := base64.RawURLEncoding.DecodeString(k.E)
		if errN != nil || errE != nil {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	v.keys, v.fetched = keys, v.Now()
	if k, ok := keys[id]; ok {
		return k, nil
	}
	return nil, ErrToken
}
