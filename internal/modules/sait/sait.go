// Package sait finds the days a panchanga lists as fit for an occasion (जुरेका दिन).
//
// Every list is calculated. Agni and Rudri follow the classical Agni vaas and
// Shiva vaas and reproduce about 85 per cent of a published panchanga. The
// ceremonies (see Ceremonies) reproduce less, some far less, so each carries
// its own figure and the published list is given beside it where one is on record.
package sait

import (
	_ "embed"
	"encoding/json"
	"math"
	"strconv"
)

// Sources of the published lists.
var Sources = []string{"https://www.hamropatro.com/en/sahit", "https://neppatro.com/sait", "https://www.merojyotish.com/muhurat.html"}

// Margin is how many days before the first day Blocked must see, and after the last.
const Margin = 5

// Nakshatra is one the Moon is in during a day.
type Nakshatra struct {
	ID int
	// Hours of it between sunrise and the next sunrise, and between sunrise and sunset.
	Hours, DayHours float64
}

// Sky is what the rules read of one day, taken at sunrise.
type Sky struct {
	Tithi      int // 1 to 30, Shukla Pratipada first
	Vara       int // 1 is Sunday
	LunarMonth int // amanta, 1 is Chaitra
	Adhik      bool
	// Degrees from the Sun.
	Jupiter, Venus  float64
	VenusRetrograde bool

	Month      int  // BS
	Sankranti  bool // the first or last day of a BS month
	Yoga       int
	Nakshatras []Nakshatra
	Planets    [9]int // the nakshatra each graha is in, Surya first
}

// Blocked marks the days on which no ceremony is listed: the extra month, Pitri
// paksha, and Jupiter or Venus lost in the Sun with three days before and one
// after. days are in order without a gap.
func Blocked(days []Sky) []bool {
	combust := func(s Sky) bool {
		venus := 9.0
		if s.VenusRetrograde {
			venus = 8
		}
		return math.Abs(s.Jupiter) < 10 || math.Abs(s.Venus) < venus
	}
	out := make([]bool, len(days))
	for i, day := range days {
		out[i] = day.Adhik || (day.LunarMonth == 6 && day.Tithi > 15)
		for j := max(0, i-1); !out[i] && j <= min(len(days)-1, i+3); j++ {
			out[i] = combust(days[j])
		}
	}
	return out
}

// Agni reports whether fire is on the earth (अग्नि वास), so a homa may be done.
func Agni(s Sky) bool {
	r := (s.Tithi + s.Vara + 1) % 4
	return r == 0 || r == 3
}

// Rudri reports whether the day suits a Rudri (शिव वास).
func Rudri(s Sky) bool {
	switch (2*s.Tithi + 5) % 7 {
	case 1, 2, 3, 5:
		return true
	}
	return false
}

//go:embed data/published.json
var data []byte

// Published is the listed days of each month (1 to 12) of an occasion in a BS
// year, or nil when none is on record.
func Published(year int, occasion string) map[int][]int {
	var all map[string]map[string]map[string][]int
	if err := json.Unmarshal(data, &all); err != nil {
		panic("sait: published list: " + err.Error())
	}
	months := all[strconv.Itoa(year)][occasion]
	if months == nil {
		return nil
	}
	out := map[int][]int{}
	for month, days := range months {
		n, _ := strconv.Atoi(month)
		out[n] = days
	}
	return out
}
