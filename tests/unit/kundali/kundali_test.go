package kundali_test

import (
	"context"
	"math"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/kundali"
	"nepali-panchanga-be/internal/modules/panchanga"
)

// The periods follow on without a gap and, from a Moon at the start of a
// nakshatra, run the full 120 years.
func TestVimshottari(t *testing.T) {
	birth := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, moon := range []float64{0, 0.5, 3.25, 13, 26.999} {
		d := kundali.Vimshottari(moon, birth)
		if len(d) != 9 || !d[0].Start.Equal(birth) {
			t.Fatalf("%v: %d periods from %v", moon, len(d), d[0].Start)
		}
		for i, p := range d {
			if i > 0 && !p.Start.Equal(d[i-1].End) {
				t.Errorf("%v: gap before %s", moon, p.EN)
			}
			if !p.Antar[0].Start.Equal(p.Start) || p.Antar[len(p.Antar)-1].End.Sub(p.End).Abs() > time.Second {
				t.Errorf("%v: antardashas of %s do not fill it", moon, p.EN)
			}
		}
	}
	years := func(d []kundali.Dasha) float64 { return d[8].End.Sub(birth).Hours() / 24 / 365.25 }
	if got := years(kundali.Vimshottari(0, birth)); math.Abs(got-120) > 1e-6 {
		t.Errorf("full cycle is %v years", got)
	}
	// Half way through Bharani, whose lord is Venus: 10 of its 20 years remain.
	d := kundali.Vimshottari(1.5, birth)
	if left := d[0].End.Sub(birth).Hours() / 24 / 365.25; d[0].EN != "Shukra" || math.Abs(left-10) > 1e-6 {
		t.Errorf("first period %s with %v years", d[0].EN, left)
	}
}

func TestCast(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	s := panchanga.NewService(astronomy.NewService(eph))
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	loc := panchanga.Location{Latitude: 27.7172, Longitude: 85.324, Zone: zone}
	// Just after sunrise the Sun is in the first house or, just over the
	// horizon, the twelfth.
	k, err := kundali.Cast(context.Background(), s, time.Date(2026, 4, 21, 6, 0, 0, 0, zone), loc)
	if err != nil {
		t.Fatal(err)
	}
	if h := k.Grahas[0].House; h != 1 && h != 12 {
		t.Errorf("Sun in house %d at sunrise", h)
	}
	if k.Lagna.House != 1 || k.Lagna.NavamsaHouse != 1 || len(k.Grahas) != 9 {
		t.Errorf("lagna %+v, %d grahas", k.Lagna, len(k.Grahas))
	}
	for _, g := range k.Grahas {
		// Movable signs start their navamsas at themselves, fixed at the ninth
		// from themselves, dual at the fifth.
		sign, part := g.Rashi.ID-1, int(g.Degree*9/30)
		start := []int{0, 8, 4}[sign%3]
		if want := (sign+start+part)%12 + 1; g.Navamsa.ID != want {
			t.Errorf("%s: navamsa %d, want %d", g.EN, g.Navamsa.ID, want)
		}
	}
	// Nepal's clock was 5:30 ahead of UTC until 1986.
	old := time.Date(1980, 6, 1, 12, 0, 0, 0, zone)
	if _, offset := old.Zone(); offset != 5*3600+1800 {
		t.Errorf("1980 offset %d", offset)
	}
}
