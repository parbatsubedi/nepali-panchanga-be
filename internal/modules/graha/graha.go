// Package graha places the nine grahas and the lagna in the sidereal zodiac, by
// modern astronomy.
package graha

import (
	"math"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/vsop87"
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
	Speed      float64 `json:"speed"` // degrees a day
	Retrograde bool    `json:"retrograde"`
}

var names = []element.Pair{
	{"Surya", "सूर्य"}, {"Chandra", "चन्द्र"}, {"Mangala", "मंगल"}, {"Budha", "बुध"}, {"Guru", "बृहस्पति"},
	{"Shukra", "शुक्र"}, {"Shani", "शनि"}, {"Rahu", "राहु"}, {"Ketu", "केतु"},
}

var planets = []vsop87.Planet{vsop87.Mars, vsop87.Mercury, vsop87.Jupiter, vsop87.Venus, vsop87.Saturn}

// At places a sidereal longitude in its divisions.
func At(longitude float64) Point {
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

// longitudes are sidereal, in the order of names. Rahu is the mean node.
func longitudes(p astronomy.Positions) []float64 {
	out := []float64{p.Sun.Sidereal, p.Moon.Sidereal}
	for _, planet := range planets {
		out = append(out, vsop87.Longitude(planet, p.JulianTT)-p.Ayanamsa)
	}
	rahu := MeanNode(p.JulianTT) - p.Ayanamsa
	return append(out, rahu, rahu+180)
}

// Positions returns the grahas at a Julian day in Terrestrial Time. at gives the
// Sun and Moon; speed is the change over the day centred on the instant.
func Positions(jde float64, at func(float64) astronomy.Positions) []Graha {
	before, now, after := longitudes(at(jde-0.5)), longitudes(at(jde)), longitudes(at(jde+0.5))
	out := make([]Graha, len(names))
	for i := range out {
		speed := math.Round(math.Remainder(after[i]-before[i], 360)*1e6) / 1e6
		out[i] = Graha{Name: element.Named(names, i+1), Point: At(now[i]), Speed: speed, Retrograde: speed < 0}
	}
	return out
}
