// Package panchanga derives tithi, nakshatra, yoga, karana, rashi, vara and
// rise/set times from the astronomy engine. It is pure domain code.
package panchanga

import (
	"errors"
	"math"
	"time"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
)

// kind describes an element as equal divisions of an ever-increasing angle.
type kind struct {
	span  float64 // degrees per division
	count int     // divisions per circle
	rate  float64 // mean degrees per day, used for the first guess
	angle func(astronomy.Positions) float64
}

func elongation(p astronomy.Positions) float64 {
	return astronomy.Normalize(p.Moon.Tropical - p.Sun.Tropical)
}

func moonSidereal(p astronomy.Positions) float64 { return p.Moon.Sidereal }
func sunSidereal(p astronomy.Positions) float64  { return p.Sun.Sidereal }

func yogaAngle(p astronomy.Positions) float64 {
	return astronomy.Normalize(p.Sun.Sidereal + p.Moon.Sidereal)
}

var (
	tithiKind     = kind{12, 30, 12.19, elongation}
	karanaKind    = kind{6, 60, 12.19, elongation}
	nakshatraKind = kind{360.0 / 27, 27, 13.18, moonSidereal}
	padaKind      = kind{360.0 / 108, 108, 13.18, moonSidereal}
	yogaKind      = kind{360.0 / 27, 27, 14.16, yogaAngle}
	moonRashiKind = kind{30, 12, 13.18, moonSidereal}
	sunRashiKind  = kind{30, 12, 0.9856, sunSidereal}
)

var errNoConvergence = errors.New("boundary solver did not converge")

type engine struct{ astro *astronomy.Service }

// index is the 0-based division in force at an instant.
func (e engine) index(k kind, at time.Time) int {
	i := int(k.angle(e.astro.AtJDE(astronomy.JDE(at))) / k.span)
	return min(i, k.count-1)
}

// boundary returns the first whole second at which the angle has reached
// target, searching near the given instant.
func (e engine) boundary(k kind, near time.Time, target float64) (time.Time, error) {
	// diff is how far the angle still has to go, in (-180, 180].
	diff := func(jde float64) float64 {
		return math.Remainder(target-k.angle(e.astro.AtJDE(jde)), 360)
	}
	x0 := astronomy.JDE(near)
	f0 := diff(x0)
	x1 := x0 + f0/k.rate
	// Secant iteration: the angle is smooth and strictly increasing.
	for range 30 {
		f1 := diff(x1)
		if math.Abs(f1) < 1e-7 || f1 == f0 {
			break
		}
		x0, x1, f0 = x1, x1-f1*(x1-x0)/(f1-f0), f1
	}
	if math.Abs(diff(x1)) > 1e-4 {
		return time.Time{}, errNoConvergence
	}
	reached := func(t time.Time) bool { return diff(astronomy.JDE(t)) <= 0 }
	t := astronomy.TimeFromJDE(x1).Truncate(time.Second)
	for range 5 {
		if reached(t) && !reached(t.Add(-time.Second)) {
			return t, nil
		}
		if reached(t) {
			t = t.Add(-time.Second)
		} else {
			t = t.Add(time.Second)
		}
	}
	return time.Time{}, errNoConvergence
}

// span is one division with the instants it starts and ends.
type span struct {
	index      int // 0-based
	start, end time.Time
}

func (e engine) spanAt(k kind, at time.Time) (span, error) {
	i := e.index(k, at)
	start, err := e.boundary(k, at, float64(i)*k.span)
	if err != nil {
		return span{}, err
	}
	end, err := e.boundary(k, at, float64((i+1)%k.count)*k.span)
	if err != nil {
		return span{}, err
	}
	return span{i, start, end}, nil
}

// spans lists every division in force during [from, to).
func (e engine) spans(k kind, from, to time.Time) ([]span, error) {
	s, err := e.spanAt(k, from)
	if err != nil {
		return nil, err
	}
	out := []span{s}
	for s.end.Before(to) {
		next := (s.index + 1) % k.count
		end, err := e.boundary(k, s.end, float64((next+1)%k.count)*k.span)
		if err != nil {
			return nil, err
		}
		if !end.After(s.end) {
			return nil, errNoConvergence
		}
		s = span{next, s.end, end}
		out = append(out, s)
	}
	return out, nil
}
