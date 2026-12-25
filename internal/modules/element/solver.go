package element

import (
	"errors"
	"math"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
)

var errNoConvergence = errors.New("boundary solver did not converge")

// Solver finds divisions and their boundaries for one source of longitudes,
// given for a Julian day in Terrestrial Time.
type Solver struct {
	At func(jde float64) Longitudes
}

// Span is one division with the instants it starts and ends.
type Span struct {
	Index      int // 0-based
	Start, End time.Time
}

// Index is the 0-based division in force at an instant.
func (s Solver) Index(k Kind, at time.Time) int {
	i := int(k.Angle(s.At(astronomy.JDE(at))) / k.Degrees)
	return min(i, k.Count-1)
}

// Boundary returns the first whole second at which the angle has reached
// target, searching near the given instant.
func (s Solver) Boundary(k Kind, near time.Time, target float64) (time.Time, error) {
	// diff is how far the angle still has to go, in (-180, 180].
	diff := func(jde float64) float64 {
		return math.Remainder(target-k.Angle(s.At(jde)), 360)
	}
	x0 := astronomy.JDE(near)
	f0 := diff(x0)
	x1 := x0 + f0/k.Rate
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

func (s Solver) spanAt(k Kind, at time.Time) (Span, error) {
	i := s.Index(k, at)
	start, err := s.Boundary(k, at, float64(i)*k.Degrees)
	if err != nil {
		return Span{}, err
	}
	end, err := s.Boundary(k, at, float64((i+1)%k.Count)*k.Degrees)
	if err != nil {
		return Span{}, err
	}
	return Span{i, start, end}, nil
}

// Spans lists every division in force during [from, to).
func (s Solver) Spans(k Kind, from, to time.Time) ([]Span, error) {
	sp, err := s.spanAt(k, from)
	if err != nil {
		return nil, err
	}
	out := []Span{sp}
	for sp.End.Before(to) {
		next := (sp.Index + 1) % k.Count
		end, err := s.Boundary(k, sp.End, float64((next+1)%k.Count)*k.Degrees)
		if err != nil {
			return nil, err
		}
		if !end.After(sp.End) {
			return nil, errNoConvergence
		}
		sp = Span{next, sp.End, end}
		out = append(out, sp)
	}
	return out, nil
}
