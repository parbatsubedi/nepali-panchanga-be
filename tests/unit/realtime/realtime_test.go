package realtime_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/realtime"
)

func TestSocketsBeyondTheCapAreRefused(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hub := realtime.NewHub()
	hub.MaxSockets = 1
	router := gin.New()
	hub.Register(router)
	api := httptest.NewServer(router)
	defer api.Close()
	url := "ws" + strings.TrimPrefix(api.URL, "http") + "/ws"

	// Not signed in yet, and already counted.
	first, _, err := websocket.Dial(context.Background(), url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer first.CloseNow()
	_, response, err := websocket.Dial(context.Background(), url, nil)
	if err == nil || response == nil || response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("the second socket was not refused: %v", err)
	}
}
