// Package element is what every panchanga element shares: an element is one of
// equal divisions of an ever-increasing angle made from the Sun's and Moon's
// sidereal longitudes. It is pure domain code.
package element

import "time"

// Longitudes are the sidereal degrees the elements are derived from.
type Longitudes struct {
	Sun  float64 `json:"sun"`
	Moon float64 `json:"moon"`
}

// Name is a stable numeric identifier with its display names.
type Name struct {
	ID int    `json:"id"`
	EN string `json:"name"`
	NE string `json:"name_ne"`
}

// Pair is the English and Nepali spelling of a name.
type Pair [2]string

// Named returns the 1-based entry id of a table.
func Named(table []Pair, id int) Name { return Name{ID: id, EN: table[id-1][0], NE: table[id-1][1]} }

// Element is a tithi, nakshatra, yoga, karana or rashi in force.
type Element struct {
	Name
	Paksha *Name     `json:"paksha,omitempty"`
	Number int       `json:"number,omitempty"` // tithi within its paksha, or nakshatra pada
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

// Kind describes one element.
type Kind struct {
	Degrees float64 // per division
	Count   int     // divisions per circle
	Rate    float64 // mean degrees per day, used for the first guess
	Angle   func(Longitudes) float64
	Label   func(index int) Element // index is 0-based
}

// Plain labels division i with the i-th name of a table.
func Plain(table []Pair) func(int) Element {
	return func(i int) Element { return Element{Name: Named(table, i+1)} }
}
