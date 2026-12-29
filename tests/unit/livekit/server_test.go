package livekit_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	"nepali-panchanga-be/internal/platform/livekit"
)

// Runs only against a real server: TEST_LIVEKIT_URL=http://127.0.0.1:7880 with its
// TEST_LIVEKIT_KEY and TEST_LIVEKIT_SECRET.
func TestRealServer(t *testing.T) {
	url := os.Getenv("TEST_LIVEKIT_URL")
	if url == "" {
		t.Skip("set TEST_LIVEKIT_URL")
	}
	c := livekit.New(url, url, os.Getenv("TEST_LIVEKIT_KEY"), os.Getenv("TEST_LIVEKIT_SECRET"))
	ctx := context.Background()
	if err := c.CreateRoom(ctx, "check"); err != nil {
		t.Fatal(err)
	}
	if err := c.RemoveParticipant(ctx, "check", "nobody"); err != nil {
		t.Fatal(err)
	}
	token, err := c.JoinToken("check", "device", true)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.Get(url + "/rtc/validate?access_token=" + token)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("join token refused: %s", res.Status)
	}
	if err := c.DeleteRoom(ctx, "check"); err != nil {
		t.Fatal(err)
	}
}
