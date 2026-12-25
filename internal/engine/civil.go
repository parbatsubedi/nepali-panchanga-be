package engine

import (
	"fmt"
	"math"
	"time"
)

// RuleVersion changes with any change to the calculation or the month rule.
const RuleVersion = "sankranti-civil-v1"

// Daylight gives sunrise and sunset at Kathmandu for a Nepal civil date (given
// at 00:00 UTC), as fractions of that day. The caller supplies it, so the
// calendar and the daily panchanga share one sunrise.
type Daylight func(day time.Time) (sunrise, sunset float64, err error)

const (
	nepalOffset = 5.75 / 24 // UT+5:45
	unixJD      = 2440587.5
	karka       = 3 // Shrawan
	makara      = 9 // Magh
)

// civilDay splits an instant into its Nepal civil date (00:00 UTC) and the
// fraction of that day elapsed.
func civilDay(jd float64) (time.Time, float64) {
	local := jd + nepalOffset + 0.5
	n := math.Floor(local)
	return time.Unix(int64(n-unixJD-0.5)*86400, 0).UTC(), local - n
}

// monthStart applies the rule to the sankranti that opens a month. It returns
// day 1 and how far, in minutes, the sankranti was from the deciding instant: a
// small margin means a small error would move the month by a day.
//
//   - Makara: at or after sunset, the next day.
//   - Karka: before sunrise, the previous day.
//   - Others: days run from true local midnight to true local midnight.
func monthStart(jd float64, sign int, daylight Daylight) (time.Time, int, error) {
	day, f := civilDay(jd)
	rise, set, err := daylight(day)
	if err != nil {
		return time.Time{}, 0, fmt.Errorf("engine: sunrise on %s: %w", day.Format(time.DateOnly), err)
	}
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
	return day.AddDate(0, 0, offset), int(math.Round(math.Min(gap, 1-gap) * 1440)), nil
}
