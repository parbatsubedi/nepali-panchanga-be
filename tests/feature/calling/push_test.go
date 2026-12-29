package calling_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/platform/fcm"
)

type fakePhones struct {
	mutex sync.Mutex
	sent  []fcm.Message
}

func (phones *fakePhones) Send(_ context.Context, message fcm.Message) error {
	phones.mutex.Lock()
	defer phones.mutex.Unlock()
	phones.sent = append(phones.sent, message)
	if message.Token == "dead" {
		return fcm.ErrUnregistered
	}
	return nil
}

// next waits for the notification count to reach n and returns the last one.
func (phones *fakePhones) next(t *testing.T, n int) fcm.Message {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		phones.mutex.Lock()
		sent := append([]fcm.Message{}, phones.sent...)
		phones.mutex.Unlock()
		if len(sent) == n {
			return sent[n-1]
		}
		if time.Now().After(deadline) {
			t.Fatalf("notifications: %+v, want %d", sent, n)
		}
	}
}

func TestPushNotifications(t *testing.T) {
	testWorld := newWorld(t)
	phones := &fakePhones{}
	testWorld.application.Push.Sender = phones
	ram := testWorld.register("ram", "+9779800000001")
	sita := testWorld.register("sita", "+9779800000002")
	testWorld.do("", "PUT", "/push/token", gin.H{"token": "x"}, 401, nil)
	testWorld.do(sita.token, "PUT", "/push/token", gin.H{"token": " "}, 400, nil)
	testWorld.do(ram.token, "PUT", "/push/token", gin.H{"token": "ram-phone"}, 200, nil)
	testWorld.do(sita.token, "PUT", "/push/token", gin.H{"token": "sita-phone"}, 200, nil)

	// Only the one asked is told, in the language their phone reads.
	testWorld.do(ram.token, "POST", "/contacts", gin.H{"username": "sita"}, 200, nil)
	if message := phones.next(t, 1); message.Token != "sita-phone" || message.Data["event"] != "contacts.requested" || message.Body == "" {
		t.Fatalf("request: %+v", message)
	}
	testWorld.do(sita.token, "POST", "/contacts/"+ram.userID+"/accept", nil, 200, nil)

	var direct struct {
		ID string `json:"id"`
	}
	testWorld.do(ram.token, "POST", "/conversations/direct", gin.H{"user": "sita"}, 200, &direct)
	var started struct {
		ID string `json:"id"`
	}
	// The caller's own phone does not ring.
	testWorld.do(ram.token, "POST", "/conversations/"+direct.ID+"/calls", gin.H{"video": false}, 200, &started)
	if message := phones.next(t, 2); message.Token != "sita-phone" || message.Data["conversation_id"] != direct.ID ||
		!message.DataOnly || message.Data["call_id"] != started.ID || message.Expires == 0 {
		t.Fatalf("call: %+v", message)
	}
	// Hanging up stops the ringing on both phones.
	testWorld.do(ram.token, "POST", "/calls/"+started.ID+"/end", nil, 200, nil)
	if message := phones.next(t, 4); message.Data["event"] != "call.ended" || message.Data["call_id"] != started.ID {
		t.Fatalf("ended: %+v", message)
	}

	// A token Firebase has dropped is forgotten; a signed-out phone is never told.
	testWorld.do(sita.token, "DELETE", "/push/token", nil, 200, nil)
	testWorld.do(ram.token, "PUT", "/push/token", gin.H{"token": "dead"}, 200, nil)
	testWorld.do(sita.token, "POST", "/conversations/"+direct.ID+"/calls", gin.H{"video": true}, 200, nil)
	phones.next(t, 5)
	var left int64
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		testWorld.application.Push.Database.Raw("SELECT count(*) FROM push_tokens").Scan(&left)
		if left == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("tokens left: %d", left)
		}
	}
}
