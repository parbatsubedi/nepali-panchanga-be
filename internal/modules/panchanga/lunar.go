package panchanga

import (
	"time"

	"nepali-panchanga-be/internal/modules/lunarmonth"
	"nepali-panchanga-be/internal/modules/tithi"
)

// LunarMonth is the amanta month, new moon to new moon.
type LunarMonth = lunarmonth.Month

// LunarMonth returns the month in force at an instant, by the service's method.
func (s *Service) LunarMonth(at time.Time, zone *time.Location) (LunarMonth, error) {
	if err := checkRange(at.UTC().Year()); err != nil {
		return LunarMonth{}, err
	}
	return lunarmonth.Of(s.e.solver(), at, zone)
}

// TithiID returns the tithi in force at an instant: 1-15 Shukla, 16-30 Krishna.
func (s *Service) TithiID(at time.Time) (int, error) {
	if err := checkRange(at.UTC().Year()); err != nil {
		return 0, err
	}
	return s.e.solver().Index(tithi.Kind, at) + 1, nil
}
