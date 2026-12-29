// Package apidocs_test fails when a route is missing from the OpenAPI file or the
// Postman collection.
package apidocs_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	astronomyapi "nepali-panchanga-be/internal/modules/astronomy/httpapi"
	callapi "nepali-panchanga-be/internal/modules/call/httpapi"
	chatapi "nepali-panchanga-be/internal/modules/chat/httpapi"
	contactsapi "nepali-panchanga-be/internal/modules/contacts/httpapi"
	groupapi "nepali-panchanga-be/internal/modules/group/httpapi"
	identityapi "nepali-panchanga-be/internal/modules/identity/httpapi"
	keysapi "nepali-panchanga-be/internal/modules/keys/httpapi"
	kundaliapi "nepali-panchanga-be/internal/modules/kundali/httpapi"
	locationapi "nepali-panchanga-be/internal/modules/location/httpapi"
	officialapi "nepali-panchanga-be/internal/modules/official/httpapi"
	panchangaapi "nepali-panchanga-be/internal/modules/panchanga/httpapi"
	patroapi "nepali-panchanga-be/internal/modules/patro/httpapi"
	pujaapi "nepali-panchanga-be/internal/modules/puja/httpapi"
	pushapi "nepali-panchanga-be/internal/modules/push/httpapi"
	"nepali-panchanga-be/internal/modules/realtime"
	"nepali-panchanga-be/internal/platform/server"
)

var parameter = regexp.MustCompile(`(:\w+|\{\{?\w+\}?\})`)

// shape makes /a/:id, /a/{id} and /a/{{id}} the same route.
func shape(method, path string) string {
	return method + " " + parameter.ReplaceAllString(path, "*")
}

func routes() []string {
	gin.SetMode(gin.TestMode)
	// Only the routes are listed, so no service is needed.
	router := server.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)),
		astronomyapi.New(nil), panchangaapi.New(nil), patroapi.New(nil, nil), kundaliapi.New(nil, nil),
		officialapi.New(nil, func(*gin.Context) {}), identityapi.New(nil), keysapi.New(nil, nil, nil),
		chatapi.New(nil, nil), contactsapi.New(nil, nil), groupapi.New(nil, nil), pujaapi.New(nil, nil),
		callapi.New(nil, nil), pushapi.New(nil, nil), locationapi.New(nil), realtime.NewHub())
	var all []string
	for _, route := range router.Routes() {
		all = append(all, shape(route.Method, strings.TrimPrefix(route.Path, "/api")))
	}
	return all
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	content, err := os.ReadFile("../../../docs/api/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestOpenAPIHasEveryRoute(t *testing.T) {
	documented := map[string]bool{}
	path := ""
	for _, line := range strings.Split(string(read(t, "openapi.yaml")), "\n") {
		if strings.HasPrefix(line, "  /") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if match := regexp.MustCompile(`^    (get|post|put|patch|delete):`).FindStringSubmatch(line); match != nil {
			documented[shape(strings.ToUpper(match[1]), path)] = true
		}
	}
	for _, route := range routes() {
		if !documented[route] {
			t.Errorf("not in openapi.yaml: %s", route)
		}
	}
}

func TestPostmanHasEveryRoute(t *testing.T) {
	type request struct {
		Method string
		URL    struct{ Path []string }
	}
	var collection struct {
		Item []struct{ Item []struct{ Request request } }
	}
	if err := json.Unmarshal(read(t, "nepali-panchanga.postman_collection.json"), &collection); err != nil {
		t.Fatal(err)
	}
	var documented []string
	for _, folder := range collection.Item {
		for _, item := range folder.Item {
			documented = append(documented, item.Request.Method+" /"+strings.Join(item.Request.URL.Path, "/"))
		}
	}
	for _, route := range routes() {
		method, path, _ := strings.Cut(route, " ")
		// The WebSocket is not an HTTP request in Postman.
		if path == "/ws" {
			continue
		}
		// An example value may stand where the route has a parameter.
		wanted := regexp.MustCompile("^" + method + " " + strings.ReplaceAll(regexp.QuoteMeta(path), `\*`, `[^/]+`) + "$")
		found := false
		for _, got := range documented {
			found = found || wanted.MatchString(got)
		}
		if !found {
			t.Errorf("not in the Postman collection: %s", route)
		}
	}
}
