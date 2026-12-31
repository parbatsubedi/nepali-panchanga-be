package kundali

import (
	"time"

	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/panchanga"
	"nepali-panchanga-be/internal/modules/rashi"
)

// LagnaSpan is a stretch of a day with one rising sign and one navamsa of it.
type LagnaSpan struct {
	Lagna   element.Name `json:"lagna"`
	Navamsa element.Name `json:"navamsa"`
	Start   time.Time    `json:"start"`
	End     time.Time    `json:"end"`
	Ishta   GhadiPala    `json:"ishta_kaal"` // of the start, since sunrise
	// Muhurta is the patrika's sentence for this lagna.
	Muhurta string `json:"muhurta,omitempty"`
}

// Lagnas divides the time from one sunrise to the next by the rising navamsa,
// to the minute. The lagna is modern (drik).
func Lagnas(s *panchanga.Service, sunrise, next time.Time, loc panchanga.Location) ([]LagnaSpan, error) {
	var out []LagnaSpan
	part := -1
	for at := sunrise; at.Before(next); at = at.Add(time.Minute) {
		point, err := s.Lagna(at, loc)
		if err != nil {
			return nil, err
		}
		if n := int(point.Longitude * 9 / 30); n != part {
			if len(out) > 0 {
				out[len(out)-1].End = at.In(loc.Zone)
			}
			part = n
			out = append(out, LagnaSpan{
				Lagna: point.Rashi, Navamsa: rashi.Moon.Label(navamsaSign(point.Longitude)).Name,
				Start: at.In(loc.Zone), Ishta: ghadiPala(at.Sub(sunrise)),
			})
		}
	}
	if len(out) > 0 {
		out[len(out)-1].End = next.In(loc.Zone)
	}
	return out, nil
}
