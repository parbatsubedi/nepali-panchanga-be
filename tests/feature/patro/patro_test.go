package patro_test

import (
	"context"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/panchanga"
	"nepali-panchanga-be/internal/modules/patro"
)

var ktm = panchanga.Location{Latitude: 27.7172, Longitude: 85.3240, Zone: time.FixedZone("NPT", 5*3600+45*60)}

type fixture struct {
	*patro.Service
	cal *calendar.Calendar
}

func newService(t *testing.T) fixture {
	t.Helper()
	e, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	c, err := calendar.New()
	if err != nil {
		t.Fatal(err)
	}
	s, err := patro.NewService(c, panchanga.NewService(astronomy.NewService(e)))
	if err != nil {
		t.Fatal(err)
	}
	return fixture{s, c}
}

func (s fixture) mustDay(t *testing.T, bs string) patro.Day {
	t.Helper()
	d, err := calendar.Parse(bs)
	if err != nil {
		t.Fatal(err)
	}
	ad, err := s.cal.ToAD(d)
	if err != nil {
		t.Fatal(err)
	}
	day, err := s.Day(context.Background(), ad, ktm)
	if err != nil {
		t.Fatal(err)
	}
	return day
}

// 2083 has an Adhik Jyeshtha, from 3 Jestha to 1 Ashadh.
func TestAdhikMonth(t *testing.T) {
	s := newService(t)
	for bs, c := range map[string]struct {
		month string
		adhik bool
	}{
		"2083-02-02": {"Vaishakha", false}, "2083-02-04": {"Jyeshtha", true},
		"2083-02-31": {"Jyeshtha", true}, "2083-03-03": {"Jyeshtha", false},
	} {
		want, adhik := c.month, c.adhik
		m := s.mustDay(t, bs).LunarMonth
		if m.Adhik != adhik || m.EN != want {
			t.Errorf("%s: %s adhik=%v, want %s adhik=%v", bs, m.EN, m.Adhik, want, adhik)
		}
	}
}

// Nepal Sambat 1147 opens after Laxmi Puja, in Kartik 2083.
func TestNepalSambat(t *testing.T) {
	s := newService(t)
	for bs, want := range map[string]int{"2083-01-01": 1146, "2083-07-01": 1146, "2083-08-01": 1147, "2083-10-01": 1147} {
		if got := s.mustDay(t, bs).Eras.NepalSambat; got != want {
			t.Errorf("%s: NS %d, want %d", bs, got, want)
		}
	}
}

// A year view holds every month and its festivals.
func TestYear(t *testing.T) {
	s := newService(t)
	y, err := s.Year(context.Background(), 2083)
	if err != nil {
		t.Fatal(err)
	}
	days := 0
	for _, m := range y.Months {
		days += m.Length
	}
	if days != y.Days || y.Status != "provisional" || y.Rule == "" || len(y.Festivals) == 0 {
		t.Errorf("year 2083: %d of %d days, status %s, %d festivals", days, y.Days, y.Status, len(y.Festivals))
	}
	for _, f := range y.Festivals {
		if f.Vara.EN == "" || f.Tithi.EN == "" || f.Tithi.Paksha == nil {
			t.Fatalf("%s on %s has no weekday or tithi: %+v", f.ID, f.Date, f)
		}
	}
}
