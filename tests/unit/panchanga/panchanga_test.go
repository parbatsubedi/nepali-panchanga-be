package panchanga_test

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/panchanga"
)

var npt = time.FixedZone("NPT", 5*3600+45*60)

var kathmandu = panchanga.Location{Latitude: 27.7172, Longitude: 85.3240, Zone: npt}

func newService(t *testing.T) *panchanga.Service {
	t.Helper()
	m, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	return panchanga.NewService(astronomy.NewService(m))
}

func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("%s: %d rows, %v", path, len(rows), err)
	}
	return rows[1:]
}

func num(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestBoundariesAgainstHorizons(t *testing.T) {
	var worst float64
	for _, r := range readCSV(t, "../../testdata/panchanga/horizons_boundaries.csv") {
		target, offset := num(t, r[2]), num(t, r[3])
		sun, moon := num(t, r[4]), num(t, r[5])
		got := map[string]float64{
			"tithi":     moon - sun,
			"nakshatra": moon - offset,
			"yoga":      sun + moon - 2*offset,
		}[r[0]]
		diff := math.Abs(math.Remainder(got-target, 360)) * 3600
		worst = math.Max(worst, diff)
		if diff > 20 {
			t.Errorf("%s at JDE %s: %.1f arcsec from boundary", r[0], r[1], diff)
		}
	}
	t.Logf("max boundary error %.2f arcsec", worst)
}

func TestRiseSetAgainstHorizons(t *testing.T) {
	s := newService(t)
	worst := map[string]float64{}
	for _, r := range readCSV(t, "../../testdata/panchanga/horizons_riseset.csv") {
		body, date, event := r[0], r[1], r[5]
		zone := time.FixedZone("local", int(num(t, r[4]))*60)
		loc := panchanga.Location{Latitude: num(t, r[2]), Longitude: num(t, r[3]), Zone: zone}
		day, err := time.ParseInLocation(time.DateOnly, date, zone)
		if err != nil {
			t.Fatal(err)
		}
		want, err := time.Parse(time.RFC3339, r[6])
		if err != nil {
			t.Fatal(err)
		}
		rise, set, err := s.RiseSet(day, day.AddDate(0, 0, 1), loc, body == "moon")
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]*time.Time{"rise": rise, "set": set}[event]
		if got == nil {
			t.Errorf("%s %s %s: no event", body, date, event)
			continue
		}
		// Horizons reports the first whole minute after the event.
		diff := math.Abs(got.Sub(want).Seconds() + 30)
		worst[body] = math.Max(worst[body], diff)
		limit := map[string]float64{"sun": 60, "moon": 120}[body]
		if diff > limit {
			t.Errorf("%s %s %s: got %s, want %s", body, date, event, got.UTC().Format("15:04:05"), want.Format("15:04"))
		}
	}
	t.Logf("max error from mid-minute, seconds: %v", worst)
}

// Every transition: just before, at, and just after each boundary.
func TestTransitions(t *testing.T) {
	for _, method := range []panchanga.Method{panchanga.Surya, panchanga.Drik} {
		t.Run(string(method), func(t *testing.T) { transitions(t, method) })
	}
}

