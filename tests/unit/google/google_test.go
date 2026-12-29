package google_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nepali-panchanga-be/internal/platform/google"
)

var b64 = base64.RawURLEncoding

func TestVerify(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	certs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kid": "k1", "n": b64.EncodeToString(key.N.Bytes()), "e": b64.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	defer certs.Close()
	v := google.NewVerifier([]string{"our-app"})
	v.CertsURL = certs.URL

	token := func(change func(map[string]any)) string {
		claims := map[string]any{"iss": "https://accounts.google.com", "aud": "our-app", "sub": "1",
			"email": "a@gmail.com", "email_verified": true, "exp": time.Now().Add(time.Hour).Unix()}
		change(claims)
		header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1"})
		payload, _ := json.Marshal(claims)
		body := b64.EncodeToString(header) + "." + b64.EncodeToString(payload)
		digest := sha256.Sum256([]byte(body))
		signature, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		return body + "." + b64.EncodeToString(signature)
	}

	if who, err := v.Verify(context.Background(), token(func(map[string]any) {})); err != nil || who.Email != "a@gmail.com" {
		t.Fatalf("valid token: %+v, %v", who, err)
	}
	for name, change := range map[string]func(map[string]any){
		"other app":      func(c map[string]any) { c["aud"] = "someone-else" },
		"other issuer":   func(c map[string]any) { c["iss"] = "evil" },
		"expired":        func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() },
		"unverified":     func(c map[string]any) { c["email_verified"] = false },
		"missing e-mail": func(c map[string]any) { delete(c, "email") },
	} {
		if _, err := v.Verify(context.Background(), token(change)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	good := token(func(map[string]any) {})
	if _, err := v.Verify(context.Background(), good[:len(good)-4]+"AAAA"); err == nil {
		t.Error("bad signature accepted")
	}
}
