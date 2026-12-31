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
	// Filled by Analyse: the BS dates, the ages in completed years, and whether
	// it is running now.
	StartBS  string `json:"start_bs,omitempty"`
	EndBS    string `json:"end_bs,omitempty"`
	StartAge int    `json:"start_age"`
	EndAge   int    `json:"end_age"`
	Current  bool   `json:"current"`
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
		d := Dasha{Period: Period{Name: element.Named(lords, lord+1), Start: at(math.Max(start, 0)), End: at(end)}}
		sub := start
		for j := range lords {
			k := (lord + j) % len(lords)
			next := sub + years[lord]*years[k]/cycle
			if next > 1e-9 {
				d.Antar = append(d.Antar, Period{Name: element.Named(lords, k+1), Start: at(math.Max(sub, 0)), End: at(next)})
			}
			sub = next
		}
		out[i], start = d, end
	}
	return out
}

// The eight yoginis in order; each rules as many years as its number.
var yoginis = []element.Pair{
	{"Mangala", "मंगला"}, {"Pingala", "पिंगला"}, {"Dhanya", "धान्या"}, {"Bhramari", "भ्रामरी"},
	{"Bhadrika", "भद्रिका"}, {"Ulka", "उल्का"}, {"Siddha", "सिद्धा"}, {"Sankata", "संकटा"},
}

// periods lists count periods from the one running at birth, lord first, of
// which the part gone has already passed.
func periods(names []element.Pair, length []float64, first int, gone float64, count int, birth time.Time) []Period {
	at := func(y float64) time.Time { return birth.Add(time.Duration(y * year)).Truncate(time.Second) }
	start := -gone * length[first]
	out := make([]Period, count)
	for i := range out {
		k := (first + i) % len(names)
		end := start + length[k]
		out[i] = Period{Name: element.Named(names, k+1), Start: at(math.Max(start, 0)), End: at(end)}
		start = end
	}
	return out
}

// Yogini lists three rounds of the 36-year Yogini dasha. The yogini at birth is
// the nakshatra's number plus three, counted in eights.
func Yogini(moon float64, birth time.Time) []Period {
	whole, gone := math.Modf(moon)
	return periods(yoginis, []float64{1, 2, 3, 4, 5, 6, 7, 8}, (int(whole)+3)%8, gone, 24, birth)
}

// Tribhagi lists the Vimshottari periods at two thirds of their length, 80
// years a round, over two rounds.
func Tribhagi(moon float64, birth time.Time) []Period {
	whole, gone := math.Modf(moon)
	shorter := make([]float64, len(years))
	for i, y := range years {
		shorter[i] = y * 2 / 3
	}
	return periods(lords, shorter, int(whole)%len(lords), gone, 18, birth)
}
