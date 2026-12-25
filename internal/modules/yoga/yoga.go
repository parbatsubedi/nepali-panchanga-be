// Package yoga is each 13°20′ of the sum of the Sun and Moon longitudes.
package yoga

import (
	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/element"
)

// Kind describes the 27 yogas.
var Kind = element.Kind{Degrees: 360.0 / 27, Count: 27, Rate: 14.16, Angle: Angle, Label: element.Plain(names)}

// Angle is the sum of the sidereal longitudes.
func Angle(l element.Longitudes) float64 { return astronomy.Normalize(l.Sun + l.Moon) }

var names = []element.Pair{
	{"Vishkambha", "विष्कम्भ"}, {"Priti", "प्रीति"}, {"Ayushman", "आयुष्मान्"}, {"Saubhagya", "सौभाग्य"},
	{"Shobhana", "शोभन"}, {"Atiganda", "अतिगण्ड"}, {"Sukarma", "सुकर्मा"}, {"Dhriti", "धृति"},
	{"Shula", "शूल"}, {"Ganda", "गण्ड"}, {"Vriddhi", "वृद्धि"}, {"Dhruva", "ध्रुव"},
	{"Vyaghata", "व्याघात"}, {"Harshana", "हर्षण"}, {"Vajra", "वज्र"}, {"Siddhi", "सिद्धि"},
	{"Vyatipata", "व्यतीपात"}, {"Variyan", "वरीयान्"}, {"Parigha", "परिघ"}, {"Shiva", "शिव"},
	{"Siddha", "सिद्ध"}, {"Sadhya", "साध्य"}, {"Shubha", "शुभ"}, {"Shukla", "शुक्ल"},
	{"Brahma", "ब्रह्म"}, {"Indra", "इन्द्र"}, {"Vaidhriti", "वैधृति"},
}
