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
	w := newWorld(t)
	w.register("ram", "+9779800000001")

	// Wrong codes, then the right ones refused after five tries.
	c := newClient("hari")
	var started struct {
		ID string `json:"registration_id"`
	}
	w.do("", "POST", "/auth/phone/start", gin.H{"phone": "+9779800000002", "email": "hari@yopmail.com"}, 200, &started)
	r := identity.PhoneRegistration{RegistrationID: started.ID, PhoneCode: "x", EmailCode: "x",
		Username: "hari", Password: "correct horse battery", IdentityKey: public(c.identity), Device: c.record()}
	for range 5 {
		w.do("", "POST", "/auth/phone/register", r, 400, nil)
	}
	r.PhoneCode, r.EmailCode = w.mail.last["+9779800000002"], w.mail.last["hari@yopmail.com"]
	w.do("", "POST", "/auth/phone/register", r, 400, nil)

	// Production refuses temporary addresses.
	w.app.Accounts.Mail = mailcheck.New(true)
	if code := w.do("", "POST", "/auth/phone/start", gin.H{"phone": "+9779800000003", "email": "x@yopmail.com"}, 400, nil); code != "EMAIL_REJECTED" {
		t.Fatal(code)
	}
	w.google["disposable"] = google.Identity{Subject: "9", Email: "x@mailinator.com"}
	g := newClient("temp")
	body := identity.GoogleRegistration{IDToken: "disposable", Username: "temp", IdentityKey: public(g.identity), Device: g.record()}
	w.do("", "POST", "/auth/google/register", body, 400, nil)
	w.app.Accounts.Mail = mailcheck.New(false)

	// Google sign-up, and no sign-up with a bad token.
	w.google["good"] = google.Identity{Subject: "1", Email: "sita@gmail.com"}
	s := newClient("sita")
	body = identity.GoogleRegistration{IDToken: "forged", Username: "sita", IdentityKey: public(s.identity), Device: s.record()}
	w.do("", "POST", "/auth/google/register", body, 401, nil)
	body.IDToken = "good"
	var result identity.Result
	w.do("", "POST", "/auth/google/register", body, 200, &result)
	w.signedIn(s, result)
	w.do("", "GET", "/me", nil, 401, nil)
	w.do(s.token, "GET", "/me", nil, 200, nil)

	// A second device waits until the identity key signs it.
	second := newClient("sita")
	second.identity = s.identity
	record := second.record()
	record.IdentitySignature = nil
	var pending identity.Result
	w.do("", "POST", "/auth/login", identity.Login{Credential: identity.Credential{IDToken: "good"}, Device: &record}, 200, &pending)
	if code := w.do(pending.Token, "GET", "/inbox", nil, 403, nil); code != "DEVICE_PENDING" {
		t.Fatal(code)
	}
	approve := "/devices/" + pending.Device.ID + "/approve"
	w.do(pending.Token, "POST", approve, gin.H{"identity_signature": second.record().IdentitySignature}, 403, nil)
	w.do(s.token, "POST", approve, gin.H{"identity_signature": make([]byte, 64)}, 400, nil)
	w.do(s.token, "POST", approve, gin.H{"identity_signature": second.record().IdentitySignature}, 200, nil)
	w.do(pending.Token, "GET", "/inbox", nil, 200, nil)
	var challenge struct{ Nonce []byte }
	w.do("", "POST", "/auth/challenge", gin.H{"device_id": s.deviceID}, 200, &challenge)
	login := identity.Login{Credential: identity.Credential{IDToken: "good"}, DeviceID: s.deviceID,
		Signature: ed25519.Sign(s.signing, identity.SignedBytes("login", []byte(s.deviceID), challenge.Nonce))}
	w.do("", "POST", "/auth/login", login, 200, nil)
	w.do("", "POST", "/auth/login", login, 401, nil)
	w.do(s.token, "DELETE", "/devices/"+pending.Device.ID, nil, 200, nil)
	w.do(pending.Token, "GET", "/inbox", nil, 401, nil)
}

