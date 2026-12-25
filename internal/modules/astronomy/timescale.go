package astronomy

import (
	"math"
	"time"
)

const (
	julianUnixEpoch = 2440587.5
	julianJ2000     = 2451545.0
)

// JulianDay returns the Julian day of an instant on the UT scale. UTC is used
// as UT1; they differ by less than 0.9 s.
func JulianDay(t time.Time) float64 {
	return julianUnixEpoch + (float64(t.Unix())+float64(t.Nanosecond())/1e9)/86400
}

// DeltaT returns TT-UT in seconds for a decimal year, using the Espenak and
// Meeus polynomials (NASA eclipse site), valid here for 1900-2150.
func DeltaT(year float64) float64 {
	poly := func(t float64, c ...float64) float64 {
		var v float64
		for i := len(c) - 1; i >= 0; i-- {
			v = v*t + c[i]
		}
		return v
	}
	switch {
	case year < 1920:
		return poly(year-1900, -2.79, 1.494119, -0.0598939, 0.0061966, -0.000197)
	case year < 1941:
		return poly(year-1920, 21.20, 0.84493, -0.076100, 0.0020936)
	case year < 1961:
		return poly(year-1950, 29.07, 0.407, -1.0/233, 1.0/2547)
	case year < 1986:
		return poly(year-1975, 45.45, 1.067, -1.0/260, -1.0/718)
	case year < 2005:
		return poly(year-2000, 63.86, 0.3345, -0.060374, 0.0017275, 0.000651814, 0.00002373599)
	case year < 2050:
		return poly(year-2000, 62.92, 0.32217, 0.005589)
	default:
		u := (year - 1820) / 100
		return -20 + 32*u*u - 0.5628*(2150-year)
	}
}

func deltaTAt(t time.Time) float64 {
	return DeltaT(float64(t.Year()) + (float64(t.YearDay())-0.5)/365.25)
}

// JDE returns the Julian day in Terrestrial Time of an instant.
func JDE(t time.Time) float64 {
	t = t.UTC()
	return JulianDay(t) + deltaTAt(t)/86400
}

// TimeFromJDE is the inverse of JDE, to about a millisecond.
func TimeFromJDE(jde float64) time.Time {
	at := func(jd float64) time.Time {
		return time.Unix(0, int64(math.Round((jd-julianUnixEpoch)*86400*1e3))*1e6).UTC()
	}
	return at(jde - deltaTAt(at(jde))/86400)
}
