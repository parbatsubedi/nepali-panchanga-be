// Package tithi is the lunar day: each 12° of the Moon from the Sun.
package tithi

import (
	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/element"
)

// Kind describes the 30 tithis of a lunar month.
var Kind = element.Kind{Degrees: 12, Count: 30, Rate: 12.19, Angle: Angle, Label: label}

// Angle is the Moon's elongation from the Sun.
func Angle(l element.Longitudes) float64 { return astronomy.Normalize(l.Moon - l.Sun) }

// label maps index 0-29 to IDs 1-30; the ID 30 is Amavasya.
func label(i int) element.Element {
	paksha, number := i/15, i%15+1
	n := number
	if i == 29 {
		n = 16
	}
	name := element.Named(names, n)
	name.ID = i + 1
	p := element.Named(pakshas, paksha+1)
	return element.Element{Name: name, Paksha: &p, Number: number}
}

var names = []element.Pair{
	{"Pratipada", "प्रतिपदा"}, {"Dwitiya", "द्वितीया"}, {"Tritiya", "तृतीया"}, {"Chaturthi", "चतुर्थी"},
	{"Panchami", "पञ्चमी"}, {"Shashthi", "षष्ठी"}, {"Saptami", "सप्तमी"}, {"Ashtami", "अष्टमी"},
	{"Navami", "नवमी"}, {"Dashami", "दशमी"}, {"Ekadashi", "एकादशी"}, {"Dwadashi", "द्वादशी"},
	{"Trayodashi", "त्रयोदशी"}, {"Chaturdashi", "चतुर्दशी"}, {"Purnima", "पूर्णिमा"}, {"Amavasya", "औंसी"},
}

var pakshas = []element.Pair{{"Shukla", "शुक्ल"}, {"Krishna", "कृष्ण"}}
