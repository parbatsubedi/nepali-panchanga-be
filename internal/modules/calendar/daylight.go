package calendar

import (
	"errors"
	"time"

	"nepali-panchanga-be/internal/engine"
	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/panchanga"
)

var errNoSun = errors.New("no sunrise or sunset")

// Daylight is the panchanga's own Kathmandu sunrise and sunset, in the form the
// engine takes.
func Daylight() (engine.Daylight, error) {
	ephemeris, err := meeus.New()
	if err != nil {
		return nil, err
	}
	days := panchanga.NewService(astronomy.NewService(ephemeris))
	npt := time.FixedZone("NPT", 5*3600+45*60)
	kathmandu := panchanga.Location{Latitude: 27.7172, Longitude: 85.3240, Zone: npt}
	return func(day time.Time) (float64, float64, error) {
		y, m, d := day.Date()
		from := time.Date(y, m, d, 0, 0, 0, 0, npt)
		rise, set, err := days.RiseSet(from, from.AddDate(0, 0, 1), kathmandu, false)
		if err != nil {
			return 0, 0, err
		}
		if rise == nil || set == nil {
			return 0, 0, errNoSun
		}
		return rise.Sub(from).Hours() / 24, set.Sub(from).Hours() / 24, nil
	}, nil
}
