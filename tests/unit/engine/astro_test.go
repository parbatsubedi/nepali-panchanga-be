package engine_test

import (
	"encoding/csv"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/soniakeys/meeus/v3/nutation"

	"nepali-panchanga-be/internal/engine/astro"
)

// Obliquity and sidereal time against JPL Horizons. The nutation is an input,
// taken from the current library until ours exists.
func TestEarthOrientationAgainstHorizons(t *testing.T) {
	f, err := os.Open("../../testdata/engine/horizons_earth.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	const rad = math.Pi / 180
	for _, row := range rows[1:] {
		v := make([]float64, len(row))
		for i, s := range row {
			if v[i], err = strconv.ParseFloat(s, 64); err != nil {
				t.Fatal(err)
			}
		}
		ut, dec, hours, tt, lon, lat := v[0], v[2], v[3], v[0]+v[4]/86400, v[5], v[6]
		dpsi, deps := nutation.Nutation(tt)
		obliquity := astro.MeanObliquity(tt) + deps.Deg()

		// Horizons' obliquity follows from one point in both frames:
		// sin dec = sin lat cos e + cos lat sin e sin lon.
		a := math.Sin(lat * rad)
		b := math.Cos(lat*rad) * math.Sin(lon*rad)
		want := (math.Asin(math.Sin(dec*rad)/math.Copysign(math.Hypot(a, b), b)) - math.Atan(a/b)) / rad
		if d := (obliquity - want) * 3600; math.Abs(d) > 0.5 {
			t.Errorf("jd %.2f: obliquity differs by %.3f″", ut, d)
		} else {
			t.Logf("jd %.2f: obliquity %+.3f″", ut, d)
		}

		if ut >= 2437665.5 { // 1962: Horizons' UT becomes UTC
			continue
		}
		got := astro.ApparentSiderealTime(ut, tt, dpsi.Deg(), obliquity)
		if d := math.Remainder(got-hours*15, 360) * 3600; math.Abs(d) > 1 {
			t.Errorf("jd %.2f: sidereal time differs by %.3f″", ut, d)
		} else {
			t.Logf("jd %.2f: sidereal time %+.3f″", ut, d)
		}
	}
}
