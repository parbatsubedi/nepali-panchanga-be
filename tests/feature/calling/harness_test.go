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
	"encoding/json"
	"io"
	"log/slog"
	pushapi "nepali-panchanga-be/internal/modules/push/httpapi"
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
	contactsapi "nepali-panchanga-be/internal/modules/contacts/httpapi"
	groupapi "nepali-panchanga-be/internal/modules/group/httpapi"
	"nepali-panchanga-be/internal/modules/identity"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	"nepali-panchanga-be/internal/modules/keys"
	keysapi "nepali-panchanga-be/internal/modules/keys/httpapi"
	pujaapi "nepali-panchanga-be/internal/modules/puja/httpapi"
	"nepali-panchanga-be/internal/platform/config"
	"nepali-panchanga-be/internal/platform/database"
	"nepali-panchanga-be/internal/platform/google"
	"nepali-panchanga-be/internal/platform/notify"
	"nepali-panchanga-be/internal/platform/server"
	"nepali-panchanga-be/migrations"
)

// outbox captures the codes instead of sending them.
type outbox struct {
	mutex sync.Mutex
	last  map[string]string
	// usernames told to new accounts, by address; they are sent in the background.
	welcomed map[string]string
}

var sixDigits = regexp.MustCompile(`[0-9]{6}`)

func (box *outbox) put(to, body string) {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	box.last[to] = sixDigits.FindString(body)
}
func (box *outbox) Email(_ context.Context, to string, message notify.Message) error {
	if message.Subject == "Registration successful" {
		box.mutex.Lock()
		defer box.mutex.Unlock()
		box.welcomed[to] = message.Text
		return nil
	}
	box.put(to, message.Text)
	return nil
}
func (box *outbox) SMS(_ context.Context, to, body string) error { box.put(to, body); return nil }

type fakeGoogle map[string]google.Identity

func (verifier fakeGoogle) Verify(_ context.Context, token string) (google.Identity, error) {
	if googleAccount, ok := verifier[token]; ok {
		return googleAccount, nil
	}
	return google.Identity{}, google.ErrToken
}

type world struct {
	t           *testing.T
	database    *gorm.DB
	application *calling.App
	baseURL     string
	mail        *outbox
	google      fakeGoogle

	mutex   sync.Mutex
	removed []string // identities the fake LiveKit was told to remove
	present []string // identities the fake LiveKit says are connected
}

// newWorld needs a PostgreSQL that it may wipe.
func newWorld(t *testing.T) *world {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL (make test-db)")
	}
	ctx := context.Background()
	connection, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := connection.Exec("DROP SCHEMA public CASCADE").Error; err != nil {
		t.Fatal(err)
	}
	if err := connection.Exec("CREATE SCHEMA public").Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, connection, migrations.Files); err != nil {
		t.Fatal(err)
	}
	// A second run must change nothing.
	if err := database.Migrate(ctx, connection, migrations.Files); err != nil {
		t.Fatal(err)
	}
	testWorld := &world{t: t, database: connection, mail: &outbox{last: map[string]string{}, welcomed: map[string]string{}}, google: fakeGoogle{}}
	media := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/RemoveParticipant") {
			var removal struct{ Identity string }
			_ = json.NewDecoder(request.Body).Decode(&removal)
			testWorld.mutex.Lock()
			testWorld.removed = append(testWorld.removed, removal.Identity)
			testWorld.mutex.Unlock()
		}
		if strings.HasSuffix(request.URL.Path, "/ListParticipants") {
			testWorld.mutex.Lock()
			defer testWorld.mutex.Unlock()
			participants := []map[string]string{}
			for _, identity := range testWorld.present {
				participants = append(participants, map[string]string{"identity": identity})
			}
			_ = json.NewEncoder(writer).Encode(map[string]any{"participants": participants})
			return
		}
		_, _ = writer.Write([]byte("{}"))
	}))
	t.Cleanup(media.Close)

	gin.SetMode(gin.ReleaseMode)
	testWorld.application = calling.New(connection, config.Config{Environment: "development", LiveKitURL: "ws://media", LiveKitAPIURL: media.URL,
		LiveKitKey: "key", LiveKitSecret: "0123456789012345678901234567890123"})
	testWorld.application.Accounts.Send, testWorld.application.Accounts.Google = testWorld.mail, testWorld.google
	application := testWorld.application
	apiServer := httptest.NewServer(server.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)),
		identityapi.New(application.Accounts), keysapi.New(application.Keys, application.Accounts, application.Hub), chatapi.New(application.Chat, application.Accounts), contactsapi.New(application.Contacts, application.Accounts), groupapi.New(application.Groups, application.Accounts),
		pujaapi.New(application.Pujas, application.Accounts), pushapi.New(application.Push, application.Accounts), httpapi.New(application.Calls, application.Accounts), application.Hub))
	t.Cleanup(apiServer.Close)
	t.Cleanup(application.Hub.Close)
	testWorld.baseURL = apiServer.URL + "/api"
	return testWorld
}

