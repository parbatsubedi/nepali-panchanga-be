package calling_test

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/mlkem"
	"crypto/rand"
	"crypto/sha3"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"nepali-panchanga-be/internal/calling"
	"nepali-panchanga-be/internal/modules/call/httpapi"
	chatapi "nepali-panchanga-be/internal/modules/chat/httpapi"
	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/modules/keys"
	keysapi "nepali-panchanga-be/internal/modules/keys/httpapi"
	pujaapi "nepali-panchanga-be/internal/modules/puja/httpapi"
	"nepali-panchanga-be/internal/platform/config"
	"nepali-panchanga-be/internal/platform/database"
	"nepali-panchanga-be/internal/platform/google"
	"nepali-panchanga-be/internal/platform/server"
	"nepali-panchanga-be/migrations"
)

// outbox captures the codes instead of sending them.
type outbox struct {
	mu   sync.Mutex
	last map[string]string
}

var sixDigits = regexp.MustCompile(`[0-9]{6}`)

func (o *outbox) put(to, body string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.last[to] = sixDigits.FindString(body)
}
func (o *outbox) Email(_ context.Context, to, _, body string) error { o.put(to, body); return nil }
func (o *outbox) SMS(_ context.Context, to, body string) error      { o.put(to, body); return nil }

type fakeGoogle map[string]google.Identity

func (f fakeGoogle) Verify(_ context.Context, token string) (google.Identity, error) {
	if who, ok := f[token]; ok {
		return who, nil
	}
	return google.Identity{}, google.ErrToken
}

type world struct {
	t      *testing.T
	db     *gorm.DB
	app    *calling.App
	url    string
	mail   *outbox
	google fakeGoogle

	mu      sync.Mutex
	removed []string // identities the fake LiveKit was told to remove
}

// newWorld needs a PostgreSQL that it may wipe.
func newWorld(t *testing.T) *world {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL (make test-db)")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("DROP SCHEMA public CASCADE").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE SCHEMA public").Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, db, migrations.Files); err != nil {
		t.Fatal(err)
	}
	// A second run must change nothing.
	if err := database.Migrate(ctx, db, migrations.Files); err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, db: db, mail: &outbox{last: map[string]string{}}, google: fakeGoogle{}}
	media := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/RemoveParticipant") {
			var req struct{ Identity string }
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.mu.Lock()
			w.removed = append(w.removed, req.Identity)
			w.mu.Unlock()
		}
		_, _ = rw.Write([]byte("{}"))
	}))
	t.Cleanup(media.Close)

	gin.SetMode(gin.ReleaseMode)
	w.app = calling.New(db, config.Config{Environment: "development", LiveKitURL: "ws://media", LiveKitAPIURL: media.URL,
		LiveKitKey: "key", LiveKitSecret: "0123456789012345678901234567890123"})
	w.app.Accounts.Send, w.app.Accounts.Google = w.mail, w.google
	a := w.app
	api := httptest.NewServer(server.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)),
		identityapi.New(a.Accounts), keysapi.New(a.Keys, a.Accounts, a.Hub), chatapi.New(a.Chat, a.Accounts),
		pujaapi.New(a.Pujas, a.Accounts), httpapi.New(a.Calls, a.Accounts), a.Hub))
	t.Cleanup(api.Close)
	t.Cleanup(a.Hub.Close)
	w.url = api.URL + "/api"
	return w
}

// do sends a request and expects the status; dst receives the data field.
func (w *world) do(token, method, path string, body any, status int, dst any) string {
	w.t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, w.url+path, bytes.NewReader(raw))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.t.Fatal(err)
	}
	defer res.Body.Close()
	var envelope struct {
		Data  json.RawMessage
		Error struct{ Code string }
	}
	text, _ := io.ReadAll(res.Body)
	_ = json.Unmarshal(text, &envelope)
	if res.StatusCode != status {
		w.t.Fatalf("%s %s = %d %s, want %d", method, path, res.StatusCode, text, status)
	}
	if dst != nil {
		if err := json.Unmarshal(envelope.Data, dst); err != nil {
			w.t.Fatal(err)
		}
	}
	return envelope.Error.Code
}

// client is what the mobile app would hold: the private keys.
type client struct {
	username string
	identity ed25519.PrivateKey
	signing  ed25519.PrivateKey
	dh       *ecdh.PrivateKey
	kem      *mlkem.DecapsulationKey768
	signedEC *ecdh.PrivateKey

	token, userID, deviceID string
}

func x25519() *ecdh.PrivateKey {
	k, _ := ecdh.X25519().GenerateKey(rand.Reader)
	return k
}

