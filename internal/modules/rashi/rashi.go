// Package rashi is the zodiac sign, each 30°, of the Moon and of the Sun.
package rashi

import (
	"nepali-panchanga-be/internal/modules/element"
)

var (
	// Moon describes the Moon's sign.
	Moon = element.Kind{Degrees: 30, Count: 12, Rate: 13.18, Angle: func(l element.Longitudes) float64 { return l.Moon }, Label: element.Plain(names)}
	// Sun describes the Sun's sign.
	Sun = element.Kind{Degrees: 30, Count: 12, Rate: 0.9856, Angle: func(l element.Longitudes) float64 { return l.Sun }, Label: element.Plain(names)}
)

var names = []element.Pair{
	{"Mesha", "मेष"}, {"Vrishabha", "वृष"}, {"Mithuna", "मिथुन"}, {"Karka", "कर्कट"},
	{"Simha", "सिंह"}, {"Kanya", "कन्या"}, {"Tula", "तुला"}, {"Vrishchika", "वृश्चिक"},
	{"Dhanu", "धनु"}, {"Makara", "मकर"}, {"Kumbha", "कुम्भ"}, {"Meena", "मीन"},
}
