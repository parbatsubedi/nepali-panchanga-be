// Package projection calculates BS years that are not yet published. A month
// starts on the Nepal civil day on which the Surya Siddhanta Sun enters its
// rashi. That rule matched 95% of published month starts, so every result is
// provisional.
package projection

import (
	"fmt"
	"time"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/calendar"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga"
)

const (
	Source = "calculated-surya-siddhanta"
	Note   = "calculated, not published; a month boundary may differ by one day"
)

var npt = time.FixedZone("NPT", 5*3600+45*60)

// Years projects first..last. The year before first must be in the dataset,
// and its end fixes 1 Baisakh of first.
func Years(cal *calendar.Calendar, p *panchanga.Service, first, last int) ([]calendar.Year, error) {
	prev, err := cal.Year(first - 1)
	if err != nil {
		return nil, err
	}
	start := prev.Start.AddDate(0, 0, prev.Days())
	// entry is the civil day, at 00:00 UTC, the Sun enters the next rashi.
	entry := func(after time.Time) (time.Time, error) {
		at, err := p.NextSankranti(after)
		if err != nil {
			return time.Time{}, err
		}
		y, m, d := at.In(npt).Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC), nil
	}
	opening, err := entry(start.AddDate(0, 0, -15))
	if err != nil {
		return nil, err
	}
	if !opening.Equal(start) {
		return nil, fmt.Errorf("projection: 1 Baisakh %d is %s by the dataset but %s by calculation",
			first, start.Format(time.DateOnly), opening.Format(time.DateOnly))
	}
	var out []calendar.Year
	for n := first; n <= last; n++ {
		y := calendar.Year{Year: n, Start: start, Status: "provisional", Source: Source, Note: Note}
		for m := range y.Months {
			next, err := entry(start.AddDate(0, 0, 15))
			if err != nil {
				return nil, err
			}
			y.Months[m] = int(next.Sub(start).Hours() / 24)
			start = next
		}
		out = append(out, y)
	}
	return out, nil
}