func newClient(username string) *client {
	c := &client{username: username, dh: x25519(), signedEC: x25519()}
	_, c.identity, _ = ed25519.GenerateKey(rand.Reader)
	_, c.signing, _ = ed25519.GenerateKey(rand.Reader)
	c.kem, _ = mlkem.GenerateKey768()
	return c
}

func public(k ed25519.PrivateKey) []byte { return k.Public().(ed25519.PublicKey) }

func (c *client) record() identity.NewDevice {
	d := identity.NewDevice{Name: "phone", SigningKey: public(c.signing), DHKey: c.dh.PublicKey().Bytes()}
	d.IdentitySignature = ed25519.Sign(c.identity, identity.SignedBytes("device", []byte(c.username), d.SigningKey, d.DHKey))
	return d
}

func (w *world) signedIn(c *client, r identity.Result) *client {
	c.token, c.userID, c.deviceID = r.Token, r.User.ID, r.Device.ID
	return c
}

// register signs a user up by mobile number and uploads prekeys.
func (w *world) register(username, phone string) *client {
	w.t.Helper()
	c := newClient(username)
	email := username + "@yopmail.com"
	var started struct {
		ID string `json:"registration_id"`
	}
	w.do("", "POST", "/auth/phone/start", gin.H{"phone": phone, "email": email}, 200, &started)
	var result identity.Result
	w.do("", "POST", "/auth/phone/register", identity.PhoneRegistration{
		RegistrationID: started.ID, PhoneCode: w.mail.last[phone], EmailCode: w.mail.last[email],
		Username: username, Password: "correct horse battery", IdentityKey: public(c.identity), Device: c.record(),
	}, 200, &result)
	w.signedIn(c, result)
	w.upload(c, 1, 3)
	return c
}

func (c *client) prekey(class, kind string, id int64, key []byte) keys.Prekey {
	return keys.Prekey{KeyID: id, PublicKey: key, Signature: ed25519.Sign(c.signing, keys.SignedBytes(class, kind, id, key))}
}

func (w *world) upload(c *client, from, count int64) {
	w.t.Helper()
	signedEC := c.prekey("signed", keys.KindEC, 1, c.signedEC.PublicKey().Bytes())
	lastResort := c.prekey("signed", keys.KindKEM, 1, c.kem.EncapsulationKey().Bytes())
	u := keys.Upload{SignedEC: &signedEC, LastResortKEM: &lastResort}
	for id := from; id < from+count; id++ {
		one, _ := mlkem.GenerateKey768()
		u.OneTimeKEM = append(u.OneTimeKEM, c.prekey("one-time", keys.KindKEM, id, one.EncapsulationKey().Bytes()))
		u.OneTimeEC = append(u.OneTimeEC, keys.Prekey{KeyID: id, PublicKey: x25519().PublicKey().Bytes()})
	}
	w.do(c.token, "PUT", "/keys", u, 200, nil)
}

// seal and open stand in for the app: the key mixes X25519 with ML-KEM-768, so
// breaking it takes breaking both.
func aead(classical, postQuantum []byte) cipher.AEAD {
	key := sha3.Sum256(append(append([]byte("test-pqxdh"), classical...), postQuantum...))
	block, _ := aes.NewCipher(key[:])
	g, _ := cipher.NewGCMWithRandomNonce(block)
	return g
}

type wire struct{ Ephemeral, KEM, Sealed []byte }

// seal encrypts to the recipient's signed EC key and last-resort KEM key, whose
// private halves the test keeps.
func seal(t *testing.T, b keys.Bundle, lastResort []byte, text string) []byte {
	kemKey, err := mlkem.NewEncapsulationKey768(lastResort)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := ecdh.X25519().NewPublicKey(b.SignedEC.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	ephemeral := x25519()
	classical, _ := ephemeral.ECDH(peer)
	shared, capsule := kemKey.Encapsulate()
	out, _ := json.Marshal(wire{ephemeral.PublicKey().Bytes(), capsule, aead(classical, shared).Seal(nil, nil, []byte(text), nil)})
	return out
}

func (c *client) open(data []byte) (string, error) {
	var m wire
	if err := json.Unmarshal(data, &m); err != nil {
		return "", err
	}
	peer, err := ecdh.X25519().NewPublicKey(m.Ephemeral)
	if err != nil {
		return "", err
	}
	classical, err := c.signedEC.ECDH(peer)
	if err != nil {
		return "", err
	}
	shared, err := c.kem.Decapsulate(m.KEM)
	if err != nil {
		return "", err
	}
	plain, err := aead(classical, shared).Open(nil, nil, m.Sealed, nil)
	return string(plain), err
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
