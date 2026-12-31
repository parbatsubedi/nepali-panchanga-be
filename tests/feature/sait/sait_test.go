package sait_test

import (
	"encoding/json"
	"maps"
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

// The floors sit just under the F1 each rule scores against the published lists
// (the harmonic mean of precision and recall), so that a change that loses days
// fails. The ceremony rules were fitted to both years, so these are not a test
// of how they do on a new one: Agreement in the answer is.
func TestAgainstPublished(t *testing.T) {
	floors := map[string]float64{"agni": 0.86, "rudri": 0.83, "vivah": 0.68, "bratabandha": 0.68,
		"pasni": 0.48, "griha_pravesh": 0.38, "griharambha": 0.45, "business": 0.50}
	r := router(t)
	for _, year := range []int{2082, 2083} {
		want := published(t, "published_"+strconv.Itoa(year)+".json")
		status, out := read(t, r, year)
		if status != http.StatusOK || len(out.Occasions) != len(floors) {
			t.Fatalf("%d: status %d, %d occasions", year, status, len(out.Occasions))
		}
		for _, occasion := range out.Occasions {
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
			t.Logf("%d %s: F1 %.2f (calculated %d, published %d, both %d)", year, occasion.ID, f1, got, total, both)
			if f1 < floors[occasion.ID] {
				t.Errorf("%d %s: F1 %.2f, below %.2f", year, occasion.ID, f1, floors[occasion.ID])
			}
		}
	}
}

// Every list is calculated for any year; published days come only where on record.
func TestUnpublishedYear(t *testing.T) {
	r := router(t)
	_, out := read(t, r, 2084)
	if len(out.Occasions) != 8 {
		t.Fatalf("%+v", out.Occasions)
	}
	for _, occasion := range out.Occasions {
		for _, month := range occasion.Months {
			if month.Published != nil || len(month.Days) == 0 {
				t.Errorf("%s: %+v", occasion.ID, month)
			}
		}
	}
	if status, _ := read(t, r, 1); status != http.StatusBadRequest {
		t.Errorf("year 1: status %d", status)
	}
}

// The published days shown beside ours were also checked against Hamro Patro.
func TestPublishedAgreesWithHamroPatro(t *testing.T) {
	hamro := published(t, "hamropatro_2083.json")
	_, out := read(t, router(t), 2083)
	for _, occasion := range out.Occasions {
		got := map[string][]int{}
		for _, month := range occasion.Months {
			if month.Published != nil {
				got[strconv.Itoa(month.Month)] = month.Published
			}
		}
		if !maps.EqualFunc(got, hamro[occasion.ID], slices.Equal) {
			t.Errorf("%s: %v, Hamro Patro has %v", occasion.ID, got, hamro[occasion.ID])
		}
	}
}
