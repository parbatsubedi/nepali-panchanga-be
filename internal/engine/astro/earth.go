// Package astro is our own modern astronomy, written from primary sources. It
// uses only the standard library. Equation numbers are those of the IERS
// Conventions (2010), Technical Note 36, chapter 5.
//
// Angles are returned in degrees. Julian days are split by the caller into UT1
// and TT, which differ by ΔT.
package astro

import "math"

const (
	j2000  = 2451545.0
	arcsec = 1.0 / 3600
)

// centuries is Julian centuries TT from J2000.
func centuries(jdTT float64) float64 { return (jdTT - j2000) / 36525 }

// horner evaluates c[0] + c[1]t + c[2]t² ...
func horner(t float64, c ...float64) float64 {
	var v float64
	for i := len(c) - 1; i >= 0; i-- {
		v = v*t + c[i]
	}
	return v
}

func turn(deg float64) float64 {
	d := math.Mod(deg, 360)
	if d < 0 {
		d += 360
	}
	return d
}

// MeanObliquity is the IAU 2006 mean obliquity of the ecliptic (§5.6.4).
func MeanObliquity(jdTT float64) float64 {
	return horner(centuries(jdTT), 84381.406, -46.836769, -0.0001831, 0.00200340, -0.000000576, -0.0000000434) * arcsec
}

// EarthRotationAngle is Eq. 5.15. The whole days are dropped before
// multiplying, which keeps precision.
func EarthRotationAngle(jdUT1 float64) float64 {
	tu := jdUT1 - j2000
	_, fraction := math.Modf(jdUT1) // Julian days start at noon, as J2000 does
	return turn(360 * (fraction + 0.7790572732640 + 0.00273781191135448*tu))
}

// MeanSiderealTime is Greenwich mean sidereal time, Eq. 5.32.
func MeanSiderealTime(jdUT1, jdTT float64) float64 {
	return turn(EarthRotationAngle(jdUT1) + arcsec*horner(centuries(jdTT),
		0.014506, 4612.156534, 1.3915817, -0.00000044, -0.000029956, -0.0000000368))
}

// ApparentSiderealTime adds the leading term of the equation of the equinoxes.
// The nutation in longitude and the true obliquity are in degrees. The omitted
// terms are below 3 mas.
func ApparentSiderealTime(jdUT1, jdTT, nutationLongitude, trueObliquity float64) float64 {
	return turn(MeanSiderealTime(jdUT1, jdTT) + nutationLongitude*math.Cos(trueObliquity*math.Pi/180))
}
