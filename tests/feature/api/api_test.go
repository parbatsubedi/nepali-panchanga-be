package api_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/httpapi"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/meeus"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/calendar"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga"
	panchangaapi "github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga/httpapi"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/patro"
	patroapi "github.com/parbatsubedi/nepali-panchanga-be/internal/modules/patro/httpapi"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/platform/server"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestRoutes(t *testing.T) {
	e, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	astro := astronomy.NewService(e)
	bs, err := calendar.New()
	if err != nil {
		t.Fatal(err)
	}
	days := panchanga.NewService(astro)
	patros, err := patro.NewService(bs, days)
	if err != nil {
		t.Fatal(err)
	}
	router := server.NewRouter(discard, httpapi.New(astro), panchangaapi.New(days), patroapi.New(bs, patros))
	for _, tc := range []struct {
		method, target string
		status         int
		contains       string
	}{
		{"GET", "/api/health", 200, `"status":"ok"`},
		{"GET", "/api/astronomy/positions?at=2026-04-14T06:00:00%2B05:45", 200, `"instant":"2026-04-14T00:15:00Z"`},
		{"GET", "/api/astronomy/positions", 200, `"profile":"drik-lahiri-v1"`},
		{"GET", "/api/astronomy/positions?at=yesterday", 400, "INVALID_INSTANT"},
		{"GET", "/api/astronomy/positions?at=", 400, "INVALID_INSTANT"},
		{"GET", "/api/astronomy/positions?at=1700-01-01T00:00:00Z", 400, "DATE_OUT_OF_RANGE"},
		{"GET", "/api/panchanga/day?date=2026-04-14", 200, `"sunrise":"2026-04-14T05:`},
		{"GET", "/api/panchanga/at?at=2026-04-14T06:00:00%2B05:45", 200, `"moon_sun_elongation":314.359861`},
		{"GET", "/api/panchanga/day?date=14-04-2026", 400, "INVALID_DATE"},
		{"GET", "/api/panchanga/day?lat=27.7", 400, "INVALID_LOCATION"},
		{"GET", "/api/panchanga/day?lat=80&lon=0&tz=UTC", 400, "INVALID_LOCATION"},
		{"GET", "/api/panchanga/day?lat=NaN&lon=0&tz=UTC", 400, "INVALID_LOCATION"},
		{"GET", "/api/panchanga/day?lat=27&lon=85&tz=Mars/Base", 400, "INVALID_LOCATION"},
		{"GET", "/api/panchanga/day?date=2101-01-01", 400, "DATE_OUT_OF_RANGE"},
		{"GET", "/api/calendar/convert?ad=2026-04-14", 200, `"date":"2083-01-01"`},
		{"GET", "/api/calendar/convert?bs=2083-01-01", 200, `"ad":"2026-04-14"`},
		{"GET", "/api/calendar/convert", 400, "INVALID_DATE"},
		{"GET", "/api/calendar/convert?bs=2083-01-01&ad=2026-04-14", 400, "INVALID_DATE"},
		{"GET", "/api/calendar/convert?bs=2083-01-32", 400, "INVALID_DATE"},
		{"GET", "/api/calendar/convert?ad=1900-01-01", 400, "DATE_OUT_OF_RANGE"},
		{"GET", "/api/patro/day?bs=2083-01-01", 200, `"nepal_sambat":1146`},
		{"GET", "/api/patro/month?year=2083&month=1", 200, `"length":31`},
		{"GET", "/api/patro/month?year=2083&month=13", 400, "INVALID_DATE"},
		{"GET", "/api/patro/month?year=2083", 400, "INVALID_DATE"},
		{"GET", "/api/patro/year?year=2084", 200, `"calendar_status":"provisional"`},
		{"GET", "/api/patro/year?year=2200", 400, "DATE_OUT_OF_RANGE"},
		{"GET", "/api/panchanga/day?date=2026-04-14", 200, `"profile":"surya-siddhanta-bija-v1"`},
		{"GET", "/api/panchanga/day?date=2026-04-14&method=drik", 200, `"profile":"drik-lahiri-v1"`},
		{"GET", "/api/patro/day?bs=2083-01-01&method=drik", 200, `"profile":"drik-lahiri-v1"`},
		{"GET", "/api/patro/month?year=2090&month=1", 200, `"calendar_status":"provisional"`},
		{"GET", "/api/panchanga/at?method=vedic", 400, "INVALID_METHOD"},
		{"GET", "/api/patro/day?method=vedic", 400, "INVALID_METHOD"},
		{"GET", "/nope", 404, "NOT_FOUND"},
		{"POST", "/api/health", 405, "METHOD_NOT_ALLOWED"},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.target, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s %s: %d %s", tc.method, tc.target, w.Code, w.Body.String())
		}
	}
}

func TestRequestID(t *testing.T) {
	router := server.NewRouter(discard)
	for incoming, keep := range map[string]bool{"abc-123": true, "bad id\n": false, "": false} {
		r := httptest.NewRequest("GET", "/api/health", nil)
		r.Header.Set("X-Request-ID", incoming)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		got := w.Header().Get("X-Request-ID")
		if got == "" || (got == incoming) != keep {
			t.Errorf("incoming %q: got %q", incoming, got)
		}
	}
}

func TestRunStopsOnCancel(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Run(ctx, discard, l, http.NotFoundHandler(), time.Second) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not stop")
	}
}
