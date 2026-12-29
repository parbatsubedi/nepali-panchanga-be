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

var urlEncoding = base64.RawURLEncoding

func TestVerify(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	certs := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(writer).Encode(map[string]any{"keys": []map[string]string{{
			"kid": "k1", "n": urlEncoding.EncodeToString(key.N.Bytes()), "e": urlEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	defer certs.Close()
	verifier := google.NewVerifier([]string{"our-app"})
	verifier.CertsURL = certs.URL

	token := func(change func(map[string]any)) string {
		claims := map[string]any{"iss": "https://accounts.google.com", "aud": "our-app", "sub": "1",
			"email": "a@gmail.com", "email_verified": true, "exp": time.Now().Add(time.Hour).Unix()}
		change(claims)
		header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1"})
		payload, _ := json.Marshal(claims)
		body := urlEncoding.EncodeToString(header) + "." + urlEncoding.EncodeToString(payload)
		digest := sha256.Sum256([]byte(body))
		signature, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		return body + "." + urlEncoding.EncodeToString(signature)
	}

	if googleAccount, err := verifier.Verify(context.Background(), token(func(map[string]any) {})); err != nil || googleAccount.Email != "a@gmail.com" {
		t.Fatalf("valid token: %+v, %v", googleAccount, err)
	}
	for name, change := range map[string]func(map[string]any){
		"other app":      func(claims map[string]any) { claims["aud"] = "someone-else" },
		"other issuer":   func(claims map[string]any) { claims["iss"] = "evil" },
		"expired":        func(claims map[string]any) { claims["exp"] = time.Now().Add(-time.Minute).Unix() },
		"unverified":     func(claims map[string]any) { claims["email_verified"] = false },
		"missing e-mail": func(claims map[string]any) { delete(claims, "email") },
	} {
		if _, err := verifier.Verify(context.Background(), token(change)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	good := token(func(map[string]any) {})
	if _, err := verifier.Verify(context.Background(), good[:len(good)-4]+"AAAA"); err == nil {
		t.Error("bad signature accepted")
	}
}
