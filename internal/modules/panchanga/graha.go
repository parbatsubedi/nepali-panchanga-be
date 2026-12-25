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
	}, nil
}
