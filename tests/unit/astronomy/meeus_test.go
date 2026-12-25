package astronomy_test

import (
	"encoding/csv"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/meeus"
)

func TestAgainstHorizons(t *testing.T) {
	e, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []struct {
		name string
		calc func(float64) astronomy.Position
	}{{"sun", e.Sun}, {"moon", e.Moon}} {
		t.Run(body.name, func(t *testing.T) {
			f, err := os.Open("../../testdata/astronomy/horizons_" + body.name + ".csv")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			rows, err := csv.NewReader(f).ReadAll()
			if err != nil || len(rows) < 20 {
				t.Fatalf("fixtures: %d rows, %v", len(rows), err)
			}
			var maxLon, maxLat float64
			for _, row := range rows[1:] {
				var v [3]float64
				for i := range v {
					if v[i], err = strconv.ParseFloat(row[i], 64); err != nil {
						t.Fatal(err)
					}
				}
				p := body.calc(v[0])
				dLon := math.Abs(math.Remainder(p.Longitude-v[1], 360)) * 3600
				dLat := math.Abs(p.Latitude-v[2]) * 3600
				maxLon, maxLat = math.Max(maxLon, dLon), math.Max(maxLat, dLat)
				if dLon > 15 {
					t.Errorf("JDE %.3f: longitude off by %.1f arcsec", v[0], dLon)
				}
				if dLat > 15 {
					t.Errorf("JDE %.3f: latitude off by %.1f arcsec", v[0], dLat)
				}
			}
			t.Logf("max error: longitude %.2f, latitude %.2f arcsec", maxLon, maxLat)
		})
	}
}
