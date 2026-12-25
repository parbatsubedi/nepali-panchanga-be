package panchanga_test

import (
	"context"
	"encoding/csv"
	"math"
	"os"
	"strconv"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/panchanga"
)

// Where our tithi ends, JPL Horizons must put Moon minus Sun on a multiple of
// 12°. 15″ is about half a minute of tithi time.
func TestTithiEndsAgainstHorizons(t *testing.T) {
	f, err := os.Open("../../testdata/panchanga/horizons_tithi.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) < 100 {
		t.Fatal(len(rows), err)
	}
	e, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	a := astronomy.NewService(e)
	var worst float64
	for _, row := range rows[1:] {
		jde, err1 := strconv.ParseFloat(row[0], 64)
		id, err2 := strconv.Atoi(row[1])
		want, err3 := strconv.ParseFloat(row[2], 64)
		if err1 != nil || err2 != nil || err3 != nil {
			t.Fatal(row)
		}
		p := a.AtJDE(jde)
		ours := p.Moon.Tropical - p.Sun.Tropical
		for name, got := range map[string]float64{"our longitudes": ours, "boundary": float64(id) * 12} {
			d := math.Abs(math.Remainder(got-want, 360)) * 3600
			worst = math.Max(worst, d)
			if d > 15 {
				t.Errorf("jde %s: %s differ from Horizons by %.1f″", row[0], name, d)
			}
		}
	}
	t.Logf("worst %.2f″", worst)
}

// In windows across the range, every tithi follows the one before without a gap
// and lasts a possible length. All of 1975-2099 passed on 2026-12-25 (46382
// tithis); that takes two minutes, so only windows run here.
func TestEveryTithiIsContinuous(t *testing.T) {
	s, err := newService(t).WithMethod(panchanga.Drik)
	if err != nil {
		t.Fatal(err)
	}
	shortest, longest := 48.0, 0.0
	for _, year := range []int{1975, 2026, 2099} {
		list, err := s.Elements(context.Background(), time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC), time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		for i, el := range list.Tithi {
			h := el.End.Sub(el.Start).Hours()
			shortest, longest = math.Min(shortest, h), math.Max(longest, h)
			if i == 0 {
				continue
			}
			if prev := list.Tithi[i-1]; !el.Start.Equal(prev.End) || el.ID != prev.ID%30+1 {
				t.Fatalf("after tithi %d ending %s: tithi %d starting %s", prev.ID, prev.End, el.ID, el.Start)
			}
		}
	}
	if shortest < 19.5 || longest > 27 {
		t.Errorf("tithi lengths %.2f to %.2f h", shortest, longest)
	}
	t.Logf("%.2f to %.2f hours", shortest, longest)
}
