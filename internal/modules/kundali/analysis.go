package kundali

import (
	"math"
	"slices"
	"time"

	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/rashi"
)

// The classical rules used here are Parashara's (Brihat Parashara Hora Shastra)
// with Jaimini's seven chara karakas. They should be checked by someone who
// practises them before being relied on. Only Surya to Shani take part unless
// said otherwise; they are indexed 0 to 6, in the order of Kundali.Grahas.
const (
	sun = iota
	moon
	mars
	mercury
	jupiter
	venus
	saturn
	seven
)

// Lord of each sign, Mesha first.
var signLords = [12]int{mars, venus, mercury, moon, sun, mercury, venus, mars, jupiter, saturn, saturn, jupiter}

// Sidereal degrees of each graha's deepest exaltation.
var exaltation = [seven]float64{10, 33, 298, 165, 95, 357, 200}

// moolatrikona is the sign and the degrees of it where a graha is in its root
// triangle.
var moolatrikona = [seven]struct {
	sign     int
	from, to float64
}{{4, 0, 20}, {1, 3, 30}, {0, 0, 12}, {5, 15, 20}, {8, 0, 10}, {6, 0, 15}, {10, 0, 20}}

// natural friendship of the row with the column: 1 friend, 0 equal, -1 enemy.
var natural = [seven][seven]int{
	sun:     {0, 1, 1, 0, 1, -1, -1},
	moon:    {1, 0, 0, 1, 0, 0, 0},
	mars:    {1, 1, 0, -1, 1, 0, 0},
	mercury: {1, -1, 0, 0, 0, 1, 0},
	jupiter: {1, 1, 1, -1, 0, -1, 0},
	venus:   {-1, -1, 0, 1, 0, 0, 1},
	saturn:  {-1, -1, -1, 1, 0, 1, 0},
}

var (
	karakaNames = []element.Pair{
		{"Atmakaraka", "आत्मकारक"}, {"Amatyakaraka", "अमात्यकारक"}, {"Bhratrikaraka", "भ्रातृकारक"},
		{"Matrikaraka", "मातृकारक"}, {"Putrakaraka", "पुत्रकारक"}, {"Jnatikaraka", "ज्ञातिकारक"}, {"Darakaraka", "दारकारक"},
	}
	avasthaNames = []element.Pair{{"Bala", "बाल"}, {"Kumara", "कुमार"}, {"Yuva", "युवा"}, {"Vriddha", "वृद्ध"}, {"Mrita", "मृत"}}
	dignityNames = []element.Pair{
		{"Exalted", "उच्च"}, {"Moolatrikona", "मूलत्रिकोण"}, {"Own sign", "स्वगृही"}, {"Great friend", "अधिमित्र"},
		{"Friend", "मित्र"}, {"Neutral", "सम"}, {"Enemy", "शत्रु"}, {"Great enemy", "अधिशत्रु"}, {"Debilitated", "नीच"},
	}
)

// friendship is the fivefold relation of a graha with another, -2 to 2: the
// natural one and the one of their places in this chart.
func friendship(signs [seven]int, of, with int) int {
	temporary := -1
	if h := house(signs[with], signs[of]); h >= 2 && h <= 4 || h >= 10 {
		temporary = 1
	}
	return natural[of][with] + temporary
}

// dignity is the 1-based entry of dignityNames for graha g in a sign. degree is
// its place in that sign, or negative in a varga, where only the sign counts.
// signs are the birth chart's.
func dignity(signs [seven]int, g, sign int, degree float64) int {
	exalted := int(exaltation[g] / 30)
	root := moolatrikona[g]
	switch {
	case sign == (exalted+6)%12:
		return 9
	case degree >= 0 && sign == root.sign && degree >= root.from && degree < root.to:
		return 2
	// The Moon and Budha share their exaltation sign with their root triangle.
	case sign == exalted:
		return 1
	case signLords[sign] == g:
		return 3
	}
	return 6 - friendship(signs, g, signLords[sign])
}

// The sixteen vargas of Parashara.
var divisions = []int{1, 2, 3, 4, 7, 9, 10, 12, 16, 20, 24, 27, 30, 40, 45, 60}

// vargaSign is the sign, 0 for Mesha, of a longitude in division n.
func vargaSign(longitude float64, n int) int {
	sign, degree := int(longitude/30)%12, math.Mod(longitude, 30)
	part := int(degree * float64(n) / 30)
	odd := sign%2 == 0 // Mesha is the first, an odd sign
	quality := sign % 3
	from := func(start int) int { return (start + part) % 12 }
	byQuality := func(movable, fixed, dual int) int { return from([3]int{movable, fixed, dual}[quality]) }
	byParity := func(ifOdd, ifEven int) int {
		if odd {
			return from(ifOdd)
		}
		return from(ifEven)
	}
	switch n {
	case 2:
		if odd == (part == 0) {
			return 4
		}
		return 3
	case 3:
		return (sign + 4*part) % 12
	case 4:
		return (sign + 3*part) % 12
	case 7:
		return byParity(sign, sign+6)
	case 9:
		return navamsaSign(longitude)
	case 10:
		return byParity(sign, sign+8)
	case 12, 60:
		return from(sign)
	case 16:
		return byQuality(0, 4, 8)
	case 20:
		return byQuality(0, 8, 4)
	case 24:
		return byParity(4, 3)
	case 27:
		return int(longitude*27/30) % 12
	case 30:
		ends, signs := []float64{5, 10, 18, 25, 30}, []int{0, 10, 8, 2, 6}
		if !odd {
			ends, signs = []float64{5, 12, 20, 25, 30}, []int{1, 5, 11, 9, 7}
		}
		return signs[slices.IndexFunc(ends, func(end float64) bool { return degree < end })]
	case 40:
		return byParity(0, 6)
	case 45:
		return byQuality(0, 4, 8)
	}
	return sign
}

