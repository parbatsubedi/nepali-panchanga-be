package panchanga

import (
	"math"

	"nepali-panchanga-be/internal/modules/astronomy"
)

// Degrees are the astronomical (drik) longitudes, whatever the method.
type Degrees struct {
	Ayanamsa     float64 `json:"ayanamsa"`
	SunTropical  float64 `json:"sun_tropical"`
	SunSidereal  float64 `json:"sun_sidereal"`
	MoonTropical float64 `json:"moon_tropical"`
	MoonSidereal float64 `json:"moon_sidereal"`
	Elongation   float64 `json:"moon_sun_elongation"`
}

// DegreesOf rounds positions to six decimals, keeping angles in [0, 360).
func DegreesOf(p astronomy.Positions) Degrees {
	angle := func(v float64) float64 { return astronomy.Normalize(math.Round(v*1e6) / 1e6) }
	return Degrees{
		Ayanamsa:    angle(p.Ayanamsa),
		SunTropical: angle(p.Sun.Tropical), SunSidereal: angle(p.Sun.Sidereal),
		MoonTropical: angle(p.Moon.Tropical), MoonSidereal: angle(p.Moon.Sidereal),
		Elongation: angle(astronomy.Normalize(p.Moon.Tropical - p.Sun.Tropical)),
	}
}