// connected sets who the fake LiveKit reports as being in the room.
func (testWorld *world) connected(users ...*client) {
	testWorld.mutex.Lock()
	defer testWorld.mutex.Unlock()
	testWorld.present = nil
	for _, user := range users {
		testWorld.present = append(testWorld.present, user.deviceID)
	}
}

// do sends a request and expects the status; dst receives the data field.
func (testWorld *world) do(token, method, path string, body any, status int, destination any) string {
	testWorld.t.Helper()
	raw, _ := json.Marshal(body)
	request, _ := http.NewRequest(method, testWorld.baseURL+path, bytes.NewReader(raw))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		testWorld.t.Fatal(err)
	}
	defer response.Body.Close()
	var envelope struct {
		Data  json.RawMessage
		Error struct{ Code string }
	}
	text, _ := io.ReadAll(response.Body)
	_ = json.Unmarshal(text, &envelope)
	if response.StatusCode != status {
		testWorld.t.Fatalf("%s %s = %d %s, want %d", method, path, response.StatusCode, text, status)
	}
	if destination != nil {
		if err := json.Unmarshal(envelope.Data, destination); err != nil {
			testWorld.t.Fatal(err)
		}
	}
	return envelope.Error.Code
}

// client is what the mobile app would hold: the private keys.
type client struct {
	username string
	identity ed25519.PrivateKey
	signing  ed25519.PrivateKey
	dhKey    *ecdh.PrivateKey
	kemKey   *mlkem.DecapsulationKey768
	signedEC *ecdh.PrivateKey

	token, userID, deviceID string
}

func x25519() *ecdh.PrivateKey {
	privateKey, _ := ecdh.X25519().GenerateKey(rand.Reader)
	return privateKey
}

func newClient(username string) *client {
	appUser := &client{username: username, dhKey: x25519(), signedEC: x25519()}
	_, appUser.identity, _ = ed25519.GenerateKey(rand.Reader)
	_, appUser.signing, _ = ed25519.GenerateKey(rand.Reader)
	appUser.kemKey, _ = mlkem.GenerateKey768()
	return appUser
}

func public(privateKey ed25519.PrivateKey) []byte { return privateKey.Public().(ed25519.PublicKey) }

func (appUser *client) record() identity.NewDevice {
	newDevice := identity.NewDevice{Name: "phone", SigningKey: public(appUser.signing), DHKey: appUser.dhKey.PublicKey().Bytes()}
	newDevice.IdentitySignature = ed25519.Sign(appUser.identity, identity.SignedBytes("device", []byte(appUser.username), newDevice.SigningKey, newDevice.DHKey))
	return newDevice
}

func (testWorld *world) signedIn(appUser *client, result identity.Result) *client {
	appUser.token, appUser.userID, appUser.deviceID = result.Token, result.User.ID, result.Device.ID
	return appUser
}

