package panchanga

import (
	"time"

	"nepali-panchanga-be/internal/modules/element"
)

// Timings are the daily windows people choose an hour by. They follow the
// customary weekday tables applied to the local sunrise and sunset; they are
// convention, not astronomy.
type Timings struct {
	RahuKaal Window  `json:"rahu_kaal"`
	Abhijit  Abhijit `json:"abhijit"`
	// Choghadiya is eight parts of the day and eight of the night.
	Choghadiya struct {
		Day   []Choghadiya `json:"day"`
		Night []Choghadiya `json:"night"`
	} `json:"choghadiya"`
}

type Window struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Abhijit is the middle muhurta of the day. It is customarily not used on a
// Wednesday.
type Abhijit struct {
	Window
	Avoided bool `json:"avoided"`
}

type Choghadiya struct {
	Name
	Quality string `json:"quality"` // good, neutral or bad
	Window
}

// Names in the order they follow one another through the day.
var choghadiyas = []element.Pair{
	{"Udveg", "उद्वेग"}, {"Chara", "चर"}, {"Labha", "लाभ"}, {"Amrit", "अमृत"},
	{"Kaal", "काल"}, {"Shubha", "शुभ"}, {"Roga", "रोग"},
}

var qualities = []string{"bad", "neutral", "good", "good", "bad", "good", "bad"}

// All indexed by time.Weekday.
var (
	rahuPart   = []int{7, 1, 6, 4, 5, 3, 2} // of eight, from 0
	firstDay   = []int{0, 3, 6, 2, 5, 1, 4}
	firstNight = []int{5, 1, 4, 0, 3, 6, 2}
)

// part is the i-th of n equal parts between two instants.
func part(from, to time.Time, i, n int) Window {
	at := func(k int) time.Time {
		return from.Add(to.Sub(from) * time.Duration(k) / time.Duration(n)).Round(time.Second)
	}
	return Window{at(i), at(i + 1)}
}

// eight names the parts of a day or a night, each step places on from the last.
func eight(from, to time.Time, first, step int) []Choghadiya {
	out := make([]Choghadiya, 8)
	for i := range out {
		k := (first + i*step) % len(choghadiyas)
		out[i] = Choghadiya{element.Named(choghadiyas, k+1), qualities[k], part(from, to, i, 8)}
	}
	return out
}

// TimingsOf divides the day that starts at sunrise, on that weekday.
func TimingsOf(weekday time.Weekday, sunrise, sunset, nextSunrise time.Time) Timings {
	out := Timings{
		RahuKaal: part(sunrise, sunset, rahuPart[weekday], 8),
		Abhijit:  Abhijit{part(sunrise, sunset, 7, 15), weekday == time.Wednesday},
	}
	out.Choghadiya.Day = eight(sunrise, sunset, firstDay[weekday], 1)
	// Through the night the order moves five places at a time.
	out.Choghadiya.Night = eight(sunset, nextSunrise, firstNight[weekday], 5)
	return out
}