// State is what is said of one graha beyond its place.
type State struct {
	ID int `json:"id"`
	// Karaka is the Jaimini chara karaka; the nodes have none.
	Karaka  *element.Name `json:"karaka"`
	Avastha element.Name  `json:"avastha"` // baladi, by degree
	// Dignity is nil for the nodes.
	Dignity *element.Name `json:"dignity"`
	Owns    []int         `json:"owns"` // houses whose sign it rules
}

// Varga places the lagna and the nine grahas, in that order, in one division.
type Varga struct {
	Division int            `json:"division"`
	Signs    []element.Name `json:"signs"`
}

// states describes every graha. points are the lagna and the grahas.
func states(k Kundali) []State {
	var signs [seven]int
	for i := range signs {
		signs[i] = k.Grahas[i].Rashi.ID - 1
	}
	// The graha furthest into its sign is the atmakaraka, and so on down.
	order := []int{sun, moon, mars, mercury, jupiter, venus, saturn}
	slices.SortStableFunc(order, func(a, b int) int {
		if k.Grahas[a].Degree > k.Grahas[b].Degree {
			return -1
		}
		return 1
	})
	out := make([]State, len(k.Grahas))
	for i, g := range k.Grahas {
		sign, step := g.Rashi.ID-1, int(g.Degree/6)
		if sign%2 == 1 {
			step = 4 - step
		}
		s := State{ID: g.ID, Avastha: element.Named(avasthaNames, step+1), Owns: []int{}}
		if i < seven {
			karaka := element.Named(karakaNames, slices.Index(order, i)+1)
			held := element.Named(dignityNames, dignity(signs, i, sign, g.Degree))
			s.Karaka, s.Dignity = &karaka, &held
			for h := 1; h <= 12; h++ {
				if signLords[(k.Lagna.Rashi.ID-1+h-1)%12] == i {
					s.Owns = append(s.Owns, h)
				}
			}
		}
		out[i] = s
	}
	return out
}

func vargas(k Kundali) []Varga {
	out := make([]Varga, len(divisions))
	for i, n := range divisions {
		v := Varga{Division: n, Signs: []element.Name{rashi.Moon.Label(vargaSign(k.Lagna.Longitude, n)).Name}}
		for _, g := range k.Grahas {
			v.Signs = append(v.Signs, rashi.Moon.Label(vargaSign(g.Longitude, n)).Name)
		}
		out[i] = v
	}
	return out
}

// bhava is the house of a longitude when the lagna's degree is the middle of the
// first and every house spans 30 degrees.
func bhava(longitude, lagna float64) int {
	return int(math.Mod(longitude-lagna+15+720, 360)/30) + 1
}

// Calendar is what an analysis needs to know from the calendar.
type Calendar struct {
	Now time.Time
	// BS writes an instant's civil date; empty outside the calendar's years.
	BS func(time.Time) string
	// The first days of the birth's BS year and month.
	YearStart, MonthStart time.Weekday
}

// Analysis is what follows from the placements.
type Analysis struct {
	Grahas       []State      `json:"grahas"`
	Bhava        []int        `json:"bhava"` // each graha's house in the bhava chart
	Vargas       []Varga      `json:"vargas"`
	Ashtakavarga Ashtakavarga `json:"ashtakavarga"`
	Strength     Strength     `json:"strength"`
}

// Analyse works out the analysis of a cast chart, and writes on every dasha
// period its BS dates, the ages it spans and whether it is running.
func (k *Kundali) Analyse(c Calendar) Analysis {
	note := func(p *Period) {
		age := func(at time.Time) int { return int(float64(at.Sub(k.Birth))/year + 1e-6) }
		p.StartBS, p.EndBS = c.BS(p.Start.In(k.Birth.Location())), c.BS(p.End.In(k.Birth.Location()))
		p.StartAge, p.EndAge = age(p.Start), age(p.End)
		p.Current = !c.Now.Before(p.Start) && c.Now.Before(p.End)
	}
	for _, dashas := range [][]Dasha{k.Dashas, k.DashasUncut} {
		for i := range dashas {
			note(&dashas[i].Period)
			for j := range dashas[i].Antar {
				note(&dashas[i].Antar[j])
			}
		}
	}
	for _, periods := range [][]Period{k.Tribhagi, k.TribhagiUncut, k.Yogini, k.YoginiUncut} {
		for i := range periods {
			note(&periods[i])
		}
	}
	out := Analysis{Grahas: states(*k), Vargas: vargas(*k), Ashtakavarga: ashtakavarga(*k), Strength: strength(*k, c)}
	for _, g := range k.Grahas {
		out.Bhava = append(out.Bhava, bhava(g.Longitude, k.Lagna.Longitude))
	}
	return out
}
