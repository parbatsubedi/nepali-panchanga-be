package kundali

import (
	"math"
	"time"

	"nepali-panchanga-be/internal/modules/element"
)

// Period is the rule of one graha between two instants.
type Period struct {
	element.Name
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Dasha is a mahadasha with its antardashas.
type Dasha struct {
	Period
	Antar []Period `json:"antardasha"`
}

// Lords and their years in Vimshottari order, which starts at Ashwini.
var lords = []element.Pair{
	{"Ketu", "केतु"}, {"Shukra", "शुक्र"}, {"Surya", "सूर्य"}, {"Chandra", "चन्द्र"}, {"Mangala", "मंगल"},
	{"Rahu", "राहु"}, {"Guru", "बृहस्पति"}, {"Shani", "शनि"}, {"Budha", "बुध"},
}

var years = []float64{7, 20, 6, 10, 7, 18, 16, 19, 17}

const (
	cycle = 120.0
	// A dasha year is taken as 365.25 days. Other conventions exist and move
	// later periods by months.
	year = 365.25 * 24 * float64(time.Hour)
)

// Vimshottari lists the nine mahadashas from the one running at birth. moon is
// the Moon's place counted in nakshatras from 0 Ashwini. The first period keeps
// only what is left after birth.
func Vimshottari(moon float64, birth time.Time) []Dasha {
	whole, gone := math.Modf(moon)
	first := int(whole) % len(lords)
	// Instants are offsets in years from the birth.
	at := func(y float64) time.Time { return birth.Add(time.Duration(y * year)).Truncate(time.Second) }
	start := -gone * years[first]
	out := make([]Dasha, len(lords))
	for i := range out {
		lord := (first + i) % len(lords)
		end := start + years[lord]
		d := Dasha{Period: Period{element.Named(lords, lord+1), at(math.Max(start, 0)), at(end)}}
		sub := start
		for j := range lords {
			k := (lord + j) % len(lords)
			next := sub + years[lord]*years[k]/cycle
			if next > 1e-9 {
				d.Antar = append(d.Antar, Period{element.Named(lords, k+1), at(math.Max(sub, 0)), at(next)})
			}
			sub = next
		}
		out[i], start = d, end
	}
	return out
}
