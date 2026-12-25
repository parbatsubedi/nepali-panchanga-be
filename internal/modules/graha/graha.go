// Package graha places the grahas and the lagna in the sidereal zodiac, by
// modern astronomy. The five planets (Mars to Saturn) are not calculated yet.
package graha

import (
	"math"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/nakshatra"
	"nepali-panchanga-be/internal/modules/rashi"
)

// Point is a sidereal longitude with the divisions it falls in.
type Point struct {
	Longitude float64      `json:"sidereal_longitude"`
	Rashi     element.Name `json:"rashi"`
	Degree    float64      `json:"degree_in_rashi"`
	Nakshatra element.Name `json:"nakshatra"`
	Pada      int          `json:"pada"`
}

// Graha is one graha. Retrograde grahas move backwards through the zodiac.
type Graha struct {
	element.Name
	Point
	Retrograde bool `json:"retrograde"`
}

// Rahu is the mean node, so it and Ketu always move backwards.
var names = []element.Pair{{"Surya", "सूर्य"}, {"Chandra", "चन्द्र"}, {"Rahu", "राहु"}, {"Ketu", "केतु"}}

func point(longitude float64) Point {
	l := astronomy.Normalize(math.Round(longitude*1e6) / 1e6)
	long := element.Longitudes{Moon: l}
	sign := rashi.Moon.Label(int(l / 30))
	star := nakshatra.Kind.Label(int(l / nakshatra.Kind.Degrees))
	return Point{
		Longitude: l,
		Rashi:     sign.Name,
		Degree:    math.Round(math.Mod(l, 30)*1e6) / 1e6,
		Nakshatra: star.Name,
		Pada:      int(nakshatra.Pada.Angle(long)/nakshatra.Pada.Degrees)%4 + 1,
	}
}

// MeanNode is the mean longitude of the Moon's ascending node, referred to the
// mean equinox of date: IERS Conventions (2010), Eq. 5.43, argument Omega.
func MeanNode(jdTT float64) float64 {
	t := (jdTT - 2451545.0) / 36525
	arcseconds := t * (-6962890.5431 + t*(7.4722+t*(0.007702-t*0.00005939)))
	return astronomy.Normalize(125.04455501 + arcseconds/3600)
}

// Positions returns the grahas for calculated Sun and Moon degrees.
func Positions(p astronomy.Positions) []Graha {
	rahu := MeanNode(p.JulianTT) - p.Ayanamsa
	out := make([]Graha, len(names))
	for i, longitude := range []float64{p.Sun.Sidereal, p.Moon.Sidereal, rahu, rahu + 180} {
		out[i] = Graha{Name: element.Named(names, i+1), Point: point(longitude), Retrograde: i >= 2}
	}
	return out
}