func TestPrivateMessages(t *testing.T) {
	w := newWorld(t)
	ram, sita, eve := w.register("ram", "+9779800000001"), w.register("sita", "+9779800000002"), w.register("eve", "+9779800000003")

	// No conversation, no keys.
	w.do(ram.token, "POST", "/users/"+sita.userID+"/prekey-bundles", nil, 404, nil)
	var conversation chat.Conversation
	w.do(ram.token, "POST", "/conversations/direct", gin.H{"user": "sita"}, 200, &conversation)
	path := "/conversations/" + conversation.ID
	w.do(eve.token, "GET", path, nil, 404, nil)

	var claim keys.Claim
	w.do(ram.token, "POST", "/users/"+sita.userID+"/prekey-bundles", nil, 200, &claim)
	bundle := claim.Devices[0]
	if bundle.KEMIsLastResort || bundle.KEM == nil || bundle.OneTimeEC == nil {
		t.Fatalf("bundle: %+v", bundle)
	}

	// Sita is online.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, strings.Replace(w.url, "http", "ws", 1)+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	next := func() (f struct{ Type string }) {
		if err := wsjson.Read(ctx, ws, &f); err != nil {
			t.Fatal(err)
		}
		return f
	}
	if err := wsjson.Write(ctx, ws, gin.H{"type": "auth", "data": gin.H{"token": sita.token}}); err != nil {
		t.Fatal(err)
	}
	if f := next(); f.Type != "ready" {
		t.Fatal(f.Type)
	}

	const secret = "puja starts at sunrise"
	sealed := seal(t, bundle, sita.kem.EncapsulationKey().Bytes(), secret)
	out := chat.Outgoing{ClientID: "1", Kind: "message", Recipients: []chat.Recipient{{DeviceID: sita.deviceID, Ciphertext: sealed}}}
	var sent, again chat.Sent
	w.do(ram.token, "POST", path+"/messages", out, 200, &sent)
	w.do(ram.token, "POST", path+"/messages", out, 200, &again)
	if sent.ID != again.ID {
		t.Fatal("a retry made a second message")
	}
	if f := next(); f.Type != "message.new" {
		t.Fatal(f.Type)
	}
	bad := chat.Outgoing{ClientID: "2", Kind: "message", Recipients: []chat.Recipient{{DeviceID: eve.deviceID, Ciphertext: sealed}}}
	if code := w.do(ram.token, "POST", path+"/messages", bad, 409, nil); code != "DEVICE_LIST_MISMATCH" {
		t.Fatal(code)
	}

	var inbox []chat.Envelope
	w.do(sita.token, "GET", "/inbox", nil, 200, &inbox)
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
	query := w.db.Raw("SELECT count(*) FROM inbox WHERE encode(ciphertext, 'escape') LIKE ?", "%"+secret+"%").Scan(&leaked)
	if query.Error != nil || leaked != 0 {
		t.Fatalf("plaintext stored: %d, %v", leaked, query.Error)
	}

	if err := wsjson.Write(ctx, ws, gin.H{"type": "inbox.ack", "ref": "a", "data": gin.H{"message_ids": []string{sent.ID}}}); err != nil {
		t.Fatal(err)
	}
	if f := next(); f.Type != "result" {
		t.Fatal(f.Type)
	}
	var left int64
	w.db.Raw("SELECT count(*) FROM inbox").Scan(&left)
	if left != 0 {
		t.Fatal("acked message kept")
	}

	w.do(sita.token, "PUT", "/users/"+ram.userID+"/block", nil, 200, nil)
	out.ClientID = "3"
	w.do(ram.token, "POST", path+"/messages", out, 403, nil)
	w.do(ram.token, "POST", path+"/calls", gin.H{}, 403, nil)
}

