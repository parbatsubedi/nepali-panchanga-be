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

func TestAnalyse(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	s := panchanga.NewService(astronomy.NewService(eph))
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	birth := time.Date(2000, 4, 7, 23, 56, 0, 0, zone)
	k, err := kundali.Cast(context.Background(), s, birth, panchanga.Location{Latitude: 27.7, Longitude: 85.32, Zone: zone})
	if err != nil {
		t.Fatal(err)
	}
	now := birth.AddDate(20, 0, 0)
	a := k.Analyse(kundali.Calendar{Now: now, BS: func(time.Time) string { return "x" }, YearStart: time.Thursday, MonthStart: time.Tuesday})

	// Every ashtakavarga has a fixed number of points whatever the chart.
	want := [7]int{48, 49, 39, 54, 56, 52, 39}
	for g, signs := range a.Ashtakavarga.Grahas {
		sum := 0
		for _, n := range signs {
			sum += n
		}
		if sum != want[g] {
			t.Errorf("graha %d has %d points, want %d", g, sum, want[g])
		}
	}
	// The karakas follow the degrees in the sign, furthest first.
	ranks := map[string]int{"Atmakaraka": 0, "Amatyakaraka": 1, "Bhratrikaraka": 2, "Matrikaraka": 3,
		"Putrakaraka": 4, "Jnatikaraka": 5, "Darakaraka": 6}
	var degrees [7]float64
	for i := range degrees {
		degrees[ranks[a.Grahas[i].Karaka.EN]] = k.Grahas[i].Degree
	}
	for i := 1; i < len(degrees); i++ {
		if degrees[i] > degrees[i-1] {
			t.Errorf("karakas out of order: %v", degrees)
		}
	}
	// Surya in Meena is with a friend; Shukra there is exalted and Shani in Mesha debilitated.
	for g, dignity := range map[int]string{5: "Exalted", 6: "Debilitated"} {
		if got := a.Grahas[g].Dignity.EN; got != dignity {
			t.Errorf("graha %d is %s, want %s", g, got, dignity)
		}
	}
	if len(a.Vargas) != 16 || len(a.Bhava) != 9 {
		t.Fatalf("%d vargas, %d bhavas", len(a.Vargas), len(a.Bhava))
	}
	for i, g := range k.Grahas {
		if a.Vargas[0].Signs[i+1].ID != g.Rashi.ID || a.Vargas[5].Signs[i+1].ID != g.Navamsa.ID {
			t.Errorf("%s: rashi or navamsa differs from the chart", g.EN)
		}
	}
	for g, b := range a.Strength.Grahas {
		sum := b.Sthana + b.Dig + b.Kala + b.Cheshta + b.Naisargika + b.Drik
		if math.Abs(sum-b.Total) > 0.1 || b.Dig < 0 || b.Dig > 60 || b.Cheshta < 0 || b.Cheshta > 60 || b.Total < 150 || b.Total > 800 {
			t.Errorf("graha %d strength %+v", g, b)
		}
	}
	// Not deducted, the first period runs its full years from the birth.
	cut, uncut := k.Dashas[0], k.DashasUncut[0]
	if !uncut.Start.Equal(k.Birth) || !uncut.End.After(cut.End) || cut.EN != uncut.EN {
		t.Errorf("uncut %+v, cut %+v", uncut.Period, cut.Period)
	}
	running := 0
	for _, d := range k.Dashas {
		if d.Current {
			running++
			if d.StartAge > 20 || d.EndAge < 20 || d.StartBS == "" {
				t.Errorf("running period %+v", d.Period)
			}
		}
	}
	if running != 1 {
		t.Errorf("%d running periods", running)
	}
}
