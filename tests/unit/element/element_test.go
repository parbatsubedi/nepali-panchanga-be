package element_test

import (
	"encoding/csv"
	"math"
	"os"
	"strconv"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/karana"
	"nepali-panchanga-be/internal/modules/nakshatra"
	"nepali-panchanga-be/internal/modules/rashi"
	"nepali-panchanga-be/internal/modules/yoga"
)

var kinds = map[string]element.Kind{
	"nakshatra": nakshatra.Kind, "yoga": yoga.Kind, "karana": karana.Kind,
	"moon_rashi": rashi.Moon, "sun_rashi": rashi.Sun,
}

func astro(t *testing.T) *astronomy.Service {
	t.Helper()
	e, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	return astronomy.NewService(e)
}

// Where our division ends, Horizons' longitudes must put the element's angle on
// a division boundary. The ayanamsa is a convention and nutation is ours, so
// both are applied to the Horizons values; karana does not depend on them.
func TestEndsAgainstHorizons(t *testing.T) {
	f, err := os.Open("../../testdata/element/horizons_elements.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) != 201 {
		t.Fatal(len(rows), err)
	}
	a := astro(t)
	worst := map[string]float64{}
	for _, row := range rows[1:] {
		var v [4]float64
		for i := range v {
			if v[i], err = strconv.ParseFloat(row[i+1], 64); err != nil {
				t.Fatal(err)
			}
		}
		k := kinds[row[0]]
		p := a.AtJDE(v[0])
		zero := p.Ayanamsa + p.Nutation
		got := k.Angle(element.Longitudes{Sun: astronomy.Normalize(v[2] - zero), Moon: astronomy.Normalize(v[3] - zero)})
		d := math.Abs(math.Remainder(got-(v[1]+1)*k.Degrees, 360)) * 3600
		worst[row[0]] = math.Max(worst[row[0]], d)
		if d > 15 {
			t.Errorf("%s at jde %s: %.1f″ from the boundary", row[0], row[1], d)
		}
	}
	t.Logf("worst, arcseconds: %v", worst)
}

// Over a year each element goes through its divisions in order with no gap.
func TestContinuity(t *testing.T) {
	a := astro(t)
	s := element.Solver{At: func(jde float64) element.Longitudes {
		p := a.AtJDE(jde)
		return element.Longitudes{Sun: p.Sun.Sidereal, Moon: p.Moon.Sidereal}
	}}
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for name, k := range kinds {
		spans, err := s.Spans(k, from, from.AddDate(1, 0, 0))
		if err != nil {
			t.Fatal(name, err)
		}
		shortest, longest := math.Inf(1), 0.0
		for i, sp := range spans {
			h := sp.End.Sub(sp.Start).Hours()
			shortest, longest = math.Min(shortest, h), math.Max(longest, h)
			if i > 0 && (!sp.Start.Equal(spans[i-1].End) || sp.Index != (spans[i-1].Index+1)%k.Count) {
				t.Fatalf("%s: break at %s", name, sp.Start)
			}
		}
		t.Logf("%s: %d spans, %.1f to %.1f h", name, len(spans), shortest, longest)
	}
}
