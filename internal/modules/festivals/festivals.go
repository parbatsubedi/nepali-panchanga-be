// Package festivals derives observances from rules on the lunar calendar and
// BS dates. It is pure domain code. Results are calculated, not published:
// the government's holiday list is separate and may differ.
package festivals

import (
	"context"
	"errors"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/panchanga"
)

// RulesVersion changes with any change to the rules.
const RulesVersion = "2026.12.2"

type Festival struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	NameNE string `json:"name_ne"`
}

// Festival dates are national, so they are always reckoned at Kathmandu.
// Location is the place whose sky decides festival dates.
func Location() panchanga.Location { return kathmandu }

var kathmandu = panchanga.Location{
	Latitude: 27.7172, Longitude: 85.3240, Zone: time.FixedZone("NPT", 5*3600+45*60),
}

var errNoSun = errors.New("festivals: no sunrise or sunset")

type Service struct {
	fixed []fixedRule
	cal   *calendar.Calendar
	p     *panchanga.Service // always the Surya method
}

func NewService(cal *calendar.Calendar, p *panchanga.Service) (*Service, error) {
	surya, err := p.WithMethod(panchanga.Surya)
	if err != nil {
		return nil, err
	}
	fixed, err := loadFixed()
	if err != nil {
		return nil, err
	}
	return &Service{fixed, cal, surya}, nil
}

type sunTimes struct{ rise, set time.Time }

// Scan remembers the calculations shared by neighbouring days. It is for one
// request and is not safe for concurrent use.
type Scan struct {
	s      *Service
	sun    map[int]sunTimes
	tithis map[[2]int]int
}

func (s *Service) Scan() *Scan {
	return &Scan{s, map[int]sunTimes{}, map[[2]int]int{}}
}

// key numbers a civil date.
func key(d time.Time) int {
	return int(astronomy.JulianDay(d))
}

func (c *Scan) sunOn(d time.Time) (sunTimes, error) {
	k := key(d)
	if v, ok := c.sun[k]; ok {
		return v, nil
	}
	y, m, day := d.Date()
	from := time.Date(y, m, day, 0, 0, 0, 0, kathmandu.Zone)
	rise, set, err := c.s.p.RiseSet(from, from.AddDate(0, 0, 1), kathmandu, false)
	if err != nil {
		return sunTimes{}, err
	}
	if rise == nil || set == nil {
		return sunTimes{}, errNoSun
	}
	c.sun[k] = sunTimes{*rise, *set}
	return c.sun[k], nil
}

func (c *Scan) instant(d time.Time, w when) (time.Time, error) {
	t, err := c.sunOn(d)
	if err != nil {
		return time.Time{}, err
	}
	switch w {
	case midday:
		return t.rise.Add(t.set.Sub(t.rise) / 2), nil
	case evening:
		return t.set.Add(time.Hour), nil
	case midnight:
		next, err := c.sunOn(d.AddDate(0, 0, 1))
		if err != nil {
			return time.Time{}, err
		}
		return t.set.Add(next.rise.Sub(t.set) / 2), nil
	}
	return t.rise, nil
}

func (c *Scan) tithi(d time.Time, w when) (int, error) {
	k := [2]int{key(d), int(w)}
	if v, ok := c.tithis[k]; ok {
		return v, nil
	}
	at, err := c.instant(d, w)
	if err != nil {
		return 0, err
	}
	v, err := c.s.p.TithiID(at)
	if err == nil {
		c.tithis[k] = v
	}
	return v, err
}

// matches reports whether a rule's tithi selects the civil date d: the day it
// is in force at the rule's time (the first of two, or the second for a rule
// marked later), or, if it is in force at that time on no day, the day during
// which it passes.
func (c *Scan) matches(r lunarRule, d time.Time) (bool, error) {
	today, err := c.tithi(d, r.when)
	if err != nil {
		return false, err
	}
	// Index arithmetic on the circle of 30, with target at 0.
	rel := func(id int) int { return (id - r.tithi + 30) % 30 }
	var at time.Time
	switch rel(today) {
	case 0:
		step := -1
		if r.later {
			step = 1
		}
		other, err := c.tithi(d.AddDate(0, 0, step), r.when)
		if err != nil || other == today {
			return false, err
		}
		if at, err = c.instant(d, r.when); err != nil {
			return false, err
		}
	case 29, 1:
		// The tithi is skipped: in force at this time on neither of two
		// neighbouring days. The midnight that closes a day follows nearly all
		// of it, so a tithi skipped between two midnights belongs to the later
		// day; otherwise it belongs to the earlier one.
		first, step := d, 1
		if r.when == midnight {
			step = -1
		}
		if (rel(today) == 29) != (step == 1) {
			return false, nil
		}
		other, err := c.tithi(d.AddDate(0, 0, step), r.when)
		if err != nil || rel(other) != (30+step)%30 {
			return false, err
		}
		if step == -1 {
			first = d.AddDate(0, 0, -1)
		}
		// A skipped first tithi belongs to the month that follows.
		if r.tithi == 1 {
			first = first.AddDate(0, 0, 1)
		}
		if at, err = c.instant(first, r.when); err != nil {
			return false, err
		}
	default:
		return false, nil
	}
	month, err := c.s.p.LunarMonth(at, kathmandu.Zone)
	if err != nil {
		return false, err
	}
	if r.adhik {
		return month.Adhik, nil
	}
	return !month.Adhik && month.ID == r.month, nil
}

// On returns the festivals of an AD civil date.
func (c *Scan) On(ctx context.Context, d time.Time) ([]Festival, error) {
	bs, err := c.s.cal.FromAD(d)
	if err != nil {
		return nil, err
	}
	out := []Festival{}
	for _, f := range c.s.fixed {
		if f.month == bs.Month && f.day == bs.Day && bs.Year >= f.since {
			out = append(out, f.festival)
		}
	}
	for _, r := range lunarRules {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		ok, err := c.matches(r, d.AddDate(0, 0, -r.offset))
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, Festival{r.id, r.en, r.ne})
		}
	}
	return out, nil
}
