// Package karana is half a tithi.
package karana

import (
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/tithi"
)

// Kind describes the 60 half-tithis of a lunar month.
var Kind = element.Kind{Degrees: 6, Count: 60, Rate: 12.19, Angle: tithi.Angle, Label: label}

// label maps the 60 half-tithis to the 11 karanas.
func label(i int) element.Element {
	var id int
	switch {
	case i == 0:
		id = 11 // Kimstughna
	case i >= 57:
		id = i - 57 + 8 // Shakuni, Chatushpada, Naga
	default:
		id = (i-1)%7 + 1
	}
	return element.Element{Name: element.Named(names, id)}
}

var names = []element.Pair{
	{"Bava", "बव"}, {"Balava", "बालव"}, {"Kaulava", "कौलव"}, {"Taitila", "तैतिल"},
	{"Gara", "गर"}, {"Vanija", "वणिज"}, {"Vishti", "विष्टि"},
	{"Shakuni", "शकुनि"}, {"Chatushpada", "चतुष्पद"}, {"Naga", "नाग"}, {"Kimstughna", "किंस्तुघ्न"},
}