func transitions(t *testing.T, method panchanga.Method) {
	s, err := newService(t).WithMethod(method)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		pick      func(panchanga.Elements) []panchanga.Element
		divisions int
		days      int
	}{
		"tithi":      {func(e panchanga.Elements) []panchanga.Element { return e.Tithi }, 30, 32},
		"karana":     {func(e panchanga.Elements) []panchanga.Element { return e.Karana }, 11, 32},
		"nakshatra":  {func(e panchanga.Elements) []panchanga.Element { return e.Nakshatra }, 27, 29},
		"pada":       {func(e panchanga.Elements) []panchanga.Element { return e.Pada }, 108, 29},
		"yoga":       {func(e panchanga.Elements) []panchanga.Element { return e.Yoga }, 27, 28},
		"moon rashi": {func(e panchanga.Elements) []panchanga.Element { return e.MoonRashi }, 12, 29},
		"sun rashi":  {func(e panchanga.Elements) []panchanga.Element { return e.SunRashi }, 12, 370},
	} {
		t.Run(name, func(t *testing.T) {
			// Surya tithi names carry drik times, checked in TestTithiTimesAreModern.
			if method == panchanga.Surya && name == "tithi" {
				t.Skip()
			}
			t.Parallel()
			all, err := s.Elements(ctx, start, start.AddDate(0, 0, c.days), npt)
			if err != nil {
				t.Fatal(err)
			}
			spans := c.pick(all)
			at := func(when time.Time) string {
				e, err := s.Elements(ctx, when, when, npt)
				if err != nil {
					t.Fatal(err)
				}
				return key(c.pick(e)[0])
			}
			seen := map[string]bool{}
			for i, sp := range spans {
				seen[key(sp)] = true
				if got := at(sp.Start); got != key(sp) {
					t.Errorf("at %s: %s, want %s", sp.Start, got, key(sp))
				}
				if got := at(sp.Start.Add(time.Second)); got != key(sp) {
					t.Errorf("after %s: %s, want %s", sp.Start, got, key(sp))
				}
				before := at(sp.Start.Add(-time.Second))
				if before == key(sp) || (i > 0 && before != key(spans[i-1])) {
					t.Errorf("before %s: %s", sp.Start, before)
				}
				if i > 0 && !sp.Start.Equal(spans[i-1].End) {
					t.Errorf("gap before %s", sp.Start)
				}
			}
			if len(seen) != c.divisions {
				t.Errorf("saw %d of %d divisions", len(seen), c.divisions)
			}
		})
	}
}

func key(e panchanga.Element) string { return fmt.Sprintf("%d/%d", e.ID, e.Number) }

// Names through one lunar month: 30 tithis, and the fixed and moving karanas.
func TestNames(t *testing.T) {
	s := newService(t)
	e, err := s.Elements(context.Background(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC), npt)
	if err != nil {
		t.Fatal(err)
	}
	wantTithi := map[int]string{1: "Pratipada", 15: "Purnima", 16: "Pratipada", 30: "Amavasya"}
	for _, el := range e.Tithi {
		if want, ok := wantTithi[el.ID]; ok && el.EN != want {
			t.Errorf("tithi %d = %s, want %s", el.ID, el.EN, want)
		}
	}
	// From Amavasya's second half: Naga, Kimstughna, then Bava.
	for i, el := range e.Karana {
		if el.EN == "Naga" && i+2 < len(e.Karana) {
			if a, b := e.Karana[i+1].EN, e.Karana[i+2].EN; a != "Kimstughna" || b != "Bava" {
				t.Errorf("after Naga: %s, %s", a, b)
			}
			return
		}
	}
	t.Error("no Naga karana found")
}

