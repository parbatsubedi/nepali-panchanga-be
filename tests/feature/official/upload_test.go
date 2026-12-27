package official_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/official"
	"nepali-panchanga-be/internal/modules/official/httpapi"
	"nepali-panchanga-be/internal/platform/server"
)

func TestUploadNeedsTheKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cal, err := calendar.New()
	if err != nil {
		t.Fatal(err)
	}
	svc := official.NewService(t.TempDir(), cal, nil)
	for _, c := range []struct {
		name, key, sent, path, body string
		want                        int
	}{
		{"no key set", "", "anything", "/api/official/uploads", "%PDF-", http.StatusServiceUnavailable},
		{"wrong key", "secret", "guess", "/api/official/uploads", "%PDF-", http.StatusUnauthorized},
		{"not a PDF", "secret", "secret", "/api/official/uploads", "hello", http.StatusBadRequest},
		{"path as id", "secret", "secret", "/api/official/uploads/../pages/1", "{}", http.StatusNotFound},
	} {
		router := server.NewRouter(slog.New(slog.DiscardHandler), httpapi.New(svc, c.key))
		req := httptest.NewRequest(http.MethodPost, c.path, strings.NewReader(c.body))
		req.Header.Set("X-Upload-Key", c.sent)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if c.name == "path as id" {
			if res.Code == http.StatusCreated || res.Code == http.StatusOK {
				t.Errorf("%s: %d", c.name, res.Code)
			}
			continue
		}
		if res.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, res.Code, c.want)
		}
	}
}
