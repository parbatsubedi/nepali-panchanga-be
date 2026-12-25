package panchanga

import (
	"errors"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/suryasiddhanta"
)

// Method selects how tithi, nakshatra, yoga, karana, rashi and lunar month are
// calculated. Rise, set and the astronomical degrees are always drik.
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
