package livekit_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"nepali-panchanga-be/internal/platform/livekit"
)

var urlEncoding = base64.RawURLEncoding

const secret = "0123456789012345678901234567890123"

func TestJoinToken(t *testing.T) {
	token, err := livekit.New("ws://x", "http://x", "key", secret).JoinToken("room", "device", false)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := urlEncoding.DecodeString(strings.Split(token, ".")[1])
	var claims struct {
		Sub   string
		Video map[string]any
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatal(err)
	}
	// canPublish must be written out: LiveKit allows publishing when it is absent.
	if claims.Sub != "device" || claims.Video["canPublish"] != false || claims.Video["canPublishData"] != false {
		t.Fatalf("claims: %s", payload)
	}
}

func TestWebhook(t *testing.T) {
	body := []byte(`{"event":"participant_joined","room":{"name":"r"},"participant":{"identity":"d"}}`)
	digest := sha256.Sum256(body)
	payload, _ := json.Marshal(map[string]any{"iss": "key", "exp": time.Now().Add(time.Minute).Unix(),
		"sha256": base64.StdEncoding.EncodeToString(digest[:])})
	signed := urlEncoding.EncodeToString([]byte(`{"alg":"HS256"}`)) + "." + urlEncoding.EncodeToString(payload)
	hasher := hmac.New(sha256.New, []byte(secret))
	hasher.Write([]byte(signed))
	token := signed + "." + urlEncoding.EncodeToString(hasher.Sum(nil))

	client := livekit.New("ws://x", "http://x", "key", secret)
	if event, err := client.Webhook(token, body); err != nil || event.Participant.Identity != "d" {
		t.Fatalf("valid webhook: %+v, %v", event, err)
	}
	if _, err := client.Webhook(token, append(body, ' ')); err == nil {
		t.Fatal("changed body accepted")
	}
	if _, err := livekit.New("ws://x", "http://x", "key", secret+"x").Webhook(token, body); err == nil {
		t.Fatal("wrong secret accepted")
	}
}
