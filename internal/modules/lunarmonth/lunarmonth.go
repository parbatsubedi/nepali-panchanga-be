// Package lunarmonth finds the amanta lunar month, new moon to new moon, and
// whether it is an extra (adhik) or dropped (kshaya) month. It is pure domain
// code.
package lunarmonth

import (
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/rashi"
	"nepali-panchanga-be/internal/modules/tithi"
)

var names = []element.Pair{
	{"Chaitra", "चैत्र"}, {"Vaishakha", "वैशाख"}, {"Jyeshtha", "ज्येष्ठ"}, {"Ashadha", "आषाढ"},
	{"Shravana", "श्रावण"}, {"Bhadrapada", "भाद्रपद"}, {"Ashwina", "आश्विन"}, {"Kartika", "कार्तिक"},
	{"Margashirsha", "मार्गशीर्ष"}, {"Pausha", "पौष"}, {"Magha", "माघ"}, {"Phalguna", "फाल्गुन"},
}

// Month is an amanta lunar month. ID 1 is Chaitra.
type Month struct {
	element.Name
	Adhik  bool      `json:"adhik"`  // no sankranti inside: an extra month
	Kshaya bool      `json:"kshaya"` // two sankrantis inside: a month is dropped
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

// Of returns the month in force at an instant.
func Of(s element.Solver, at time.Time, zone *time.Location) (Month, error) {
	day := func(d float64) time.Duration { return time.Duration(d * 24 * float64(time.Hour)) }
	e := tithi.Angle(s.At(astronomy.JDE(at)))
	start, err := s.Boundary(tithi.Kind, at.Add(-day(e/tithi.Kind.Rate)), 0)
	if err != nil {
		return Month{}, err
	}
	end, err := s.Boundary(tithi.Kind, at.Add(day((360-e)/tithi.Kind.Rate)), 0)
	if err != nil {
		return Month{}, err
	}
	from, to := s.Index(rashi.Sun, start), s.Index(rashi.Sun, end)
	passed := (to - from + 12) % 12
	// The Sun in Meena (11) at the opening new moon gives Chaitra (0).
	return Month{
		Name:  element.Named(names, (from+1)%12+1),
		Adhik: passed == 0, Kshaya: passed == 2,
		Start: start.In(zone), End: end.In(zone),
	}, nil
}
