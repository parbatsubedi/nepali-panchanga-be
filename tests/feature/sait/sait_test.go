package sait_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/panchanga"
	"nepali-panchanga-be/internal/modules/patro"
	saitapi "nepali-panchanga-be/internal/modules/sait/httpapi"
)

func router(t *testing.T) *gin.Engine {
	gin.SetMode(gin.TestMode)
	bs, err := calendar.New()
	if err != nil {
		t.Fatal(err)
	}
	ephemeris, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	patros, err := patro.NewService(bs, panchanga.NewService(astronomy.NewService(ephemeris)))
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	saitapi.New(bs, patros).Register(r)
	return r
}

func read(t *testing.T, r *gin.Engine, year int) (int, saitapi.Year) {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/sait?year="+strconv.Itoa(year), nil))
	var body struct{ Data saitapi.Year }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return w.Code, body.Data
}

func published(t *testing.T, file string) map[string]map[string][]int {
	var out struct{ Dates map[string]map[string][]int }
	data, err := os.ReadFile("../../fixtures/sait/" + file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out.Dates
}

// The printed lists are only a yardstick: the API never reads or serves them.
// The floors sit just under the F1 (the harmonic mean of precision and recall)
// each rule scores, so that a change that loses days fails. The ceremony rules
// were tuned on 2082 and 2083; 2081 is the year they had not seen.
func TestAgainstPublished(t *testing.T) {
	floors := map[int]map[string]float64{
		2081: {"agni": 0.95, "rudri": 0.93, "vivah": 0.50, "bratabandha": 0.65, "pasni": 0.44, "griha_pravesh": 0.30, "griharambha": 0.14, "business": 0.62},
		2082: {"agni": 0.86, "rudri": 0.83, "vivah": 0.68, "bratabandha": 0.90, "pasni": 0.55, "griha_pravesh": 0.38, "griharambha": 0.45, "business": 0.50},
		2083: {"agni": 0.95, "rudri": 0.93, "vivah": 0.80, "bratabandha": 0.72, "pasni": 0.55, "griha_pravesh": 0.64, "griharambha": 0.55, "business": 0.70},
	}
	r := router(t)
	for year, floor := range floors {
		want := published(t, "published_"+strconv.Itoa(year)+".json")
		status, out := read(t, r, year)
		if status != http.StatusOK || len(out.Occasions) != len(floor)+1+added {
			t.Fatalf("%d: status %d, %d occasions", year, status, len(out.Occasions))
		}
		for _, occasion := range out.Occasions {
			if floor[occasion.ID] == 0 {
				continue
			}
			got, both, total := 0, 0, 0
			for _, days := range want[occasion.ID] {
				total += len(days)
			}
			for _, month := range occasion.Months {
				for _, day := range month.Days {
					got++
					if slices.Contains(want[occasion.ID][strconv.Itoa(month.Month)], day) {
						both++
					}
				}
			}
			f1 := 2 * float64(both) / float64(got+total)
			t.Logf("%d %s: F1 %.2f (calculated %d, printed %d, both %d)", year, occasion.ID, f1, got, total, both)
			if f1 < floor[occasion.ID] {
				t.Errorf("%d %s: F1 %.2f, below %.2f", year, occasion.ID, f1, floor[occasion.ID])
			}
		}
	}
}

// The ceremonies with no printed list to measure them against, besides vehicle puja.
const added = 8

// Every list is calculated for any year in the calendar.
func TestAnyYear(t *testing.T) {
	r := router(t)
	_, out := read(t, r, 2084)
	if len(out.Occasions) != 9+added {
		t.Fatalf("%+v", out.Occasions)
	}
	for _, occasion := range out.Occasions {
		if len(occasion.Months) == 0 {
			t.Errorf("%s: no days", occasion.ID)
		}
		for _, month := range occasion.Months {
			if len(month.Days) == 0 {
				t.Errorf("%s: %+v", occasion.ID, month)
			}
		}
	}
	if status, _ := read(t, r, 1); status != http.StatusBadRequest {
		t.Errorf("year 1: status %d", status)
	}
}
