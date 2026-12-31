package panchanga

import (
	"errors"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/graha"
)

// Sky is the grahas and lagna at one instant.
type Sky struct {
	Instant time.Time     `json:"instant"`
	Lagna   graha.Point   `json:"lagna"`
	Grahas  []graha.Graha `json:"grahas"`
	// What the longitudes were reduced with, and the Julian day in TT.
	Ayanamsa float64 `json:"-"`
	JulianTT float64 `json:"-"`
}

// Grahas places the grahas and lagna. It is always drik.
func (s *Service) Grahas(at time.Time, loc Location) (Sky, error) {
	if err := errors.Join(loc.validate(), checkRange(at.UTC().Year())); err != nil {
		return Sky{}, err
	}
	p := s.e.astro.AtJDE(astronomy.JDE(at))
	return Sky{
		Instant: at.In(loc.Zone),
		Lagna:   graha.Lagna(p, loc.Latitude, loc.Longitude),
		Grahas:  graha.Positions(p.JulianTT, s.e.astro.AtJDE),

		Ayanamsa: p.Ayanamsa,
		JulianTT: p.JulianTT,
	}, nil
}

// Lagna is the rising point at an instant, always drik.
func (s *Service) Lagna(at time.Time, loc Location) (graha.Point, error) {
	if err := errors.Join(loc.validate(), checkRange(at.UTC().Year())); err != nil {
		return graha.Point{}, err
	}
	return graha.Lagna(s.e.astro.AtJDE(astronomy.JDE(at)), loc.Latitude, loc.Longitude), nil
}
