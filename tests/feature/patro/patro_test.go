package patro_test

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/meeus"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/calendar"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/patro"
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

// Reports, without failing, how far calculated elements at sunrise are from the
// published ones. The methodologies differ; B6 investigates.
func TestCompareWithPublished(t *testing.T) {
	s := newService(t)
	y, _ := s.cal.Year(2083)
	agree := map[string]int{}
	var gaps []float64
	for i := range y.Days() {
		d, err := s.Day(context.Background(), y.Start.AddDate(0, 0, i), ktm)
		if err != nil {
			t.Fatal(err)
		}
		if d.Published == nil {
			t.Fatalf("%s: no published panchanga", d.AD)
		}
		e := d.Panchanga.Elements
		tithi := e.Tithi[0].Number
		if e.Tithi[0].ID == 30 {
			tithi = 30
		}
		if d.Published.Tithi.Value == strconv.Itoa(tithi) {
			agree["tithi"]++
			var g, p int
			if n, _ := fmt.Sscanf(d.Published.Tithi.GhadiPala, "%d|%d", &g, &p); n == 2 {
				// 1 ghadi is 24 minutes, 1 pala 24 seconds.
				end := d.Panchanga.Sunrise.Add(time.Duration(g*1440+p*24) * time.Second)
				gaps = append(gaps, e.Tithi[0].End.Sub(end).Hours())
			}
		}
	}
	var sum, low, high float64
	for _, g := range gaps {
		sum, low, high = sum+g, min(low, g), max(high, g)
	}
	t.Logf("udaya tithi agrees on %d of %d days; end time, ours minus published: mean %+.2f h, range %+.2f to %+.2f (%d days)",
		agree["tithi"], y.Days(), sum/float64(len(gaps)), low, high, len(gaps))
}
