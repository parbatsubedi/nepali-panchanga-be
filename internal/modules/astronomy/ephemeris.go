// Package astronomy computes solar and lunar positions. It is pure domain
// code: no HTTP or database imports.
package astronomy

import "math"

// Position is a geocentric apparent position, true ecliptic and equinox of date.
type Position struct {
	Longitude float64 // degrees, [0, 360)
	Latitude  float64 // degrees
	Distance  float64 // Sun: astronomical units; Moon: kilometres
}

// Ephemeris supplies positions for a Julian day in Terrestrial Time (JDE).
type Ephemeris interface {
	Name() string
	Sun(jde float64) Position
	Moon(jde float64) Position
	// Nutation returns the nutation in longitude, in degrees.
	Nutation(jde float64) float64
	// Obliquity returns the true obliquity of the ecliptic, in degrees.
	Obliquity(jde float64) float64
}

// Normalize reduces an angle in degrees to [0, 360).
func Normalize(deg float64) float64 {
	d := math.Mod(deg, 360)
	if d < 0 {
		d += 360
	}
	if d >= 360 {
		d = 0
	}
	return d
}
