package graha_test

import (
	"encoding/csv"
	"math"
	"os"
	"strconv"
	"testing"

	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/astronomy/vsop87"
)

// Apparent longitudes against JPL Horizons.
func TestPlanetsAgainstHorizons(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("../../testdata/graha/horizons_planets.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	planets := map[string]vsop87.Planet{
		"199": vsop87.Mercury, "299": vsop87.Venus, "499": vsop87.Mars, "599": vsop87.Jupiter, "699": vsop87.Saturn,
	}
	worst := map[string]float64{}
	for _, row := range rows[1:] {
		jde, err1 := strconv.ParseFloat(row[1], 64)
		want, err2 := strconv.ParseFloat(row[2], 64)
		planet, ok := planets[row[0]]
		if err1 != nil || err2 != nil || !ok {
			t.Fatalf("bad row %v", row)
		}
		got := vsop87.Longitude(planet, jde) + eph.Nutation(jde)
		worst[row[0]] = max(worst[row[0]], math.Abs(math.Remainder(got-want, 360))*3600)
	}
	if len(rows) != 101 {
		t.Fatalf("%d rows", len(rows))
	}
	for body, arcsec := range worst {
		t.Logf("%s: worst %.2f arcsec", body, arcsec)
		if arcsec > 30 {
			t.Errorf("%s differs by %.1f arcsec", body, arcsec)
		}
	}
}
