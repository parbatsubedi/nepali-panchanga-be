package main

import (
	"context"
	"time"

	"nepali-panchanga-be/internal/modules/official"
	"nepali-panchanga-be/internal/modules/panchanga"
)

// kathmandu is where the official panchanga gives its times.
func almanac(days *panchanga.Service) (official.Almanac, error) {
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		return nil, err
	}
	surya, err := days.WithMethod(panchanga.Surya)
	if err != nil {
		return nil, err
	}
	kathmandu := panchanga.Location{Latitude: 27.7172, Longitude: 85.3240, Zone: zone}
	return func(ctx context.Context, ad time.Time) (official.Expected, error) {
		d, err := surya.Day(ctx, ad, kathmandu)
		if err != nil {
			return official.Expected{}, err
		}
		y, m, dd := ad.Date()
		midnight := time.Date(y, m, dd, 0, 0, 0, 0, zone)
		at := func(t time.Time) float64 { return t.Sub(midnight).Minutes() }
		e := official.Expected{
			Sunrise: at(d.Sunrise), Sunset: at(d.Sunset),
			Nakshatra: at(d.Elements.Nakshatra[0].End), Yoga: at(d.Elements.Yoga[0].End),
		}
		for _, k := range d.Elements.Karana {
			e.Halves = append(e.Halves, at(k.End))
		}
		return e, nil
	}, nil
}