// register signs a user up by mobile number and uploads prekeys.
func (testWorld *world) register(username, phone string) *client {
	testWorld.t.Helper()
	appUser := newClient(username)
	email := username + "@yopmail.com"
	var started struct {
		ID string `json:"registration_id"`
	}
	testWorld.do("", "POST", "/auth/email/start", gin.H{"phone": phone, "email": email}, 200, &started)
	var result identity.Result
	testWorld.do("", "POST", "/auth/email/register", identity.EmailRegistration{
		RegistrationID: started.ID, EmailCode: testWorld.mail.last[email],
		Name: identity.Name{FirstName: username, LastName: "Sharma"}, Username: username, Password: "correct horse battery", IdentityKey: public(appUser.identity), Device: appUser.record(),
	}, 200, &result)
	if result.Token != "" {
		testWorld.t.Fatal("registering must not sign in")
	}
	// Then they sign in, proving they hold the new device's key.
	var challenge struct {
		Nonce []byte `json:"nonce"`
	}
	testWorld.do("", "POST", "/auth/challenge", gin.H{"device_id": result.Device.ID}, 200, &challenge)
	testWorld.do("", "POST", "/auth/login", gin.H{"identifier": username, "password": "correct horse battery", "device_id": result.Device.ID,
		"signature": ed25519.Sign(appUser.signing, identity.SignedBytes("login", []byte(result.Device.ID), challenge.Nonce))}, 200, &result)
	testWorld.signedIn(appUser, result)
	testWorld.upload(appUser, 1, 3)
	return appUser
}

func (appUser *client) prekey(class, kind string, id int64, key []byte) keys.Prekey {
	return keys.Prekey{KeyID: id, PublicKey: key, Signature: ed25519.Sign(appUser.signing, keys.SignedBytes(class, kind, id, key))}
}

func (testWorld *world) upload(appUser *client, from, count int64) {
	testWorld.t.Helper()
	signedEC := appUser.prekey("signed", keys.KindEC, 1, appUser.signedEC.PublicKey().Bytes())
	lastResort := appUser.prekey("signed", keys.KindKEM, 1, appUser.kemKey.EncapsulationKey().Bytes())
	upload := keys.Upload{SignedEC: &signedEC, LastResortKEM: &lastResort}
	for id := from; id < from+count; id++ {
		oneTimeKey, _ := mlkem.GenerateKey768()
		upload.OneTimeKEM = append(upload.OneTimeKEM, appUser.prekey("one-time", keys.KindKEM, id, oneTimeKey.EncapsulationKey().Bytes()))
		upload.OneTimeEC = append(upload.OneTimeEC, keys.Prekey{KeyID: id, PublicKey: x25519().PublicKey().Bytes()})
	}
	testWorld.do(appUser.token, "PUT", "/keys", upload, 200, nil)
}

// seal and open stand in for the app: the key mixes X25519 with ML-KEM-768, so
// breaking it takes breaking both.
func aead(classical, postQuantum []byte) cipher.AEAD {
	key := sha3.Sum256(append(append([]byte("test-pqxdh"), classical...), postQuantum...))
	block, _ := aes.NewCipher(key[:])
	gcm, _ := cipher.NewGCMWithRandomNonce(block)
	return gcm
}

type wire struct{ Ephemeral, KEM, Sealed []byte }

// seal encrypts to the recipient's signed EC key and last-resort KEM key, whose
// private halves the test keeps.
func seal(t *testing.T, bundle keys.Bundle, lastResort []byte, text string) []byte {
	kemKey, err := mlkem.NewEncapsulationKey768(lastResort)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := ecdh.X25519().NewPublicKey(bundle.SignedEC.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	ephemeral := x25519()
	classical, _ := ephemeral.ECDH(peer)
	shared, capsule := kemKey.Encapsulate()
	encoded, _ := json.Marshal(wire{ephemeral.PublicKey().Bytes(), capsule, aead(classical, shared).Seal(nil, nil, []byte(text), nil)})
	return encoded
}

func (appUser *client) open(data []byte) (string, error) {
	var sealedMessage wire
	if err := json.Unmarshal(data, &sealedMessage); err != nil {
		return "", err
	}
	peer, err := ecdh.X25519().NewPublicKey(sealedMessage.Ephemeral)
	if err != nil {
		return "", err
	}
	classical, err := appUser.signedEC.ECDH(peer)
	if err != nil {
		return "", err
	}
	shared, err := appUser.kemKey.Decapsulate(sealedMessage.KEM)
	if err != nil {
		return "", err
	}
	plain, err := aead(classical, shared).Open(nil, nil, sealedMessage.Sealed, nil)
	return string(plain), err
}
