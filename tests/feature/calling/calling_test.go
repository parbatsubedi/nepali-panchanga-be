package calling_test

import (
	"context"
	"crypto/ed25519"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/call"
	"nepali-panchanga-be/internal/modules/chat"
	"nepali-panchanga-be/internal/modules/identity"
	"nepali-panchanga-be/internal/modules/keys"
	"nepali-panchanga-be/internal/modules/puja"
	"nepali-panchanga-be/internal/platform/google"
	"nepali-panchanga-be/internal/platform/mailcheck"
)

func TestAccounts(t *testing.T) {
	testWorld := newWorld(t)
	testWorld.register("ram", "+9779800000001")

	// Wrong codes, then the right ones refused after five tries.
	appUser := newClient("hari")
	var started struct {
		ID string `json:"registration_id"`
	}
	testWorld.do("", "POST", "/auth/email/start", gin.H{"phone": "+9779800000002", "email": "hari@yopmail.com"}, 200, &started)
	registration := identity.EmailRegistration{RegistrationID: started.ID, EmailCode: "x",
		Name: identity.Name{FirstName: "Hari", LastName: "Thapa"}, Username: "hari", Password: "correct horse battery", IdentityKey: public(appUser.identity), Device: appUser.record()}
	for range 5 {
		testWorld.do("", "POST", "/auth/email/register", registration, 400, nil)
	}
	registration.EmailCode = testWorld.mail.last["hari@yopmail.com"]
	testWorld.do("", "POST", "/auth/email/verify", gin.H{"registration_id": started.ID, "email_code": registration.EmailCode}, 400, nil)
	testWorld.do("", "POST", "/auth/email/register", registration, 400, nil)

	// Production refuses temporary addresses.
	testWorld.application.Accounts.Mail = mailcheck.New(true)
	if code := testWorld.do("", "POST", "/auth/email/start", gin.H{"phone": "+9779800000003", "email": "x@yopmail.com"}, 400, nil); code != "EMAIL_REJECTED" {
		t.Fatal(code)
	}
	testWorld.google["disposable"] = google.Identity{Subject: "9", Email: "x@mailinator.com"}
	tempUser := newClient("temp")
	body := identity.GoogleRegistration{IDToken: "disposable", Name: identity.Name{FirstName: "T", LastName: "M"}, Username: "temp", IdentityKey: public(tempUser.identity), Device: tempUser.record()}
	testWorld.do("", "POST", "/auth/google/register", body, 400, nil)
	testWorld.application.Accounts.Mail = mailcheck.New(false)

	// Google sign-up, and no sign-up with a bad token.
	testWorld.google["good"] = google.Identity{Subject: "1", Email: "sita@gmail.com"}
	sita := newClient("sita")
	body = identity.GoogleRegistration{IDToken: "forged", Name: identity.Name{FirstName: "Sita", LastName: "Rai"}, Username: "sita", IdentityKey: public(sita.identity), Device: sita.record()}
	testWorld.do("", "POST", "/auth/google/register", body, 401, nil)
	body.IDToken = "good"
	var result identity.Result
	testWorld.do("", "POST", "/auth/google/register", body, 200, &result)
	testWorld.signedIn(sita, result)
	if result.User.FullName != "Sita Rai" {
		t.Fatalf("name: %q", result.User.FullName)
	}
	// The system makes the username: free, and possible for a Devanagari name.
	var suggested struct{ Username string }
	testWorld.do("", "POST", "/auth/username", gin.H{"first_name": "Ram", "last_name": " "}, 400, nil)
	testWorld.do("", "POST", "/auth/username", gin.H{"first_name": "Gita", "last_name": "K.C."}, 200, &suggested)
	if suggested.Username != "gita.kc" {
		t.Fatal(suggested.Username)
	}
	testWorld.do("", "POST", "/auth/username", gin.H{"first_name": "गीता", "last_name": "राई"}, 200, &suggested)
	if len(suggested.Username) != len("user1234") {
		t.Fatal(suggested.Username)
	}
	testWorld.do(sita.token, "PUT", "/me", gin.H{"first_name": "सीता", "last_name": "राई"}, 200, nil)
	var account identity.Account
	testWorld.do(sita.token, "GET", "/me", nil, 200, &account)
	if account.User.FullName != "सीता राई" {
		t.Fatalf("renamed: %q", account.User.FullName)
	}
	// The server says what goes in the circle; a syllable keeps its mark.
	if account.User.Initials != "सीरा" {
		t.Fatalf("initials: %q", account.User.Initials)
	}
	testWorld.do("", "GET", "/me", nil, 401, nil)
	testWorld.do(sita.token, "GET", "/me", nil, 200, nil)

	// A second device waits until the identity key signs it.
	second := newClient("sita")
	second.identity = sita.identity
	record := second.record()
	record.IdentitySignature = nil
	var pending identity.Result
	testWorld.do("", "POST", "/auth/login", identity.Login{Credential: identity.Credential{IDToken: "good"}, Device: &record}, 200, &pending)
	if code := testWorld.do(pending.Token, "GET", "/inbox", nil, 403, nil); code != "DEVICE_PENDING" {
		t.Fatal(code)
	}
	approve := "/devices/" + pending.Device.ID + "/approve"
	testWorld.do(pending.Token, "POST", approve, gin.H{"identity_signature": second.record().IdentitySignature}, 403, nil)
	testWorld.do(sita.token, "POST", approve, gin.H{"identity_signature": make([]byte, 64)}, 400, nil)
	testWorld.do(sita.token, "POST", approve, gin.H{"identity_signature": second.record().IdentitySignature}, 200, nil)
	testWorld.do(pending.Token, "GET", "/inbox", nil, 200, nil)
	var challenge struct{ Nonce []byte }
	testWorld.do("", "POST", "/auth/challenge", gin.H{"device_id": sita.deviceID}, 200, &challenge)
	login := identity.Login{Credential: identity.Credential{IDToken: "good"}, DeviceID: sita.deviceID,
		Signature: ed25519.Sign(sita.signing, identity.SignedBytes("login", []byte(sita.deviceID), challenge.Nonce))}
	testWorld.do("", "POST", "/auth/login", login, 200, nil)
	testWorld.do("", "POST", "/auth/login", login, 401, nil)
	testWorld.do(sita.token, "DELETE", "/devices/"+pending.Device.ID, nil, 200, nil)
	testWorld.do(pending.Token, "GET", "/inbox", nil, 401, nil)
}

