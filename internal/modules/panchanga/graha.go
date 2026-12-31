package panchanga

import (
	"context"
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

// Saura puts the Sun and Moon of a graha list where the Surya Siddhanta has
// them, as the national panchanga committee asks of a patro; the others stay
// modern. Only a birth chart does this; the day's grahas stay modern, to agree
// with the nakshatra shown beside them.
func (s *Service) Saura(grahas []graha.Graha, at time.Time) {
	surya := engine{s.e.astro, Surya}.at(astronomy.JDE(at))
	grahas[0].Point, grahas[1].Point = graha.At(surya.Sun), graha.At(surya.Moon)
}

// Shown puts what follows the Moon (nakshatra, pada, yoga, karana and Moon
// rashi) where it is in the sky, as public patros print it; the tithi name stays
// with the method. Like Saura it is for display: the sait rules were fitted to
// the method's own elements.
func (s *Service) Shown(ctx context.Context, elements *Elements, from, to time.Time, zone *time.Location) error {
	if s.e.method == Drik {
		return nil
	}
	drik := &Service{engine{s.e.astro, Drik}}
	modern, err := drik.elements(ctx, from, to, zone, false)
	if err != nil {
		return err
	}
	elements.Nakshatra, elements.Pada, elements.Yoga = modern.Nakshatra, modern.Pada, modern.Yoga
	elements.Karana, elements.MoonRashi = modern.Karana, modern.MoonRashi
	return nil
}

// ShownDay is a day as it is to be shown; its grahas are all modern already.
func (s *Service) ShownDay(ctx context.Context, day *Day) error {
	return s.Shown(ctx, &day.Elements, day.Sunrise, day.NextSunrise, day.Sunrise.Location())
}

// Lagna is the rising point at an instant, always drik.
func (s *Service) Lagna(at time.Time, loc Location) (graha.Point, error) {
	if err := errors.Join(loc.validate(), checkRange(at.UTC().Year())); err != nil {
		return graha.Point{}, err
	}
	return graha.Lagna(s.e.astro.AtJDE(astronomy.JDE(at)), loc.Latitude, loc.Longitude), nil
}
