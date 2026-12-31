package kundali_test

import (
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/kundali"
	"nepali-panchanga-be/internal/modules/panchanga"
)

// A day runs through all twelve signs, each in nine navamsas, without a gap.
func TestLagnas(t *testing.T) {
	ephemeris, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	sunrise := time.Date(2026, 12, 31, 6, 54, 0, 0, zone)
	spans, err := kundali.Lagnas(panchanga.NewService(astronomy.NewService(ephemeris)), sunrise, sunrise.Add(24*time.Hour),
		panchanga.Location{Latitude: 27.7172, Longitude: 85.324, Zone: zone})
	if err != nil {
		t.Fatal(err)
	}
	signs := map[int]bool{}
	for i, span := range spans {
		signs[span.Lagna.ID] = true
		if !span.End.After(span.Start) || i > 0 && !span.Start.Equal(spans[i-1].End) {
			t.Errorf("span %d: %+v", i, span)
		}
	}
	if len(signs) != 12 || len(spans) < 108 || len(spans) > 110 || spans[0].Ishta.Ghadi != 0 {
		t.Errorf("%d signs, %d spans", len(signs), len(spans))
	}
}
