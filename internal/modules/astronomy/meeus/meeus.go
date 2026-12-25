// Package meeus implements astronomy.Ephemeris: the Sun from the full VSOP87D
// Earth series, the Moon from Meeus, Astronomical Algorithms, chapter 47.
package meeus

import (
	"math"

	"github.com/soniakeys/meeus/v3/moonposition"
	"github.com/soniakeys/meeus/v3/nutation"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/vsop87"
)

const arcsec = 1.0 / 3600

// Ephemeris is immutable and safe for concurrent use.
type Ephemeris struct{}

func New() (*Ephemeris, error) {
	if err := vsop87.Load(); err != nil {
		return nil, err
	}
	return &Ephemeris{}, nil
}

func (e *Ephemeris) Name() string { return "vsop87d+meeus47" }

func (e *Ephemeris) Sun(jde float64) astronomy.Position {
	l, b, r := vsop87.Heliocentric(vsop87.Earth, jde)
	l, b = l*180/math.Pi, b*180/math.Pi
	// Geocentric, converted to FK5, then nutation and aberration.
	lon := l + 180 - 0.09033*arcsec + e.Nutation(jde) - 20.4898*arcsec/r
	return astronomy.Position{Longitude: astronomy.Normalize(lon), Latitude: -b, Distance: r}
}

func (e *Ephemeris) Moon(jde float64) astronomy.Position {
	lon, lat, dist := moonposition.Position(jde)
	return astronomy.Position{
		Longitude: astronomy.Normalize(lon.Deg() + e.Nutation(jde)),
		Latitude:  lat.Deg(),
		Distance:  dist,
	}
}

func (e *Ephemeris) Nutation(jde float64) float64 {
	dpsi, _ := nutation.Nutation(jde)
	return dpsi.Deg()
}

// Obliquity is the mean obliquity plus nutation in obliquity (Meeus, ch. 22).
func (e *Ephemeris) Obliquity(jde float64) float64 {
	_, dEps := nutation.Nutation(jde)
	return (nutation.MeanObliquity(jde) + dEps).Deg()
}
