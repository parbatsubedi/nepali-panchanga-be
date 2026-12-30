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

// The rules were fitted on 2083; 2082 is the year they had not seen. The floors
// sit just under what they score, so that a change that loses days fails.
func TestCalculatedAgainstPublished(t *testing.T) {
	r := router(t)
	for year, floor := range map[int]float64{2083: 0.87, 2082: 0.83} {
		var published struct{ Dates map[string]map[string][]int }
		data, err := os.ReadFile("../../fixtures/sait/published_" + strconv.Itoa(year) + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &published); err != nil {
			t.Fatal(err)
		}
		status, out := read(t, r, year)
		if status != http.StatusOK {
			t.Fatalf("%d: status %d", year, status)
		}
		for _, occasion := range out.Occasions {
			if !occasion.Calculated {
				continue
			}
			want, got, both, total := published.Dates[occasion.ID], 0, 0, 0
			for _, days := range want {
				total += len(days)
			}
			for _, month := range occasion.Months {
				for _, day := range month.Days {
					got++
					if slices.Contains(want[strconv.Itoa(month.Month)], day) {
						both++
					}
				}
			}
			precision, recall := float64(both)/float64(got), float64(both)/float64(total)
			t.Logf("%d %s: precision %.2f recall %.2f", year, occasion.ID, precision, recall)
			if precision < floor || recall < floor {
				t.Errorf("%d %s: precision %.2f recall %.2f, below %.2f", year, occasion.ID, precision, recall, floor)
			}
		}
	}
}

// Ceremony lists exist only for a year on record; the calculated ones for any.
func TestUnpublishedYear(t *testing.T) {
	r := router(t)
	_, out := read(t, r, 2084)
	if len(out.Occasions) != 2 || !out.Occasions[0].Calculated || len(out.Occasions[0].Months) == 0 {
		t.Fatalf("%+v", out.Occasions)
	}
	if status, _ := read(t, r, 1); status != http.StatusBadRequest {
		t.Errorf("year 1: status %d", status)
	}
}
