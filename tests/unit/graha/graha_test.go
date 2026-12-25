package graha_test

import (
	"context"
	"math"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/graha"
	"nepali-panchanga-be/internal/modules/panchanga"
)

func apart(a, b float64) float64 { return math.Abs(math.Remainder(a-b, 360)) }

// The ascendant must lie on the horizon, in the east.
func TestAscendantIsOnTheEasternHorizon(t *testing.T) {
	const rad, e = math.Pi / 180, 23.44
	for _, lat := range []float64{-60, -27.7, 0, 27.7, 60} {
		for st := 0.0; st < 360; st += 7 {
			l := graha.Ascendant(st, e, lat) * rad
			ra := math.Atan2(math.Sin(l)*math.Cos(e*rad), math.Cos(l))
			dec := math.Asin(math.Sin(l) * math.Sin(e*rad))
			h := st*rad - ra
			altitude := math.Sin(lat*rad)*math.Sin(dec) + math.Cos(lat*rad)*math.Cos(dec)*math.Cos(h)
			if math.Abs(altitude) > 1e-9 || math.Sin(h) >= 0 {
				t.Fatalf("lat %v st %v: altitude %v, hour angle sine %v", lat, st, altitude, math.Sin(h))
			}
		}
	}
}

// At sunrise the lagna is the Sun's own place, within the degree or so that
// refraction and the Sun's radius make. Ketu is opposite Rahu.
func TestDay(t *testing.T) {
	eph, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	s := panchanga.NewService(astronomy.NewService(eph))
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		t.Fatal(err)
	}
	loc := panchanga.Location{Latitude: 27.7172, Longitude: 85.324, Zone: zone}
	for month := time.January; month <= time.December; month++ {
		day, err := s.Day(context.Background(), time.Date(2026, month, 15, 0, 0, 0, 0, time.UTC), loc)
		if err != nil {
			t.Fatal(err)
		}
		sky, err := s.Grahas(day.Sunrise, loc)
		if err != nil {
			t.Fatal(err)
		}
		sun, rahu, ketu := sky.Grahas[0], sky.Grahas[7], sky.Grahas[8]
		if d := apart(sky.Lagna.Longitude, sun.Longitude); d > 1.5 {
			t.Errorf("%s: lagna %v from the Sun", day.Date, d)
		}
		if d := apart(rahu.Longitude, ketu.Longitude); math.Abs(d-180) > 1e-5 {
			t.Errorf("%s: Rahu and Ketu %v apart", day.Date, d)
		}
		tl := day.TithiTimeline
		if tl[0].Start.After(day.Sunrise) || tl[len(tl)-1].End.Before(day.NextSunrise) {
			t.Errorf("%s: timeline does not cover the day", day.Date)
		}
		for i := 1; i < len(tl); i++ {
			if !tl[i].Start.Equal(tl[i-1].End) {
				t.Errorf("%s: gap in the timeline", day.Date)
			}
		}
	}
}

// The node goes once round, backwards, in 18.6 years.
func TestMeanNodePeriod(t *testing.T) {
	const jd = 2451545.0
	if d := apart(graha.MeanNode(jd+6798.38), graha.MeanNode(jd)); d > 0.05 {
		t.Errorf("after one period the node is %v off", d)
	}
	if math.Remainder(graha.MeanNode(jd+1)-graha.MeanNode(jd), 360) >= 0 {
		t.Error("node does not move backwards")
	}
}
