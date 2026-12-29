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
	apiKey string
	secret []byte
	http   http.Client
}

func New(url, apiURL, key, secret string) *Client {
	return &Client{URL: url, APIURL: strings.TrimRight(apiURL, "/"), apiKey: key, secret: []byte(secret),
		http: http.Client{Timeout: 5 * time.Second}}
}

var encoding = base64.RawURLEncoding

func (client *Client) sign(claims map[string]any) (string, error) {
	claims["iss"] = client.apiKey
	claims["nbf"] = time.Now().Add(-10 * time.Second).Unix()
	claims["exp"] = time.Now().Add(joinTTL).Unix()
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	body := encoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + encoding.EncodeToString(payload)
	return body + "." + encoding.EncodeToString(client.mac(body)), nil
}

func (client *Client) mac(body string) []byte {
	hasher := hmac.New(sha256.New, client.secret)
	hasher.Write([]byte(body))
	return hasher.Sum(nil)
}

// JoinToken lets identity join room. Data channels stay off: chat goes through the
// end-to-end encrypted message API only.
func (client *Client) JoinToken(room, identity string, canPublish bool) (string, error) {
	return client.sign(map[string]any{"sub": identity, "video": map[string]any{
		"room": room, "roomJoin": true, "canSubscribe": true, "canPublish": canPublish, "canPublishData": false,
	}})
}

// call runs one RoomService method, decoding the answer into result unless it is nil.
func (client *Client) call(ctx context.Context, method string, grant, payload map[string]any, result any) error {
	token, err := client.sign(map[string]any{"video": grant})
	if err != nil {
		return err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		client.APIURL+"/twirp/livekit.RoomService/"+method, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response, err := client.http.Do(request)
	if err != nil {
		return fmt.Errorf("livekit %s: %w", method, err)
	}
	defer response.Body.Close()
	// 404 means the room or participant is already gone.
	if response.StatusCode >= 300 && response.StatusCode != http.StatusNotFound {
		return fmt.Errorf("livekit %s: %s", method, response.Status)
	}
	if result == nil || response.StatusCode == http.StatusNotFound {
		return nil
	}
	return json.NewDecoder(response.Body).Decode(result)
}

// CreateRoom is safe to repeat.
func (client *Client) CreateRoom(ctx context.Context, room string) error {
	return client.call(ctx, "CreateRoom", map[string]any{"roomCreate": true},
		map[string]any{"name": room, "empty_timeout": 300}, nil)
}

func (client *Client) DeleteRoom(ctx context.Context, room string) error {
	return client.call(ctx, "DeleteRoom", map[string]any{"roomCreate": true}, map[string]any{"room": room}, nil)
}

func (client *Client) RemoveParticipant(ctx context.Context, room, identity string) error {
	return client.call(ctx, "RemoveParticipant", map[string]any{"roomAdmin": true, "room": room},
		map[string]any{"room": room, "identity": identity}, nil)
}

// Participants lists who is connected to a room; a room that is gone has no one.
func (client *Client) Participants(ctx context.Context, room string) ([]string, error) {
	var answer struct {
		Participants []struct {
			Identity string `json:"identity"`
		} `json:"participants"`
	}
	err := client.call(ctx, "ListParticipants", map[string]any{"roomAdmin": true, "room": room},
		map[string]any{"room": room}, &answer)
	identities := make([]string, 0, len(answer.Participants))
	for _, participant := range answer.Participants {
		identities = append(identities, participant.Identity)
	}
	return identities, err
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
func (client *Client) Webhook(authorization string, body []byte) (Event, error) {
	var event Event
	parts := strings.Split(strings.TrimPrefix(authorization, "Bearer "), ".")
	if len(parts) != 3 {
		return event, ErrWebhook
	}
	signature, err := encoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, client.mac(parts[0]+"."+parts[1])) {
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
	if claims.Iss != client.apiKey || time.Now().Unix() >= claims.Exp ||
		claims.Sha256 != base64.StdEncoding.EncodeToString(digest[:]) || json.Unmarshal(body, &event) != nil {
		return event, ErrWebhook
	}
	return event, nil
}
