package panchanga

import (
	"errors"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/suryasiddhanta"
	"nepali-panchanga-be/internal/modules/element"
)

// Method selects how tithi, nakshatra, yoga, karana, rashi and lunar month are
// calculated. Rise, set, the astronomical degrees and tithi start and end times
// are always drik, and so are the Moon's elements as shown; see Service.Shown.
type Method string

const (
	// Surya matches the published Nepali panchanga and is the default.
	Surya Method = "surya"
	// Drik uses modern apparent positions.
	Drik Method = "drik"
)

var ErrMethod = errors.New("method must be surya or drik")

// Longitudes are the sidereal degrees the elements are derived from.
type Longitudes = element.Longitudes

func (e engine) solver() element.Solver { return element.Solver{At: e.at} }

type engine struct {
	astro  *astronomy.Service
	method Method
}

// at returns the method's longitudes at a Julian day in Terrestrial Time.
func (e engine) at(jde float64) Longitudes {
	if e.method == Drik {
		p := e.astro.AtJDE(jde)
		return Longitudes{Sun: p.Sun.Sidereal, Moon: p.Moon.Sidereal}
	}
	sun, moon := suryasiddhanta.Longitudes(astronomy.JulianDay(astronomy.TimeFromJDE(jde)))
	return Longitudes{Sun: sun, Moon: moon}
}

func (e engine) profile() string {
	if e.method == Drik {
		return astronomy.ProfileID
	}
	return suryasiddhanta.ProfileID
}

// WithMethod returns the service using another method.
func (s *Service) WithMethod(m Method) (*Service, error) {
	if m != Surya && m != Drik {
		return nil, ErrMethod
	}
	return &Service{engine{s.e.astro, m}}, nil
}

// modernTimes keeps which divisions the method found and replaces their start
// and end with the drik ones. A traditional tithi name can therefore be listed
// on a day whose modern times fall just outside it.
func (s *Service) modernTimes(k element.Kind, spans []element.Span) error {
	drik := engine{s.e.astro, Drik}.solver()
	for i, sp := range spans {
		start, err := drik.Boundary(k, sp.Start, float64(sp.Index)*k.Degrees)
		if err != nil {
			return err
		}
		end, err := drik.Boundary(k, sp.End, float64((sp.Index+1)%k.Count)*k.Degrees)
		if err != nil {
			return err
		}
		spans[i].Start, spans[i].End = start, end
	}
	return nil
}
