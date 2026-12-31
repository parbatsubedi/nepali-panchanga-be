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

// A birth before sunrise belongs to the day that began the sunrise before.
func TestIshtaKaal(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	s := panchanga.NewService(astronomy.NewService(eph))
	zone := time.FixedZone("NPT", 5*3600+45*60)
	loc := panchanga.Location{Latitude: 27.7172, Longitude: 85.324, Zone: zone}
	for _, hour := range []int{2, 14} {
		birth := time.Date(2000, 4, 7, hour, 30, 0, 0, zone)
		k, err := kundali.Cast(context.Background(), s, birth, loc)
		if err != nil {
			t.Fatal(err)
		}
		since := birth.Sub(k.Sunrise)
		got := time.Duration(k.Ishta.Ghadi*60+k.Ishta.Pala) * 24 * time.Second
		if since < 0 || since >= 25*time.Hour || (since-got).Abs() >= 24*time.Second {
			t.Errorf("%v: sunrise %v, ishta %+v", birth, k.Sunrise, k.Ishta)
		}
		if wantDay := map[int]int{2: 6, 14: 7}[hour]; k.Sunrise.Day() != wantDay {
			t.Errorf("%v: sunrise on day %d", birth, k.Sunrise.Day())
		}
	}
}

// The nakshatra's elapsed part matches how far the Moon is through it, and its
// whole length is between about 52 and 68 ghadi.
func TestNakshatraGhadi(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	s := panchanga.NewService(astronomy.NewService(eph))
	zone := time.FixedZone("NPT", 5*3600+45*60)
	loc := panchanga.Location{Latitude: 27.7172, Longitude: 85.324, Zone: zone}
	k, err := kundali.Cast(context.Background(), s, time.Date(2000, 4, 7, 14, 30, 0, 0, zone), loc)
	if err != nil {
		t.Fatal(err)
	}
	palas := func(g kundali.GhadiPala) float64 { return float64(g.Ghadi*60 + g.Pala) }
	_, sky, err := s.Traditional(context.Background(), k.Birth, zone)
	if err != nil {
		t.Fatal(err)
	}
	through := math.Mod(sky.Moon, 360.0/27) / (360.0 / 27)
	if got := palas(k.Bhukta) / palas(k.Bhabhoga); math.Abs(got-through) > 0.02 {
		t.Errorf("bhukta/bhabhoga %v, Moon %v through", got, through)
	}
	if g := k.Bhabhoga.Ghadi; g < 52 || g > 68 {
		t.Errorf("bhabhoga %d ghadi", g)
	}
}

// Names of known years, the first two as written on published chinas.
func TestSamvatsara(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	s := panchanga.NewService(astronomy.NewService(eph))
	zone := time.FixedZone("NPT", 5*3600+45*60)
	loc := panchanga.Location{Latitude: 27.7172, Longitude: 85.324, Zone: zone}
	for date, want := range map[string]string{
		"2000-04-10": "विजय", "2011-04-22": "क्रोधी", "2022-05-01": "नल", "2023-05-01": "पिङ्गल",
		"2024-05-01": "कालयुक्त", "2025-05-01": "सिद्धार्थी", "2026-05-01": "रौद्र", "2027-02-01": "रौद्र",
	} {
		at, _ := time.ParseInLocation(time.DateOnly, date, zone)
		k, err := kundali.Cast(context.Background(), s, at, loc)
		if err != nil {
			t.Fatal(err)
		}
		if k.Samvatsara.NE != want {
			t.Errorf("%s: %s, want %s", date, k.Samvatsara.NE, want)
		}
	}
}

// Yogini and Tribhagi run without gaps and keep what is left of the first.
func TestOtherDashas(t *testing.T) {
	birth := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	years := func(p kundali.Period) float64 { return p.End.Sub(p.Start).Hours() / 24 / 365.25 }
	// Ashwini (1): 1 + 3 = 4, Bhramari, of four years. Half of it is left.
	y := kundali.Yogini(0.5, birth)
	if y[0].EN != "Bhramari" || math.Abs(years(y[0].Period)-2) > 1e-6 || y[1].EN != "Bhadrika" {
		t.Errorf("yogini %s %v then %s", y[0].EN, years(y[0].Period), y[1].EN)
	}
	// Krittika (3): Sun, two thirds of six years. The fourth period, Rahu, then
	// runs from 15 years 4 months to 27 years 4 months, and a round is 80 years.
	tr := kundali.Tribhagi(2, birth)
	if tr[0].EN != "Surya" || math.Abs(years(tr[0].Period)-4) > 1e-6 {
		t.Errorf("tribhagi %s %v", tr[0].EN, years(tr[0].Period))
	}
	age := func(at time.Time) float64 { return at.Sub(birth).Hours() / 24 / 365.25 }
	if tr[3].EN != "Rahu" || math.Abs(age(tr[3].Start)-15-1.0/3) > 1e-6 || math.Abs(age(tr[3].End)-27-1.0/3) > 1e-6 {
		t.Errorf("tribhagi %s from %v to %v", tr[3].EN, age(tr[3].Start), age(tr[3].End))
	}
	if len(tr) != 18 || math.Abs(age(tr[8].End)-80) > 1e-6 {
		t.Errorf("tribhagi of %d periods, first round ends at %v", len(tr), age(tr[8].End))
	}
	for _, list := range [][]kundali.Dasha{y, tr} {
		for i := 1; i < len(list); i++ {
			if !list[i].Start.Equal(list[i-1].End) {
				t.Errorf("gap before %s", list[i].EN)
			}
		}
	}
}

// Tribhagi and Yogini periods are divided among their own lords as Vimshottari
// is, each starting with the period's own lord and filling it.
func TestTribhagiAndYoginiAntardashas(t *testing.T) {
	birth := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	years := func(p kundali.Period) float64 { return p.End.Sub(p.Start).Hours() / 24 / 365.25 }
	for name, c := range map[string]struct {
		dashas []kundali.Dasha
		parts  int
		first  float64 // years of the first antardasha of the second period
	}{
		// Surya's 4 of 80 years follows Shukra: 4 × 4 / 80.
		"tribhagi": {kundali.Tribhagi(1, birth), 9, 4 * 4.0 / 80},
		// Pingala's 2 of 36 years follows Mangala at Ardra: 2 × 2 / 36.
		"yogini": {kundali.Yogini(5, birth), 8, 0},
	} {
		for i, d := range c.dashas {
			if i > 0 && (len(d.Antar) != c.parts || d.Antar[0].EN != d.EN) {
				t.Errorf("%s: %s has %d antardashas from %s", name, d.EN, len(d.Antar), d.Antar[0].EN)
			}
			if d.Antar[0].Start != d.Start || d.Antar[len(d.Antar)-1].End.Sub(d.End).Abs() > time.Second {
				t.Errorf("%s: antardashas do not fill %s", name, d.EN)
			}
		}
		second := c.dashas[1]
		want := c.first
		if name == "yogini" {
			length := years(second.Period)
			want = length * length / 36
		}
		if got := years(second.Antar[0]); math.Abs(got-want) > 1e-6 {
			t.Errorf("%s: first antardasha of %s lasts %v years, want %v", name, second.EN, got, want)
		}
	}
}
