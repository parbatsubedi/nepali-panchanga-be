package kundali_test

import (
	"context"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/kundali"
	"nepali-panchanga-be/internal/modules/panchanga"
)

// On the evening of 4 March 1998 the modern Moon is in Rohini but the Surya
// Siddhanta one is still in Krittika, so the dashas start from the Sun.
func TestCastDashaFollowsSuryaSiddhanta(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	k, err := kundali.Cast(context.Background(), panchanga.NewService(astronomy.NewService(eph)),
		time.Date(1998, 3, 4, 20, 48, 0, 0, zone),
		panchanga.Location{Latitude: 27.7172, Longitude: 85.324, Zone: zone})
	if err != nil {
		t.Fatal(err)
	}
	if got := k.Panchanga.Nakshatra[0].EN; got != "Krittika" || k.Dashas[0].EN != "Surya" ||
		k.Tribhagi[0].EN != "Surya" {
		t.Errorf("nakshatra %s, dashas from %s and %s", got, k.Dashas[0].EN, k.Tribhagi[0].EN)
	}
}