func TestPrivateMessages(t *testing.T) {
	testWorld := newWorld(t)
	ram, sita, eve := testWorld.register("ram", "+9779800000001"), testWorld.register("sita", "+9779800000002"), testWorld.register("eve", "+9779800000003")

	// No conversation, no keys.
	testWorld.do(ram.token, "POST", "/users/"+sita.userID+"/prekey-bundles", nil, 404, nil)
	var conversation chat.Conversation
	testWorld.do(ram.token, "POST", "/conversations/direct", gin.H{"user": "sita"}, 200, &conversation)
	path := "/conversations/" + conversation.ID
	testWorld.do(eve.token, "GET", path, nil, 404, nil)

	var claim keys.Claim
	testWorld.do(ram.token, "POST", "/users/"+sita.userID+"/prekey-bundles", nil, 200, &claim)
	bundle := claim.Devices[0]
	if bundle.KEMIsLastResort || bundle.KEM == nil || bundle.OneTimeEC == nil {
		t.Fatalf("bundle: %+v", bundle)
	}

	// Sita is online.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	socket, _, err := websocket.Dial(ctx, strings.Replace(testWorld.baseURL, "http", "ws", 1)+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.CloseNow()
	next := func() (received struct{ Type string }) {
		if err := wsjson.Read(ctx, socket, &received); err != nil {
			t.Fatal(err)
		}
		return received
	}
	if err := wsjson.Write(ctx, socket, gin.H{"type": "auth", "data": gin.H{"token": sita.token}}); err != nil {
		t.Fatal(err)
	}
	if received := next(); received.Type != "ready" {
		t.Fatal(received.Type)
	}

	// Typing is passed to the other person and never back to the writer.
	writer, _, err := websocket.Dial(ctx, strings.Replace(testWorld.baseURL, "http", "ws", 1)+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.CloseNow()
	var reply struct{ Type string }
	for _, sentFrame := range []gin.H{
		{"type": "auth", "data": gin.H{"token": ram.token}},
		{"type": "typing", "data": gin.H{"conversation_id": path[strings.LastIndex(path, "/")+1:], "active": true}},
	} {
		if err := wsjson.Write(ctx, writer, sentFrame); err != nil {
			t.Fatal(err)
		}
		if err := wsjson.Read(ctx, writer, &reply); err != nil {
			t.Fatal(err)
		}
	}
	if reply.Type != "result" {
		t.Fatal(reply.Type)
	}
	if received := next(); received.Type != "typing" {
		t.Fatal(received.Type)
	}

	const secret = "puja starts at sunrise"
	sealed := seal(t, bundle, sita.kemKey.EncapsulationKey().Bytes(), secret)
	outgoing := chat.Outgoing{ClientID: "1", Kind: "message", Recipients: []chat.Recipient{{DeviceID: sita.deviceID, Ciphertext: sealed}}}
	var sent, again chat.Sent
	testWorld.do(ram.token, "POST", path+"/messages", outgoing, 200, &sent)
	testWorld.do(ram.token, "POST", path+"/messages", outgoing, 200, &again)
	if sent.ID != again.ID {
		t.Fatal("a retry made a second message")
	}
	if received := next(); received.Type != "message.new" {
		t.Fatal(received.Type)
	}
	bad := chat.Outgoing{ClientID: "2", Kind: "message", Recipients: []chat.Recipient{{DeviceID: eve.deviceID, Ciphertext: sealed}}}
	if code := testWorld.do(ram.token, "POST", path+"/messages", bad, 409, nil); code != "DEVICE_LIST_MISMATCH" {
		t.Fatal(code)
	}

	var inbox []chat.Envelope
	testWorld.do(sita.token, "GET", "/inbox", nil, 200, &inbox)
	if len(inbox) != 1 {
		t.Fatalf("inbox: %d", len(inbox))
	}
	if text, err := sita.open(inbox[0].Ciphertext); err != nil || text != secret {
		t.Fatalf("open: %q, %v", text, err)
	}
	// Nobody else's keys open it.
	if _, err := eve.open(inbox[0].Ciphertext); err == nil {
		t.Fatal("another user's keys opened the message")
	}
	var leaked int64
	query := testWorld.database.Raw("SELECT count(*) FROM inbox WHERE encode(ciphertext, 'escape') LIKE ?", "%"+secret+"%").Scan(&leaked)
	if query.Error != nil || leaked != 0 {
		t.Fatalf("plaintext stored: %d, %v", leaked, query.Error)
	}

	if err := wsjson.Write(ctx, socket, gin.H{"type": "inbox.ack", "ref": "a", "data": gin.H{"message_ids": []string{sent.ID}}}); err != nil {
		t.Fatal(err)
	}
	if received := next(); received.Type != "result" {
		t.Fatal(received.Type)
	}
	var left int64
	testWorld.database.Raw("SELECT count(*) FROM inbox").Scan(&left)
	if left != 0 {
		t.Fatal("acked message kept")
	}

	testWorld.do(sita.token, "PUT", "/users/"+ram.userID+"/block", nil, 200, nil)
	outgoing.ClientID = "3"
	testWorld.do(ram.token, "POST", path+"/messages", outgoing, 403, nil)
	testWorld.do(ram.token, "POST", path+"/calls", gin.H{}, 403, nil)
}

func TestOneTimeKeysAreNeverShared(t *testing.T) {
	testWorld := newWorld(t)
	ram, sita := testWorld.register("ram", "+9779800000001"), testWorld.register("sita", "+9779800000002")
	testWorld.do(ram.token, "POST", "/conversations/direct", gin.H{"user": "sita"}, 200, nil)
	testWorld.upload(sita, 10, 20)
	// Uploading a used or older id again is refused.
	testWorld.do(sita.token, "PUT", "/keys", keys.Upload{OneTimeEC: []keys.Prekey{{KeyID: 1, PublicKey: x25519().PublicKey().Bytes()}}}, 409, nil)

	caller := identity.Session{UserID: ram.userID, DeviceID: ram.deviceID, Status: "active"}
	var mutex sync.Mutex
	var group sync.WaitGroup
	seen := map[int64]bool{}
	for range 12 {
		group.Go(func() {
			claim, _, err := testWorld.application.Keys.Claim(context.Background(), caller, sita.userID)
			if err != nil {
				t.Error(err)
				return
			}
			mutex.Lock()
			defer mutex.Unlock()
			id := claim.Devices[0].KEM.KeyID
			if seen[id] {
				t.Errorf("KEM key %d handed out twice", id)
			}
			seen[id] = true
		})
	}
	group.Wait()
}

func TestPujaAndCall(t *testing.T) {
	testWorld := newWorld(t)
	host, ram, sita := testWorld.register("host", "+9779800000001"), testWorld.register("ram", "+9779800000002"), testWorld.register("sita", "+9779800000003")

	var event puja.Puja
	testWorld.do(host.token, "POST", "/pujas", gin.H{"title": "Satyanarayan", "starts_at": time.Now().Add(time.Hour)}, 200, &event)
	var invite puja.Invite
	testWorld.do(host.token, "POST", "/pujas/"+event.ID+"/invites", gin.H{"max_uses": 1, "expires_in_hours": 1}, 200, &invite)
	testWorld.do(ram.token, "POST", "/pujas/join", gin.H{"code": invite.Code}, 200, nil)
	testWorld.do(sita.token, "POST", "/pujas/join", gin.H{"code": invite.Code}, 404, nil)
	testWorld.do(ram.token, "POST", "/pujas/"+event.ID+"/invites", gin.H{}, 403, nil)
	testWorld.do(host.token, "POST", "/pujas/"+event.ID+"/members", gin.H{"users": []string{"+9779800000003"}}, 200, nil)

	path := "/conversations/" + event.ID
	var roster chat.Roster
	testWorld.do(ram.token, "GET", path, nil, 200, &roster)
	if len(roster.Members) != 3 || roster.Epoch != 1 {
		t.Fatalf("roster: %d members, epoch %d", len(roster.Members), roster.Epoch)
	}
	group := chat.Outgoing{ClientID: "g1", Kind: "message", Epoch: 1, Ciphertext: []byte("group ciphertext")}
	testWorld.do(ram.token, "POST", path+"/messages", group, 200, nil)

	// Calls: only a host starts; attendees listen unless allowed to publish.
	testWorld.do(ram.token, "POST", path+"/calls", gin.H{"video": true}, 403, nil)
	var started call.Call
	testWorld.do(host.token, "POST", path+"/calls", gin.H{"video": true}, 200, &started)
	var ticket call.Ticket
	testWorld.do(ram.token, "POST", "/calls/"+started.ID+"/token", nil, 200, &ticket)
	if ticket.CanPublish || ticket.Token == "" {
		t.Fatalf("attendee ticket: %+v", ticket)
	}
	testWorld.do(host.token, "PUT", "/pujas/"+event.ID+"/members/"+ram.userID+"/role", gin.H{"role": "cohost"}, 200, nil)
	testWorld.do(ram.token, "POST", "/calls/"+started.ID+"/token", nil, 200, &ticket)
	if !ticket.CanPublish {
		t.Fatal("co-host cannot publish")
	}

	// Removal: new epoch, out of the call, no more sending or joining.
	testWorld.do(host.token, "DELETE", "/pujas/"+event.ID+"/members/"+ram.userID, nil, 200, nil)
	testWorld.do(ram.token, "POST", "/calls/"+started.ID+"/token", nil, 404, nil)
	testWorld.do(ram.token, "GET", path, nil, 404, nil)
	group.ClientID = "g2"
	testWorld.do(ram.token, "POST", path+"/messages", group, 404, nil)
	if code := testWorld.do(sita.token, "POST", path+"/messages", group, 409, nil); code != "EPOCH_MISMATCH" {
		t.Fatal(code)
	}
	testWorld.mutex.Lock()
	removed := strings.Join(testWorld.removed, ",")
	testWorld.mutex.Unlock()
	if !strings.Contains(removed, ram.deviceID) {
		t.Fatal("removed member not dropped from the call")
	}
	// A token issued before the removal is caught when its holder connects.
	if err := testWorld.application.Calls.Joined(context.Background(), started.ID, ram.deviceID); err != nil {
		t.Fatal(err)
	}
	// The removed member cannot use a code to come back; the host can add them again.
	testWorld.do(host.token, "POST", "/pujas/"+event.ID+"/invites", gin.H{"max_uses": 5, "expires_in_hours": 1}, 200, &invite)
	testWorld.do(ram.token, "POST", "/pujas/join", gin.H{"code": invite.Code}, 403, nil)
	testWorld.do(host.token, "POST", "/pujas/"+event.ID+"/members", gin.H{"users": []string{"ram"}}, 200, nil)
	testWorld.do(ram.token, "GET", path, nil, 200, nil)
	testWorld.do(host.token, "PATCH", "/pujas/"+event.ID, gin.H{"status": "ended"}, 200, nil)
	testWorld.do(sita.token, "POST", "/calls/"+started.ID+"/token", nil, 404, nil)
}
