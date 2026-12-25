package engine

import (
	"fmt"
	"time"
)

// Year is one calculated BS year.
type Year struct {
	Year   int
	Start  time.Time // AD date of 1 Baisakh, at 00:00 UTC
	Months [12]int   // days in each month
	Margin [12]int   // minutes between each month's sankranti and its boundary
}

const (
	// MinYear and MaxYear bound what has been checked for sane results.
	MinYear, MaxYear = 1975, 2100

	monthDays = 365.258756 / 12
)

// Years calculates the BS years first..last.
func Years(first, last int, daylight Daylight) ([]Year, error) {
	if first < MinYear || last > MaxYear || first > last {
		return nil, fmt.Errorf("engine: years %d-%d outside %d-%d", first, last, MinYear, MaxYear)
	}
	// The Mesha sankranti of BS year y falls in mid April of AD y-57.
	at := time.Date(first-57, time.April, 13, 12, 0, 0, 0, time.UTC)
	jd := sankranti(float64(at.Unix())/86400+unixJD, 0)
	start, margin, err := monthStart(jd, 0, daylight)
	if err != nil {
		return nil, err
	}

	out := make([]Year, 0, last-first+1)
	for y := first; y <= last; y++ {
		year := Year{Year: y, Start: start}
		for sign := range 12 {
			next := (sign + 1) % 12
			jd = sankranti(jd+monthDays, next)
			end, nextMargin, err := monthStart(jd, next, daylight)
			if err != nil {
				return nil, err
			}
			length := int(end.Sub(start).Hours() / 24)
			if length < 29 || length > 32 {
				return nil, fmt.Errorf("engine: %d month %d has %d days", y, sign+1, length)
			}
			year.Months[sign], year.Margin[sign] = length, margin
			start, margin = end, nextMargin
		}
		out = append(out, year)
	}
	return out, nil
}
