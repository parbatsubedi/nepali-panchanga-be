package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/platform/middleware"
)

func TestAccessLogRecordsIPAndDevice(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var output bytes.Buffer
	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	router.Use(middleware.AccessLog(slog.New(slog.NewJSONHandler(&output, nil))))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "203.0.113.7:4000"
	request.Header.Set("X-Forwarded-For", "198.51.100.1") // untrusted, must be ignored
	request.Header.Set("User-Agent", strings.Repeat("a", 300))
	router.ServeHTTP(httptest.NewRecorder(), request)

	var line struct {
		IP     string `json:"ip"`
		Device string `json:"device"`
	}
	if err := json.Unmarshal(output.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	if line.IP != "203.0.113.7" || len(line.Device) != 200 {
		t.Fatalf("ip = %q, device length = %d", line.IP, len(line.Device))
	}
}
