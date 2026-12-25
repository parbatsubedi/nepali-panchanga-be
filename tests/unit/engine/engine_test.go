package engine_test

import (
	"testing"
	"time"

	"nepali-panchanga-be/internal/engine"
)

func start(t *testing.T, year, month int) (time.Time, int) {
	t.Helper()
	years, err := engine.Years(year, year)
	if err != nil {
		t.Fatal(err)
	}
	day := years[0].Start
	for _, length := range years[0].Months[:month-1] {
		day = day.AddDate(0, 0, length)
	}
	return day, years[0].Margin[month-1]
}

// One case for each branch of the month-start rule.
func TestMonthStarts(t *testing.T) {
	for _, c := range []struct {
		name        string
		year, month int
		want        string
	}{
		{"Baisakh, midnight rule", 2083, 1, "2026-04-14"},
		{"Magh, sankranti after sunset moves to the next day", 2082, 10, "2026-01-15"},
		{"Shrawan, sankranti before sunrise belongs to the previous day", 2078, 4, "2021-07-16"},
	} {
		if got, _ := start(t, c.year, c.month); got.Format(time.DateOnly) != c.want {
			t.Errorf("%s: %s, want %s", c.name, got.Format(time.DateOnly), c.want)
		}
	}
}

// Calculating one year alone gives the same result as calculating them all,
// years follow each other, and margins are within half a day.
func TestYearsAreConsistent(t *testing.T) {
	all, err := engine.Years(engine.MinYear, engine.MaxYear)
	if err != nil {
		t.Fatal(err)
	}
	for i, y := range all {
		one, err := engine.Years(y.Year, y.Year)
		if err != nil || one[0] != y {
			t.Fatalf("%d alone: %+v %v, want %+v", y.Year, one, err, y)
		}
		days := 0
		for m, length := range y.Months {
			days += length
			if y.Margin[m] < 0 || y.Margin[m] > 720 {
				t.Errorf("%d month %d: margin %d", y.Year, m+1, y.Margin[m])
			}
		}
		if days != 365 && days != 366 {
			t.Errorf("%d: %d days", y.Year, days)
		}
		if i+1 < len(all) && !all[i+1].Start.Equal(y.Start.AddDate(0, 0, days)) {
			t.Errorf("%d does not follow %d", y.Year+1, y.Year)
		}
	}
	if _, err := engine.Years(1974, 1975); err == nil {
		t.Error("1974 accepted")
	}
}

func TestSunLongitudeAtSankranti(t *testing.T) {
	// 1 Baisakh 2083: the Sun is within a day's motion of 0 degrees.
	jd := float64(time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC).Unix())/86400 + 2440587.5
	if l := engine.SunLongitude(jd); l > 1 && l < 359 {
		t.Errorf("longitude %f", l)
	}
}
