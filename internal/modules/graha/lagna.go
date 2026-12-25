package graha

import (
	"math"

	"nepali-panchanga-be/internal/engine/astro"
	"nepali-panchanga-be/internal/modules/astronomy"
)

// Ascendant is the tropical longitude of the ecliptic where it crosses the
// eastern horizon. All angles are in degrees; siderealTime is local.
func Ascendant(siderealTime, obliquity, latitude float64) float64 {
	const rad = math.Pi / 180
	sin, cos := math.Sincos(siderealTime * rad)
	e := obliquity * rad
	return astronomy.Normalize(math.Atan2(cos, -(sin*math.Cos(e)+math.Tan(latitude*rad)*math.Sin(e))) / rad)
}

// Lagna returns the sidereal ascendant at a place, longitude positive east.
func Lagna(p astronomy.Positions, latitude, longitude float64) Point {
	local := astro.ApparentSiderealTime(p.JulianUT, p.JulianTT, p.Nutation, p.Obliquity) + longitude
	return point(Ascendant(local, p.Obliquity, latitude) - p.Nutation - p.Ayanamsa)
}
