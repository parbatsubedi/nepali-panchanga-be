// Package livekit mints join tokens and controls rooms on a self-hosted LiveKit server.
// Media passes through that server already encrypted by the clients.
package livekit

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// joinTTL only limits when a device may join; a call has no time limit.
const joinTTL = 5 * time.Minute

type Client struct {
	URL    string // public WebSocket URL handed to apps
	APIURL string // HTTP URL the backend calls
	key    string
	secret []byte
	http   http.Client
}

func New(url, apiURL, key, secret string) *Client {
	return &Client{URL: url, APIURL: strings.TrimRight(apiURL, "/"), key: key, secret: []byte(secret),
		http: http.Client{Timeout: 5 * time.Second}}
}

var encoding = base64.RawURLEncoding

func (c *Client) sign(claims map[string]any) (string, error) {
	claims["iss"] = c.key
	claims["nbf"] = time.Now().Add(-10 * time.Second).Unix()
	claims["exp"] = time.Now().Add(joinTTL).Unix()
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	body := encoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + encoding.EncodeToString(payload)
	return body + "." + encoding.EncodeToString(c.mac(body)), nil
}

func (c *Client) mac(body string) []byte {
	m := hmac.New(sha256.New, c.secret)
	m.Write([]byte(body))
	return m.Sum(nil)
}

// JoinToken lets identity join room. Data channels stay off: chat goes through the
// end-to-end encrypted message API only.
func (c *Client) JoinToken(room, identity string, canPublish bool) (string, error) {
	return c.sign(map[string]any{"sub": identity, "video": map[string]any{
		"room": room, "roomJoin": true, "canSubscribe": true, "canPublish": canPublish, "canPublishData": false,
	}})
}

func (c *Client) call(ctx context.Context, method string, grant map[string]any, request map[string]any) error {
	token, err := c.sign(map[string]any{"video": grant})
	if err != nil {
		return err
	}
	body, err := json.Marshal(request)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.APIURL+"/twirp/livekit.RoomService/"+method, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("livekit %s: %w", method, err)
	}
	defer res.Body.Close()
	// 404 means the room or participant is already gone.
	if res.StatusCode >= 300 && res.StatusCode != http.StatusNotFound {
		return fmt.Errorf("livekit %s: %s", method, res.Status)
	}
	return nil
}

// CreateRoom is safe to repeat.
func (c *Client) CreateRoom(ctx context.Context, room string) error {
	return c.call(ctx, "CreateRoom", map[string]any{"roomCreate": true},
		map[string]any{"name": room, "empty_timeout": 300})
}

func (c *Client) DeleteRoom(ctx context.Context, room string) error {
	return c.call(ctx, "DeleteRoom", map[string]any{"roomCreate": true}, map[string]any{"room": room})
}

func (c *Client) RemoveParticipant(ctx context.Context, room, identity string) error {
	return c.call(ctx, "RemoveParticipant", map[string]any{"roomAdmin": true, "room": room},
		map[string]any{"room": room, "identity": identity})
}

var ErrWebhook = errors.New("invalid webhook")

type Event struct {
	Event string `json:"event"`
	Room  struct {
		Name string `json:"name"`
	} `json:"room"`
	Participant struct {
		Identity string `json:"identity"`
	} `json:"participant"`
}

// Webhook verifies the token LiveKit signs over the body hash, then decodes the event.
func (c *Client) Webhook(authorization string, body []byte) (Event, error) {
	var event Event
	parts := strings.Split(strings.TrimPrefix(authorization, "Bearer "), ".")
	if len(parts) != 3 {
		return event, ErrWebhook
	}
	signature, err := encoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, c.mac(parts[0]+"."+parts[1])) {
		return event, ErrWebhook
	}
	var claims struct {
		Iss, Sha256 string
		Exp         int64
	}
	raw, err := encoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(raw, &claims) != nil {
		return event, ErrWebhook
	}
	digest := sha256.Sum256(body)
	if claims.Iss != c.key || time.Now().Unix() >= claims.Exp ||
		claims.Sha256 != base64.StdEncoding.EncodeToString(digest[:]) || json.Unmarshal(body, &event) != nil {
		return event, ErrWebhook
	}
	return event, nil
}
