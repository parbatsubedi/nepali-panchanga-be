// Package suryasiddhanta computes the true sidereal longitudes of the Sun and
// Moon by the traditional Surya Siddhanta with the bija correction. It is pure
// domain code. See docs/validation/method-comparison.md for how it was chosen.
package suryasiddhanta

import "math"

// ProfileID names this immutable methodology.
const ProfileID = "surya-siddhanta-bija-v1"

const (
	civilDays       = 1577917828 // per mahayuga
	kaliEpochJD     = 588465.5   // midnight at Ujjain, 18 February 3102 BC
	ujjainLongitude = 75.7683    // degrees east

	// Revolutions per mahayuga.
	sunRevs       = 4320000
	sunApsisRevs  = 0.387 // 387 per kalpa
	moonRevs      = 57753336
	moonApsisRevs = 488203 - 4 // with bija

	sunApsisAtEpoch  = 77.12
	moonApsisAtEpoch = 90.0
)

func normalize(deg float64) float64 {
	d := math.Mod(deg, 360)
	if d < 0 {
		d += 360
	}
	return d
}

func mean(revs, days, atEpoch float64) float64 {
	return normalize(atEpoch + 360*math.Mod(revs*days/civilDays, 1))
}

// trueLongitude applies the manda correction. The epicycle shrinks from even
// (at anomaly 0°) to odd (at 90°), in degrees of circumference.
func trueLongitude(meanLongitude, apsis, even, odd float64) float64 {
	sin := math.Sin((meanLongitude - apsis) * math.Pi / 180)
	epicycle := even - (even-odd)*math.Abs(sin)
	return normalize(meanLongitude - math.Asin(epicycle/360*sin)*180/math.Pi)
}

// Longitudes returns degrees for a Julian day on the UT scale.
func Longitudes(jdUT float64) (sun, moon float64) {
	days := jdUT + ujjainLongitude/360 - kaliEpochJD // Ujjain mean time
	sun = trueLongitude(mean(sunRevs, days, 0), mean(sunApsisRevs, days, sunApsisAtEpoch), 14, 14-20.0/60)
	moon = trueLongitude(mean(moonRevs, days, 0), mean(moonApsisRevs, days, moonApsisAtEpoch), 32, 32-20.0/60)
	return sun, moon
}
