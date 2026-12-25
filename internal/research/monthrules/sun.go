// Package monthrules tests which civil rule turns a Surya Siddhanta sankranti
// into day 1 of a Nepali month. It is written from the verses (Burgess, ed.
// Gangooly, Calcutta 1935) and deliberately shares no code with the engine, so
// that it can check it. Research only: nothing served by the API uses it.
package monthrules

import "math"

const (
	civilDays = 1577917828 // I.37, per mahayuga
	sunRevs   = 4320000    // I.29
	kaliJD    = 588465.5   // midnight at Ujjain
	ujjain    = 75.7683    // degrees east

	// The Sun's apsis makes 387 revolutions per kalpa; 1,955,880,000 years had
	// elapsed when the Kali age began.
	apsisAtKali = 360 * (0.21425) // fraction of 1955880000*387/4320000000
	apsisPerDay = 387 * 360.0 / (civilDays * 1000.0)
)

// II.17-22: the tabulated sines for radius 3438, one every 225 arc-minutes.
var sines = [25]float64{0, 225, 449, 671, 890, 1105, 1315, 1520, 1719, 1910, 2093, 2267, 2431,
	2585, 2728, 2859, 2978, 3084, 3177, 3256, 3321, 3372, 3409, 3431, 3438}

func tableSine(deg float64) float64 {
	deg = mod(deg, 360)
	x := math.Mod(deg, 180)
	x = math.Min(x, 180-x) * 60 / 225
	i := min(int(x), 23)
	v := sines[i] + (x-float64(i))*(sines[i+1]-sines[i])
	if deg >= 180 {
		return -v
	}
	return v
}

func tableArc(sine float64) float64 {
	s := math.Abs(sine)
	i := 0
	for i < 23 && sines[i+1] < s {
		i++
	}
	arc := (float64(i) + (s-sines[i])/(sines[i+1]-sines[i])) * 225 / 60
	return math.Copysign(arc, sine)
}

func mod(a, b float64) float64 {
	m := math.Mod(a, b)
	if m < 0 {
		m += b
	}
	return m
}

// SunLongitude is the true sidereal longitude in degrees. With table false the
// modern sine replaces the text's table.
func SunLongitude(jdUT float64, table bool) float64 {
	days := jdUT + ujjain/360 - kaliJD
	mean := 360 * math.Mod(sunRevs*days/civilDays, 1)
	anomaly := mean - (apsisAtKali + apsisPerDay*days)
	// II.34: the epicycle is 14 degrees, 20' less at the odd quadrant ends.
	var equation float64
	if table {
		s := tableSine(anomaly)
		equation = tableArc((14 - math.Abs(s)/3438/3) * s / 360)
	} else {
		s := math.Sin(anomaly * math.Pi / 180)
		equation = math.Asin((14-math.Abs(s)/3)*s/360) * 180 / math.Pi
	}
	return mod(mean-equation, 360)
}

// Sankranti is the instant (JD UT) within three days of guess at which the Sun
// enters sign, counted from 0 (Mesha).
func Sankranti(guess float64, sign int, table bool) float64 {
	lo, hi := guess-3, guess+3
	for range 40 {
		mid := (lo + hi) / 2
		if mod(SunLongitude(mid, table)-30*float64(sign)+180, 360) >= 180 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hi
}
