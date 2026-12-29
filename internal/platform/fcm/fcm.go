// Package fcm sends notifications through Firebase Cloud Messaging's HTTP v1 API.
package fcm

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// ErrUnregistered means the token is dead and should be forgotten.
var ErrUnregistered = errors.New("fcm: token is no longer registered")

// Message carries no content of a chat: only that something arrived.
type Message struct {
	Token, Title, Body string
	Data               map[string]string
	// DataOnly hands the message to the app instead of showing a notification,
	// so that a closed app can ring. Such a message is stale after Expires.
	DataOnly bool
	Expires  time.Duration
}

type Client struct {
	project, email, tokenURL string
	key                      *rsa.PrivateKey
	http                     *http.Client

	mutex   sync.Mutex
	access  string
	expires time.Time
}

// New reads a Google service account key file.
func New(credentialsFile string) (*Client, error) {
	raw, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("fcm: %w", err)
	}
	var account struct {
		ProjectID   string `json:"project_id"`
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
		TokenURI    string `json:"token_uri"`
	}
	if err := json.Unmarshal(raw, &account); err != nil {
		return nil, errors.New("fcm: the credentials file is not JSON")
	}
	block, _ := pem.Decode([]byte(account.PrivateKey))
	if block == nil || account.ProjectID == "" || account.ClientEmail == "" || account.TokenURI == "" {
		return nil, errors.New("fcm: the credentials file is not a service account key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	key, ok := parsed.(*rsa.PrivateKey)
	if err != nil || !ok {
		return nil, errors.New("fcm: the private key cannot be read")
	}
	return &Client{project: account.ProjectID, email: account.ClientEmail, tokenURL: account.TokenURI, key: key,
		http: &http.Client{Timeout: 10 * time.Second}}, nil
}

// Send delivers one notification.
func (client *Client) Send(ctx context.Context, message Message) error {
	access, err := client.accessToken(ctx)
	if err != nil {
		return err
	}
	android := map[string]any{"priority": "HIGH"}
	if message.Expires > 0 {
		android["ttl"] = fmt.Sprintf("%ds", int(message.Expires.Seconds()))
	}
	content := map[string]any{"token": message.Token, "data": message.Data, "android": android}
	if !message.DataOnly {
		content["notification"] = map[string]string{"title": message.Title, "body": message.Body}
	}
	body, err := json.Marshal(map[string]any{"message": content})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://fcm.googleapis.com/v1/projects/"+url.PathEscape(client.project)+"/messages:send", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+access)
	request.Header.Set("Content-Type", "application/json")
	response, err := client.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
	switch {
	case response.StatusCode == http.StatusOK:
		return nil
	case response.StatusCode == http.StatusNotFound || bytes.Contains(answer, []byte("UNREGISTERED")):
		return ErrUnregistered
	}
	return fmt.Errorf("fcm: send answered %d", response.StatusCode)
}

// accessToken trades a signed claim for a token, and keeps it until it is nearly over.
func (client *Client) accessToken(ctx context.Context) (string, error) {
	client.mutex.Lock()
	defer client.mutex.Unlock()
	now := time.Now()
	if now.Before(client.expires) {
		return client.access, nil
	}
	encode := base64.RawURLEncoding.EncodeToString
	claims, err := json.Marshal(map[string]any{"iss": client.email, "aud": client.tokenURL,
		"scope": "https://www.googleapis.com/auth/firebase.messaging", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()})
	if err != nil {
		return "", err
	}
	unsigned := encode([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + encode(claims)
	digest := sha256.Sum256([]byte(unsigned))
	signature, err := rsa.SignPKCS1v15(rand.Reader, client.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {unsigned + "." + encode(signature)}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := client.http.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	var answer struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<16)).Decode(&answer); err != nil || answer.AccessToken == "" {
		return "", fmt.Errorf("fcm: sign-in answered %d", response.StatusCode)
	}
	client.access, client.expires = answer.AccessToken, now.Add(time.Duration(answer.ExpiresIn)*time.Second-time.Minute)
	return client.access, nil
}
