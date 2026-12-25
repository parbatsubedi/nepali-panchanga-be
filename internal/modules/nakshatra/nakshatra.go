// Package nakshatra is the Moon's lunar mansion, each 13°20′, and its quarters.
package nakshatra

import (
	"nepali-panchanga-be/internal/modules/element"
)

var (
	// Kind describes the 27 nakshatras.
	Kind = element.Kind{Degrees: 360.0 / 27, Count: 27, Rate: 13.18, Angle: Angle, Label: element.Plain(names)}
	// Pada describes the 108 quarters, named by nakshatra and numbered 1-4.
	Pada = element.Kind{Degrees: 360.0 / 108, Count: 108, Rate: 13.18, Angle: Angle, Label: pada}
)

// Angle is the Moon's sidereal longitude.
func Angle(l element.Longitudes) float64 { return l.Moon }

func pada(i int) element.Element {
	return element.Element{Name: element.Named(names, i/4+1), Number: i%4 + 1}
}

var names = []element.Pair{
	{"Ashwini", "अश्विनी"}, {"Bharani", "भरणी"}, {"Krittika", "कृत्तिका"}, {"Rohini", "रोहिणी"},
	{"Mrigashira", "मृगशिरा"}, {"Ardra", "आर्द्रा"}, {"Punarvasu", "पुनर्वसु"}, {"Pushya", "पुष्य"},
	{"Ashlesha", "अश्लेषा"}, {"Magha", "मघा"}, {"Purva Phalguni", "पूर्वाफाल्गुनी"},
	{"Uttara Phalguni", "उत्तराफाल्गुनी"}, {"Hasta", "हस्त"}, {"Chitra", "चित्रा"}, {"Swati", "स्वाती"},
	{"Vishakha", "विशाखा"}, {"Anuradha", "अनुराधा"}, {"Jyeshtha", "ज्येष्ठा"}, {"Mula", "मूल"},
	{"Purva Ashadha", "पूर्वाषाढा"}, {"Uttara Ashadha", "उत्तराषाढा"}, {"Shravana", "श्रवण"},
	{"Dhanishtha", "धनिष्ठा"}, {"Shatabhisha", "शतभिषा"}, {"Purva Bhadrapada", "पूर्वभाद्रपदा"},
	{"Uttara Bhadrapada", "उत्तरभाद्रपदा"}, {"Revati", "रेवती"},
}
