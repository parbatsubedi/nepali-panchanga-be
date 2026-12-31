package kundali_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/kundali"
	"nepali-panchanga-be/internal/modules/kundali/reading"
	"nepali-panchanga-be/internal/modules/panchanga"
)

func TestReading(t *testing.T) {
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	svc := panchanga.NewService(astronomy.NewService(eph))
	loc := panchanga.Location{Latitude: 27.7172, Longitude: 85.324, Zone: zone}
	birth := time.Date(1995, 5, 15, 10, 30, 0, 0, zone)
	chart, err := kundali.Cast(t.Context(), svc, birth, loc)
	if err != nil {
		t.Fatal(err)
	}
	analysis := chart.Analyse(kundali.Calendar{Now: time.Date(2026, 1, 1, 0, 0, 0, 0, zone), BS: func(time.Time) string { return "" }})
	out := reading.Of(chart, analysis, chart.Grahas)

	if len(out.Topics) != 8 {
		t.Fatalf("topics: %d", len(out.Topics))
	}
	questions := 0
	for _, topic := range out.Topics {
		for _, answer := range topic.Answers {
			questions++
			if answer.Question == "" || answer.Answer == "" {
				t.Errorf("house %d has a blank entry", topic.House)
			}
		}
	}
	if questions != 56 {
		t.Errorf("questions: %d", questions)
	}
	if len(out.Dasha) != 2 {
		t.Errorf("running dasha and antardasha: %d", len(out.Dasha))
	}
	if len(out.Gochar) != 9 || len(out.Doshas) != 4 {
		t.Fatalf("gochar %d, doshas %d", len(out.Gochar), len(out.Doshas))
	}
	if len(out.Mahadashas) != 9 {
		t.Errorf("mahadashas: %d", len(out.Mahadashas))
	}
	for _, list := range []string{out.Shubha.Colours, out.Ashubha.Colours} {
		colours := strings.Split(list, ", ")
		slices.Sort(colours)
		if len(slices.Compact(colours)) != len(strings.Split(list, ", ")) {
			t.Errorf("a colour is named twice: %s", list)
		}
	}
	// Eight entries, the last the moon sign to avoid.
	if len(out.Ghat) != 8 || out.Ghat[7].Label != "घात चन्द्र" {
		t.Errorf("ghat chakra: %+v", out.Ghat)
	}
	// Against its own birth chart the Moon stands in the first house, which is
	// favourable, and Shani's place decides sade sati.
	if moon := out.Gochar[1]; moon.House != 1 || !moon.Favourable {
		t.Errorf("moon transit: %+v", moon)
	}
	shani := out.Gochar[6].House
	if got := out.Doshas[2].Present; got != (shani == 12 || shani <= 2) {
		t.Errorf("sade sati %v with shani in %d", got, shani)
	}
}
