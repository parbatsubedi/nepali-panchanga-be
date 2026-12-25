package panchanga

import (
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/rashi"
	"nepali-panchanga-be/internal/modules/tithi"
)

var lunarMonthNames = []element.Pair{
	{"Chaitra", "चैत्र"}, {"Vaishakha", "वैशाख"}, {"Jyeshtha", "ज्येष्ठ"}, {"Ashadha", "आषाढ"},
	{"Shravana", "श्रावण"}, {"Bhadrapada", "भाद्रपद"}, {"Ashwina", "आश्विन"}, {"Kartika", "कार्तिक"},
	{"Margashirsha", "मार्गशीर्ष"}, {"Pausha", "पौष"}, {"Magha", "माघ"}, {"Phalguna", "फाल्गुन"},
}

// LunarMonth is the amanta month, new moon to new moon. ID 1 is Chaitra.
type LunarMonth struct {
	Name
	Adhik  bool      `json:"adhik"`  // no sankranti inside: an extra month
	Kshaya bool      `json:"kshaya"` // two sankrantis inside: a month is dropped
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

// LunarMonth returns the amanta month in force at an instant.
func (s *Service) LunarMonth(at time.Time, zone *time.Location) (LunarMonth, error) {
	if err := checkRange(at.UTC().Year()); err != nil {
		return LunarMonth{}, err
	}
	day := func(d float64) time.Duration { return time.Duration(d * 24 * float64(time.Hour)) }
	e := tithi.Angle(s.e.at(astronomy.JDE(at)))
	start, err := s.e.solver().Boundary(tithi.Kind, at.Add(-day(e/tithi.Kind.Rate)), 0)
	if err != nil {
		return LunarMonth{}, err
	}
	end, err := s.e.solver().Boundary(tithi.Kind, at.Add(day((360-e)/tithi.Kind.Rate)), 0)
	if err != nil {
		return LunarMonth{}, err
	}
	from, to := s.e.solver().Index(rashi.Sun, start), s.e.solver().Index(rashi.Sun, end)
	passed := (to - from + 12) % 12
	// The Sun in Meena (11) at the opening new moon gives Chaitra (0).
	return LunarMonth{
		Name:  element.Named(lunarMonthNames, (from+1)%12+1),
		Adhik: passed == 0, Kshaya: passed == 2,
		Start: start.In(zone), End: end.In(zone),
	}, nil
}

// TithiID returns the tithi in force at an instant: 1-15 Shukla, 16-30 Krishna.
func (s *Service) TithiID(at time.Time) (int, error) {
	if err := checkRange(at.UTC().Year()); err != nil {
		return 0, err
	}
	return s.e.solver().Index(tithi.Kind, at) + 1, nil
}
