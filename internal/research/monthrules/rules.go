package monthrules

import (
	"math"
	"time"
)

const (
	nepalOffset = 5.75 / 24
	unixJDN     = 2440588 // Julian day number of 1970-01-01
	karka       = 3
	makara      = 9
)

// Rule gives day 1 of the month that begins with the sankranti at jdUT.
type Rule struct {
	Name string
	day  func(sign int, f, sunrise, sunset float64) int // offset from the sankranti's civil day
}

// FirstDay applies the rule; civil days are reckoned in Nepal time.
func (r Rule) FirstDay(jdUT float64, sign int) time.Time {
	day, f := nepalDay(jdUT)
	rise, set := daylight(day)
	return day.AddDate(0, 0, r.day(sign, f, rise, set))
}

// nepalDay splits an instant into its Nepal civil date and fraction of that day.
func nepalDay(jdUT float64) (time.Time, float64) {
	local := jdUT + nepalOffset + 0.5
	n := math.Floor(local)
	return time.Unix(int64(n-unixJDN)*86400, 0).UTC(), local - n
}

// daylight is Kathmandu sunrise and sunset as fractions of the Nepal civil day,
// from a low-precision solar formula (a few minutes).
func daylight(day time.Time) (sunrise, sunset float64) {
	const lat, lon = 27.7172, 85.324
	g := 2 * math.Pi * float64(day.YearDay()-1) / 365
	decl := 0.006918 - 0.399912*math.Cos(g) + 0.070257*math.Sin(g) -
		0.006758*math.Cos(2*g) + 0.000907*math.Sin(2*g)
	eqt := 229.18 * (0.000075 + 0.001868*math.Cos(g) - 0.032077*math.Sin(g) -
		0.014615*math.Cos(2*g) - 0.040849*math.Sin(2*g))
	phi := lat * math.Pi / 180
	h := math.Acos((math.Sin(-0.833*math.Pi/180)-math.Sin(phi)*math.Sin(decl))/
		(math.Cos(phi)*math.Cos(decl))) * 180 / math.Pi
	noon := (720 - 4*lon - eqt + 345) / 1440
	return noon - h/360, noon + h/360
}

func when(cond bool, offset int) int {
	if cond {
		return offset
	}
	return 0
}

func ayana(sign int, f, rise, set float64) (int, bool) {
	switch sign {
	case karka:
		return when(f < rise, -1), true
	case makara:
		return when(f >= set, 1), true
	}
	return 0, false
}

var (
	// Midnight is the rule the engine's year generator uses today.
	Midnight = Rule{"same civil day, midnight to midnight", func(int, float64, float64, float64) int { return 0 }}

	// AyanaMidnight was first noticed in the data.
	AyanaMidnight = Rule{"midnight; Karka sunrise; Makara sunset", func(sign int, f, rise, set float64) int {
		offset, _ := ayana(sign, f, rise, set)
		return offset
	}}

	// Misramana is the rule as published in the Himalaya Times article: the
	// general day runs between true local midnights.
	Misramana = Rule{"true midnight; Karka sunrise; Makara sunset", func(sign int, f, rise, set float64) int {
		if offset, ok := ayana(sign, f, rise, set); ok {
			return offset
		}
		return when(f < (rise+set)/2-0.5, -1)
	}}
)

// Rules are the classical Indian rules (Sewell and Dikshit, art. 28) and the
// candidates for Nepal.
var Rules = []Rule{
	Midnight,
	{"Orissa: same sunrise-day", func(_ int, f, rise, _ float64) int { return when(f < rise, -1) }},
	{"Tamil: before sunset", func(_ int, f, _, set float64) int { return when(f >= set, 1) }},
	{"Malayali: first 3/5 of daylight", func(_ int, f, rise, set float64) int { return when(f >= rise+0.6*(set-rise), 1) }},
	{"Bengal: next day, third after midnight", func(_ int, f, rise, _ float64) int { return when(f >= rise, 1) }},
	{"always next day", func(int, float64, float64, float64) int { return 1 }},
	AyanaMidnight,
	Misramana,
}
