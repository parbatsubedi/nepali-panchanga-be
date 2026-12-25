package patro_test

import (
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/meeus"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/calendar"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/patro"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/projection"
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

// 2083 has an Adhik Jyeshtha, published as 3 Jestha to 1 Ashadh.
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

func TestPublished(t *testing.T) {
	s := newService(t)
	y, err := s.Year(2083)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("../../../internal/modules/patro/data/events_2083.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if total := len(rows) - 1; len(y.Events) != total {
		t.Errorf("%d events placed of %d: some have dates that do not exist", len(y.Events), total)
	}
	first := s.mustDay(t, "2083-01-01")
	if !first.Holiday || first.Published == nil || first.Published.Tithi.Value != "12" {
		t.Errorf("2083-01-01: %+v", first.Published)
	}
	if other := s.mustDay(t, "2082-01-01"); other.Published != nil || len(other.Events) != 0 {
		t.Error("2082 must have no published data")
	}
}

// The default method must reproduce the published 2083 tithi.
func TestMatchesPublished(t *testing.T) {
	s := newService(t)
	y, _ := s.cal.Year(2083)
	agree := 0
	var gaps []float64
	for i := range y.Days() {
		d, err := s.Day(context.Background(), y.Start.AddDate(0, 0, i), ktm)
		if err != nil {
			t.Fatal(err)
		}
		if d.Published == nil {
			t.Fatalf("%s: no published panchanga", d.AD)
		}
		tithi := d.Panchanga.Elements.Tithi[0]
		number := tithi.Number
		if tithi.ID == 30 {
			number = 30
		}
		if d.Published.Tithi.Value != strconv.Itoa(number) {
			t.Logf("%s: tithi %d, published %s", d.BS.Text, number, d.Published.Tithi.Value)
			continue
		}
		agree++
		var g, p int
		if n, _ := fmt.Sscanf(d.Published.Tithi.GhadiPala, "%d|%d", &g, &p); n == 2 {
			// The printed end counts from the printed sunrise. 1 ghadi is 24
			// minutes, 1 pala 24 seconds.
			rise, err := time.ParseInLocation("2006-01-02 15:4", d.AD+" "+d.Published.Sunrise, ktm.Zone)
			if err != nil {
				t.Fatal(err)
			}
			end := rise.Add(time.Duration(g*1440+p*24) * time.Second)
			gaps = append(gaps, math.Abs(tithi.End.Sub(end).Minutes()))
		}
	}
	slices.Sort(gaps)
	median, p95 := gaps[len(gaps)/2], gaps[len(gaps)*95/100]
	t.Logf("udaya tithi agrees on %d of %d days; end difference minutes: median %.2f, 95th %.2f, max %.1f",
		agree, y.Days(), median, p95, gaps[len(gaps)-1])
	if agree < y.Days()-2 || median > 1 || p95 > 2 {
		t.Error("published tithi no longer reproduced")
	}
}

// The calculated years in the dataset must be what the generator produces.
func TestProjectedYearsAreReproducible(t *testing.T) {
	s := newService(t)
	e, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	years, err := projection.Years(s.cal, panchanga.NewService(astronomy.NewService(e)), 2084, 2100)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range years {
		got, err := s.cal.Year(want.Year)
		if err != nil || got != want {
			t.Errorf("%d: dataset %+v, calculated %+v (%v)", want.Year, got, want, err)
		}
	}
}
