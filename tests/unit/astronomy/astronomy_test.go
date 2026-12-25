package astronomy_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/meeus"
)

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %f, want %f ± %f", what, got, want, tol)
	}
}

func TestNormalize(t *testing.T) {
	for in, want := range map[float64]float64{0: 0, 360: 0, -1: 359, 725: 5, -1e-15: 0} {
		near(t, "Normalize", astronomy.Normalize(in), want, 1e-9)
	}
}

func TestTimeScales(t *testing.T) {
	near(t, "J2000", astronomy.JulianDay(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)), 2451545, 1e-9)
	// Observed values: 1900 -2.7 s, 1950 29.1 s, 2000 63.8 s.
	for year, want := range map[float64]float64{1900: -2.7, 1950: 29.1, 2000: 63.8} {
		near(t, "DeltaT", astronomy.DeltaT(year), want, 0.2)
	}
}

func TestLahiri(t *testing.T) {
	// Published Lahiri value at J2000 is 23°51'25".
	near(t, "ayanamsa", astronomy.MeanLahiri(2451545), 23.857092, 0.0003)
}

func TestPositions(t *testing.T) {
	e, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	s := astronomy.NewService(e)

	// Mesha sankranti 2026 falls on 14 April: the sidereal Sun crosses 0°.
	before, err := s.Positions(time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	after, err := s.Positions(time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if before.Sun.Sidereal < 358 || after.Sun.Sidereal > 2 {
		t.Errorf("sidereal Sun %f then %f, want a crossing of 0°", before.Sun.Sidereal, after.Sun.Sidereal)
	}

	for _, year := range []int{1899, 2101} {
		if _, err := s.Positions(time.Date(year, 6, 1, 0, 0, 0, 0, time.UTC)); !errors.Is(err, astronomy.ErrOutOfRange) {
			t.Errorf("year %d: err = %v, want ErrOutOfRange", year, err)
		}
	}
}
