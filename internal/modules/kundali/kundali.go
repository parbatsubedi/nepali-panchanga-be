// Package kundali casts a birth chart: lagna and grahas in whole-sign houses,
// the navamsa, and the Vimshottari dasha. Positions are the modern (drik) ones.
// It gives no interpretation. It is pure domain code.
package kundali

import (
	"context"
	"time"

	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/graha"
	"nepali-panchanga-be/internal/modules/nakshatra"
	"nepali-panchanga-be/internal/modules/panchanga"
	"nepali-panchanga-be/internal/modules/rashi"
)

// Placement is where something falls in the birth chart and in the navamsa.
// Houses are whole signs counted from the lagna's sign.
type Placement struct {
	graha.Point
	House        int          `json:"house"`
	Navamsa      element.Name `json:"navamsa_rashi"`
	NavamsaHouse int          `json:"navamsa_house"`
}

type Graha struct {
	element.Name
	Placement
	Retrograde bool `json:"retrograde"`
}

// Kundali is a birth chart.
type Kundali struct {
	Birth     time.Time          `json:"birth"`
	Lagna     Placement          `json:"lagna"`
	Grahas    []Graha            `json:"grahas"`
	Vara      element.Name       `json:"vara"`
	Panchanga panchanga.Elements `json:"panchanga"` // at birth
	Dashas    []Dasha            `json:"vimshottari"`
}

// navamsaSign is the sign, 0 for Mesha, of the ninth part of a sign that a
// longitude falls in. The parts run through the zodiac in order from 0 Mesha.
func navamsaSign(longitude float64) int { return int(longitude*9/30) % 12 }

func house(sign, lagnaSign int) int { return (sign-lagnaSign+12)%12 + 1 }

func place(p, lagna graha.Point) Placement {
	n := navamsaSign(p.Longitude)
	return Placement{
		Point:        p,
		House:        house(p.Rashi.ID-1, lagna.Rashi.ID-1),
		Navamsa:      rashi.Moon.Label(n).Name,
		NavamsaHouse: house(n, navamsaSign(lagna.Longitude)),
	}
}

// Cast computes the chart for a birth instant and place.
func Cast(ctx context.Context, s *panchanga.Service, birth time.Time, loc panchanga.Location) (Kundali, error) {
	drik, err := s.WithMethod(panchanga.Drik)
	if err != nil {
		return Kundali{}, err
	}
	sky, err := drik.Grahas(birth, loc)
	if err != nil {
		return Kundali{}, err
	}
	at, err := drik.At(ctx, birth, loc)
	if err != nil {
		return Kundali{}, err
	}
	out := Kundali{
		Birth: birth.In(loc.Zone), Lagna: place(sky.Lagna, sky.Lagna),
		Vara: at.Vara, Panchanga: at.Elements,
	}
	for _, g := range sky.Grahas {
		out.Grahas = append(out.Grahas, Graha{g.Name, place(g.Point, sky.Lagna), g.Retrograde})
	}
	moon := sky.Grahas[1].Longitude
	out.Dashas = Vimshottari(moon/nakshatra.Kind.Degrees, out.Birth)
	return out, nil
}
