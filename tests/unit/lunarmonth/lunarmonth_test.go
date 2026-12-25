package lunarmonth_test

import (
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/suryasiddhanta"
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/lunarmonth"
)

var surya = element.Solver{At: func(jde float64) element.Longitudes {
	sun, moon := suryasiddhanta.Longitudes(astronomy.JulianDay(astronomy.TimeFromJDE(jde)))
	return element.Longitudes{Sun: sun, Moon: moon}
}}

// Over 1975-2099 months follow without a gap; the name advances by one, except
// that an adhik month takes the name of the month after it.
func TestSequence(t *testing.T) {
	at := time.Date(1975, 1, 1, 0, 0, 0, 0, time.UTC)
	var prev lunarmonth.Month
	adhik, kshaya, months := 0, 0, 0
	for at.Year() < 2100 {
		m, err := lunarmonth.Of(surya, at, time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		if prev.ID != 0 {
			want := prev.ID%12 + 1
			if prev.Adhik {
				want = prev.ID
			}
			if !m.Start.Equal(prev.End) {
				t.Fatalf("gap before %s", m.Start)
			}
			// A kshaya month swallows a name.
			if m.ID != want && !prev.Kshaya && !m.Kshaya {
				t.Errorf("%s: month %d after %d (adhik %v)", m.Start.Format(time.DateOnly), m.ID, prev.ID, prev.Adhik)
			}
		}
		if m.Adhik {
			adhik++
		}
		if m.Kshaya {
			kshaya++
		}
		months++
		prev, at = m, m.End.Add(48*time.Hour)
	}
	t.Logf("%d months, %d adhik, %d kshaya", months, adhik, kshaya)
	// About one extra month in 32.5.
	if rate := float64(months) / float64(adhik); rate < 30 || rate > 35 {
		t.Errorf("one adhik month in %.1f", rate)
	}
}

// Adhik Shrawan of BS 2080 and Adhik Jestha of BS 2083.
func TestRecentAdhikMonths(t *testing.T) {
	for date, want := range map[string]string{"2023-08-01": "Shravana", "2026-06-01": "Jyeshtha"} {
		at, _ := time.Parse(time.DateOnly, date)
		m, err := lunarmonth.Of(surya, at, time.UTC)
		if err != nil || !m.Adhik || m.EN != want {
			t.Errorf("%s: %s adhik=%v %v, want adhik %s", date, m.EN, m.Adhik, err, want)
		}
	}
}
