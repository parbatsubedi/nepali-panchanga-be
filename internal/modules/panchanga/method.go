package panchanga

import (
	"errors"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/suryasiddhanta"
)

// Method selects how tithi, nakshatra, yoga, karana, rashi and lunar month are
// calculated. Rise, set, the astronomical degrees and tithi start and end times
// are always drik.
type Method string

const (
	// Surya matches the published Nepali panchanga and is the default.
	Surya Method = "surya"
	// Drik uses modern apparent positions.
	Drik Method = "drik"
)

var ErrMethod = errors.New("method must be surya or drik")

// Longitudes are the sidereal degrees the elements are derived from.
type Longitudes struct {
	Sun  float64 `json:"sun"`
	Moon float64 `json:"moon"`
}

type engine struct {
	astro  *astronomy.Service
	method Method
}

// at returns the method's longitudes at a Julian day in Terrestrial Time.
func (e engine) at(jde float64) Longitudes {
	if e.method == Drik {
		p := e.astro.AtJDE(jde)
		return Longitudes{p.Sun.Sidereal, p.Moon.Sidereal}
	}
	sun, moon := suryasiddhanta.Longitudes(astronomy.JulianDay(astronomy.TimeFromJDE(jde)))
	return Longitudes{sun, moon}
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
func (s *Service) modernTimes(k kind, spans []span) error {
	drik := engine{s.e.astro, Drik}
	for i, sp := range spans {
		start, err := drik.boundary(k, sp.start, float64(sp.index)*k.span)
		if err != nil {
			return err
		}
		end, err := drik.boundary(k, sp.end, float64((sp.index+1)%k.count)*k.span)
		if err != nil {
			return err
		}
		spans[i].start, spans[i].end = start, end
	}
	return nil
}