func TestOneTimeKeysAreNeverShared(t *testing.T) {
	w := newWorld(t)
	ram, sita := w.register("ram", "+9779800000001"), w.register("sita", "+9779800000002")
	w.do(ram.token, "POST", "/conversations/direct", gin.H{"user": "sita"}, 200, nil)
	w.upload(sita, 10, 20)
	// Uploading a used or older id again is refused.
	w.do(sita.token, "PUT", "/keys", keys.Upload{OneTimeEC: []keys.Prekey{{KeyID: 1, PublicKey: x25519().PublicKey().Bytes()}}}, 409, nil)

	by := identity.Session{UserID: ram.userID, DeviceID: ram.deviceID, Status: "active"}
	var mu sync.Mutex
	var group sync.WaitGroup
	seen := map[int64]bool{}
	for range 12 {
		group.Go(func() {
			claim, _, err := w.app.Keys.Claim(context.Background(), by, sita.userID)
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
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
	w := newWorld(t)
	host, ram, sita := w.register("host", "+9779800000001"), w.register("ram", "+9779800000002"), w.register("sita", "+9779800000003")

	var p puja.Puja
	w.do(host.token, "POST", "/pujas", gin.H{"title": "Satyanarayan", "starts_at": time.Now().Add(time.Hour)}, 200, &p)
	var invite puja.Invite
	w.do(host.token, "POST", "/pujas/"+p.ID+"/invites", gin.H{"max_uses": 1, "expires_in_hours": 1}, 200, &invite)
	w.do(ram.token, "POST", "/pujas/join", gin.H{"code": invite.Code}, 200, nil)
	w.do(sita.token, "POST", "/pujas/join", gin.H{"code": invite.Code}, 404, nil)
	w.do(ram.token, "POST", "/pujas/"+p.ID+"/invites", gin.H{}, 403, nil)
	w.do(host.token, "POST", "/pujas/"+p.ID+"/members", gin.H{"users": []string{"+9779800000003"}}, 200, nil)

	path := "/conversations/" + p.ID
	var roster chat.Roster
	w.do(ram.token, "GET", path, nil, 200, &roster)
	if len(roster.Members) != 3 || roster.Epoch != 1 {
		t.Fatalf("roster: %d members, epoch %d", len(roster.Members), roster.Epoch)
	}
	group := chat.Outgoing{ClientID: "g1", Kind: "message", Epoch: 1, Ciphertext: []byte("group ciphertext")}
	w.do(ram.token, "POST", path+"/messages", group, 200, nil)

	// Calls: only a host starts; attendees listen unless allowed to publish.
	w.do(ram.token, "POST", path+"/calls", gin.H{"video": true}, 403, nil)
	var started call.Call
	w.do(host.token, "POST", path+"/calls", gin.H{"video": true}, 200, &started)
	var ticket call.Ticket
	w.do(ram.token, "POST", "/calls/"+started.ID+"/token", nil, 200, &ticket)
	if ticket.CanPublish || ticket.Token == "" {
		t.Fatalf("attendee ticket: %+v", ticket)
	}
	w.do(host.token, "PUT", "/pujas/"+p.ID+"/members/"+ram.userID+"/role", gin.H{"role": "cohost"}, 200, nil)
	w.do(ram.token, "POST", "/calls/"+started.ID+"/token", nil, 200, &ticket)
	if !ticket.CanPublish {
		t.Fatal("co-host cannot publish")
	}

	// Removal: new epoch, out of the call, no more sending or joining.
	w.do(host.token, "DELETE", "/pujas/"+p.ID+"/members/"+ram.userID, nil, 200, nil)
	w.do(ram.token, "POST", "/calls/"+started.ID+"/token", nil, 404, nil)
	w.do(ram.token, "GET", path, nil, 404, nil)
	group.ClientID = "g2"
	w.do(ram.token, "POST", path+"/messages", group, 404, nil)
	if code := w.do(sita.token, "POST", path+"/messages", group, 409, nil); code != "EPOCH_MISMATCH" {
		t.Fatal(code)
	}
	w.mu.Lock()
	removed := strings.Join(w.removed, ",")
	w.mu.Unlock()
	if !strings.Contains(removed, ram.deviceID) {
		t.Fatal("removed member not dropped from the call")
	}
	// A token issued before the removal is caught when its holder connects.
	if err := w.app.Calls.Joined(context.Background(), started.ID, ram.deviceID); err != nil {
		t.Fatal(err)
	}
	// The removed member cannot use a code to come back; the host can add them again.
	w.do(host.token, "POST", "/pujas/"+p.ID+"/invites", gin.H{"max_uses": 5, "expires_in_hours": 1}, 200, &invite)
	w.do(ram.token, "POST", "/pujas/join", gin.H{"code": invite.Code}, 403, nil)
	w.do(host.token, "POST", "/pujas/"+p.ID+"/members", gin.H{"users": []string{"ram"}}, 200, nil)
	w.do(ram.token, "GET", path, nil, 200, nil)
	w.do(host.token, "PATCH", "/pujas/"+p.ID, gin.H{"status": "ended"}, 200, nil)
	w.do(sita.token, "POST", "/calls/"+started.ID+"/token", nil, 404, nil)
}