func TestDay(t *testing.T) {
	s, err := newService(t).WithMethod(panchanga.Drik)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// A whole year: udaya entries cover sunrise. Only drik promises this; surya
	// tithi names carry drik times (TestTithiTimesAreModern).
	for d := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() == 2026; d = d.AddDate(0, 0, 1) {
		day, err := s.Day(ctx, d, kathmandu)
		if err != nil {
			t.Fatalf("%s: %v", d, err)
		}
		list := day.Elements.Tithi
		if list[0].Start.After(day.Sunrise) || !list[0].End.After(day.Sunrise) || list[len(list)-1].End.Before(day.NextSunrise) {
			t.Fatalf("%s: tithi list does not cover sunrise to sunrise", day.Date)
		}
		if h := list[0].End.Sub(list[0].Start).Hours(); h < 19 || h > 27 {
			t.Errorf("%s: tithi lasts %.1f h", day.Date, h)
		}
	}
	if _, err := s.Day(ctx, time.Now(), panchanga.Location{Latitude: 80, Zone: npt}); !errors.Is(err, panchanga.ErrLocation) {
		t.Errorf("err = %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Day(cancelled, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), kathmandu); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
	// Range edges solve without error.
	for _, d := range []time.Time{time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2100, 12, 31, 0, 0, 0, 0, time.UTC)} {
		if _, err := s.Day(ctx, d, kathmandu); err != nil {
			t.Errorf("%s: %v", d, err)
		}
	}
}

// The vara changes at sunrise, not at midnight.
func TestVaraAtSunrise(t *testing.T) {
	s := newService(t)
	for hour, want := range map[int]string{3: "Somavara", 7: "Mangalavara"} {
		in, err := s.At(context.Background(), time.Date(2026, 4, 14, hour, 0, 0, 0, npt), kathmandu)
		if err != nil || in.Vara.EN != want {
			t.Errorf("%02d:00 vara = %s, %v; want %s", hour, in.Vara.EN, err, want)
		}
	}
}

func TestMethod(t *testing.T) {
	if _, err := newService(t).WithMethod("vedic"); !errors.Is(err, panchanga.ErrMethod) {
		t.Errorf("err = %v", err)
	}
}

// The default method names tithis traditionally and times them with drik.
func TestTithiTimesAreModern(t *testing.T) {
	surya := newService(t)
	drik, err := surya.WithMethod(panchanga.Drik)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	from, to := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)
	a, err := surya.Elements(ctx, from, to, npt)
	if err != nil {
		t.Fatal(err)
	}
	b, err := drik.Elements(ctx, from.AddDate(0, 0, -2), to.AddDate(0, 0, 2), npt)
	if err != nil {
		t.Fatal(err)
	}
	ends := map[time.Time]int{}
	for _, el := range b.Tithi {
		ends[el.End] = el.ID
	}
	for _, el := range a.Tithi {
		if ends[el.End] != el.ID {
			t.Errorf("tithi %d ends %s, not a drik end of it", el.ID, el.End)
		}
	}
}

// The default method shows the nakshatra, its pada, the Moon's rashi, yoga and
// karana where they are in the sky; only the names that fix the calendar and a
// birth chart stay traditional.
func TestShownMoonElementsAreModern(t *testing.T) {
	surya := newService(t)
	drik, err := surya.WithMethod(panchanga.Drik)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	at := time.Date(2027, 1, 1, 6, 55, 0, 0, npt)
	shown, err := surya.Elements(ctx, at, at, npt)
	if err != nil {
		t.Fatal(err)
	}
	if err := surya.Shown(ctx, &shown, at, at, npt); err != nil {
		t.Fatal(err)
	}
	modern, err := drik.Elements(ctx, at, at, npt)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name      string
		got, want []panchanga.Element
	}{
		{"nakshatra", shown.Nakshatra, modern.Nakshatra},
		{"pada", shown.Pada, modern.Pada},
		{"yoga", shown.Yoga, modern.Yoga},
		{"karana", shown.Karana, modern.Karana},
		{"moon rashi", shown.MoonRashi, modern.MoonRashi},
	} {
		if c.got[0].ID != c.want[0].ID || !c.got[0].End.Equal(c.want[0].End) {
			t.Errorf("%s: %s ending %v, want %s ending %v", c.name, c.got[0].EN, c.got[0].End, c.want[0].EN, c.want[0].End)
		}
	}
	old, _, err := surya.Traditional(ctx, at, npt)
	if err != nil {
		t.Fatal(err)
	}
	if old.Nakshatra[0].End.Equal(modern.Nakshatra[0].End) {
		t.Error("the birth chart's nakshatra is no longer traditional")
	}
}

// The day's Sun and Moon are those its shown nakshatra is reckoned from.
func TestShownDayMoonAgreesWithItsNakshatra(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	for i := range 30 {
		day, err := s.Day(ctx, time.Date(2026, 12, 1+i, 0, 0, 0, 0, npt), kathmandu)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.ShownDay(ctx, &day); err != nil {
			t.Fatal(err)
		}
		moon, shown := day.Grahas[1], day.Elements.Nakshatra[0]
		if moon.Nakshatra.EN != shown.EN && shown.End.Sub(day.Sunrise).Abs() > time.Minute {
			t.Errorf("%s: graha Moon in %s, nakshatra shown %s", day.Date, moon.Nakshatra.EN, shown.EN)
		}
	}
}
