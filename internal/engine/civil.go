package engine

import (
	"math"
	"time"
)

// RuleVersion changes with any change to the calculation or the month rule.
const RuleVersion = "sankranti-civil-v0"

const (
	nepalOffset = 5.75 / 24 // UT+5:45
	unixJD      = 2440587.5
	karka       = 3 // Shrawan
	makara      = 9 // Magh

	latitude, longitude = 27.7172, 85.3240 // Kathmandu
)

// civilDay splits an instant into its Nepal civil date (00:00 UTC) and the
// fraction of that day elapsed.
func civilDay(jd float64) (time.Time, float64) {
	local := jd + nepalOffset + 0.5
	n := math.Floor(local)
	return time.Unix(int64(n-unixJD-0.5)*86400, 0).UTC(), local - n
}

// daylight is Kathmandu sunrise and sunset as fractions of the civil day, from
// J.W. Spencer's 1971 Fourier series for declination and the equation of time.
// It is good to a few minutes.
func daylight(day time.Time) (sunrise, sunset float64) {
	g := 2 * math.Pi * float64(day.YearDay()-1) / 365
	decl := 0.006918 - 0.399912*math.Cos(g) + 0.070257*math.Sin(g) -
		0.006758*math.Cos(2*g) + 0.000907*math.Sin(2*g)
	eqt := 229.18 * (0.000075 + 0.001868*math.Cos(g) - 0.032077*math.Sin(g) -
		0.014615*math.Cos(2*g) - 0.040849*math.Sin(2*g))
	phi := latitude * math.Pi / 180
	h := math.Acos((math.Sin(-0.833*math.Pi/180)-math.Sin(phi)*math.Sin(decl))/
		(math.Cos(phi)*math.Cos(decl))) * 180 / math.Pi
	noon := (720 - 4*longitude - eqt + 345) / 1440
	return noon - h/360, noon + h/360
}

// monthStart applies the rule to the sankranti that opens a month. It returns
// day 1 and how far, in minutes, the sankranti was from the deciding instant: a
// small margin means a small error would move the month by a day.
//
//   - Makara: at or after sunset, the next day.
//   - Karka: before sunrise, the previous day.
//   - Others: days run from true local midnight to true local midnight.
func monthStart(jd float64, sign int) (time.Time, int) {
	day, f := civilDay(jd)
	rise, set := daylight(day)
	var boundary float64
	offset := 0
	switch sign {
	case karka:
		boundary = rise
		if f < boundary {
			offset = -1
		}
	case makara:
		boundary = set
		if f >= boundary {
			offset = 1
		}
	default:
		boundary = (rise+set)/2 - 0.5 // midnight at the start of the civil day
		if f < boundary {
			offset = -1
		} else if f >= boundary+1 {
			offset = 1
		}
	}
	gap := math.Mod(math.Abs(f-boundary), 1)
	return day.AddDate(0, 0, offset), int(math.Round(math.Min(gap, 1-gap) * 1440))
}
