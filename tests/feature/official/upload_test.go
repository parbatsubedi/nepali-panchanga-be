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

// Who counts as an administrator is tested with real accounts in tests/feature/calling.
func TestUploadIsForAdministrators(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cal, err := calendar.New()
	if err != nil {
		t.Fatal(err)
	}
	svc := official.NewService(t.TempDir(), cal, nil)
	refuse := func(c *gin.Context) { c.AbortWithStatus(http.StatusForbidden) }
	allow := func(*gin.Context) {}
	for _, c := range []struct {
		name       string
		admin      gin.HandlerFunc
		path, body string
		want       int
	}{
		{"no accounts", nil, "/api/official/uploads", "%PDF-", http.StatusServiceUnavailable},
		{"not an administrator", refuse, "/api/official/uploads", "%PDF-", http.StatusForbidden},
		{"not a PDF", allow, "/api/official/uploads", "hello", http.StatusBadRequest},
		{"path as id", allow, "/api/official/uploads/../pages/1", "{}", http.StatusNotFound},
	} {
		router := server.NewRouter(slog.New(slog.DiscardHandler), httpapi.New(svc, c.admin))
		req := httptest.NewRequest(http.MethodPost, c.path, strings.NewReader(c.body))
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
