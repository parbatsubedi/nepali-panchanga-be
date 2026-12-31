package kundali_test

import (
	"context"
	"math"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/kundali"
	"nepali-panchanga-be/internal/modules/panchanga"
	"nepali-panchanga-be/internal/modules/patro"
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

// The chart's Sun and Moon are the ones the panchanga and dashas are worked
// from, so the pada agrees with the elapsed part of the nakshatra.
func TestCastSunAndMoonFollowSuryaSiddhanta(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	s := panchanga.NewService(astronomy.NewService(eph))
	k, err := kundali.Cast(context.Background(), s, time.Date(2000, 4, 7, 23, 56, 0, 0, zone),
		panchanga.Location{Latitude: 27.7775, Longitude: 85.3629, Zone: zone})
	if err != nil {
		t.Fatal(err)
	}
	_, sky, err := s.Traditional(context.Background(), k.Birth, zone)
	if err != nil {
		t.Fatal(err)
	}
	sun, moon := k.Grahas[0], k.Grahas[1]
	if math.Abs(sun.Longitude-sky.Sun) > 1e-5 || math.Abs(moon.Longitude-sky.Moon) > 1e-5 {
		t.Errorf("Sun %v and Moon %v, want %v and %v", sun.Longitude, moon.Longitude, sky.Sun, sky.Moon)
	}
	elapsed := float64(k.Bhukta.Ghadi*60+k.Bhukta.Pala) / float64(k.Bhabhoga.Ghadi*60+k.Bhabhoga.Pala)
	if moon.Nakshatra.EN != "Krittika" || moon.Pada != int(elapsed*4)+1 || moon.Pada != 2 {
		t.Errorf("%s pada %d with %.2f of it elapsed", moon.Nakshatra.EN, moon.Pada, elapsed)
	}
}

// The Shaka year starts with lunar Chaitra, ahead of 1 Baisakh.
func TestShakaTurnsAtLunarChaitra(t *testing.T) {
	chaitra, falgun := panchanga.LunarMonth{}, panchanga.LunarMonth{}
	chaitra.ID, falgun.ID = 1, 12
	ad := time.Date(2000, 4, 7, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		bs    calendar.Date
		month panchanga.LunarMonth
		want  int
	}{
		{calendar.Date{Year: 2056, Month: 12, Day: 25}, chaitra, 1922},
		{calendar.Date{Year: 2056, Month: 12, Day: 1}, falgun, 1921},
		{calendar.Date{Year: 2057, Month: 1, Day: 10}, chaitra, 1922},
	} {
		if got := patro.ErasOf(c.bs, ad, c.month).Shaka; got != c.want {
			t.Errorf("%v in lunar month %d: Shaka %d, want %d", c.bs, c.month.ID, got, c.want)
		}
	}
}
