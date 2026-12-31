package kundali

import (
	"math"
	"time"
)

// Shadbala and bhava bala in virupas (60 to a rupa), after BPHS as laid out in
// B. V. Raman's Graha and Bhava Balas, with these simplifications:
//   - house cusps are equal, from the lagna's degree;
//   - the year and month lords are those of the weekday the BS year and month
//     began on;
//   - cheshta bala uses mean longitudes of date;
//   - planetary war (yuddha bala) is not counted;
//   - Chandra, Budha, Guru and Shukra are counted benefic.
type Balas struct {
	Sthana     float64 `json:"sthana"`
	Dig        float64 `json:"dig"`
	Kala       float64 `json:"kala"`
	Cheshta    float64 `json:"cheshta"`
	Naisargika float64 `json:"naisargika"`
	Drik       float64 `json:"drik"`
	Total      float64 `json:"total"`
	// Required is the least total that makes the graha strong.
	Required float64 `json:"required"`
	Ratio    float64 `json:"ratio"`
}

type Bhava struct {
	House int     `json:"house"`
	Lord  float64 `json:"lord"`
	Dig   float64 `json:"dig"`
	Drik  float64 `json:"drik"`
	Total float64 `json:"total"`
}

type Strength struct {
	Grahas [seven]Balas `json:"grahas"` // Surya to Shani
	Bhavas [12]Bhava    `json:"bhavas"`
}

var (
	naisargika = [seven]float64{60, 51.43, 17.14, 25.71, 34.29, 42.86, 8.57}
	required   = [seven]float64{390, 360, 300, 420, 390, 330, 300}
	benefic    = [seven]bool{moon: true, mercury: true, jupiter: true, venus: true}
	// The planetary hours run in this order; a day starts with its own lord.
	horaOrder   = [seven]int{sun, venus, mercury, moon, saturn, jupiter, mars}
	weekdayLord = [seven]int{sun, moon, mars, mercury, jupiter, venus, saturn}
)

// apart is the shorter arc between two longitudes.
func apart(a, b float64) float64 { return math.Abs(math.Remainder(a-b, 360)) }

// aspect is how strongly the graha at one longitude looks at another, 0 to 60
// and more for the special aspects of Mangala, Guru and Shani.
func aspect(g int, from, to float64) float64 {
	d := math.Mod(to-from+360, 360)
	var v float64
	switch {
	case d >= 30 && d < 60:
		v = (d - 30) / 2
	case d >= 60 && d < 90:
		v = d - 45
	case d >= 90 && d < 120:
		v = (120-d)/2 + 30
	case d >= 120 && d < 150:
		v = 150 - d
	case d >= 150 && d < 180:
		v = (d - 150) * 2
	case d >= 180 && d < 300:
		v = (300 - d) / 2
	}
	within := func(a, b float64) bool { return d >= a && d < a+30 || d >= b && d < b+30 }
	switch {
	case g == saturn && within(60, 270):
		v += 45
	case g == jupiter && within(120, 240):
		v += 30
	case g == mars && within(90, 210):
		v += 15
	}
	return v
}

// drishti is a quarter of what the benefics give a point, less the malefics.
func drishti(k Kundali, to float64, skip int) float64 {
	var sum float64
	for g := range seven {
		if g == skip {
			continue
		}
		v := aspect(g, k.Grahas[g].Longitude, to)
		if !benefic[g] {
			v = -v
		}
		sum += v
	}
	return sum / 4
}

func sthana(k Kundali, g int, signs [seven]int) float64 {
	p := k.Grahas[g]
	v := apart(p.Longitude, exaltation[g]+180) / 3
	// Saptavargaja: the dignity in seven divisions, moolatrikona in the first only.
	points := [...]float64{30, 45, 30, 22.5, 15, 7.5, 3.75, 1.875, 1.875}
	for _, n := range []int{1, 2, 3, 7, 9, 12, 30} {
		sign := vargaSign(p.Longitude, n)
		degree := -1.0
		if n == 1 {
			degree = p.Degree
		}
		d := dignity(signs, g, sign, degree)
		// Exaltation and debilitation are counted by uccha bala, not here.
		if d == 1 || d == 9 {
			switch lord := signLords[sign]; {
			case lord == g:
				d = 3
			default:
				d = 6 - friendship(signs, g, lord)
			}
		}
		v += points[d-1]
	}
	// Chandra and Shukra gain in even signs, the rest in odd ones.
	even := g == moon || g == venus
	for _, sign := range []int{vargaSign(p.Longitude, 1), vargaSign(p.Longitude, 9)} {
		if (sign%2 == 1) == even {
			v += 15
		}
	}
	switch (p.House - 1) % 3 {
	case 0:
		v += 60
	case 1:
		v += 30
	default:
		v += 15
	}
	// Male grahas in the first third of a sign, neutral in the second, female in
	// the third.
	third := [seven]int{sun: 0, moon: 2, mars: 0, mercury: 1, jupiter: 0, venus: 2, saturn: 1}
	if int(p.Degree/10) == third[g] {
		v += 15
	}
	return v
}

// Mean tropical longitudes of date: at J2000 and degrees a century.
var mean = map[int][2]float64{
	sun: {280.466457, 36000.7698278}, mars: {355.433, 19141.6964471}, mercury: {252.250906, 149474.0722491},
	jupiter: {34.351519, 3036.3027748}, venus: {181.979801, 58519.2130302}, saturn: {50.077444, 1223.5110686},
}

func meanLongitude(g int, jd float64) float64 {
	m := mean[g]
	return math.Mod(m[0]+m[1]*(jd-2451545)/36525, 360)
}

// declination of an ecliptic point, north positive.
func declination(tropical float64) float64 {
	const obliquity = 23.44
	rad := math.Pi / 180
	return math.Asin(math.Sin(obliquity*rad)*math.Sin(tropical*rad)) / rad
}

func ayanaBala(g int, tropical float64) float64 {
	north := declination(tropical)
	switch g {
	case moon, saturn:
		north = -north
	case mercury:
		north = math.Abs(north)
	}
	return (24 + north) / 48 * 60
}

func paksha(k Kundali, g int) float64 {
	elongation := apart(k.Grahas[moon].Longitude, k.Grahas[sun].Longitude) / 3
	if !benefic[g] {
		return 60 - elongation
	}
	return elongation
}

func kala(k Kundali, g int, c Calendar) float64 {
	// Noon is midway between sunrise and sunset; midnight twelve hours from it.
	noon := k.Sunrise.Add(k.Sunset.Sub(k.Sunrise) / 2)
	fromNoon := math.Abs(math.Remainder(k.Birth.Sub(noon).Hours(), 24))
	var v float64
	switch g {
	case mercury:
		v = 60
	case moon, mars, saturn:
		v = 5 * fromNoon
	default:
		v = 60 - 5*fromNoon
	}
	if g == moon {
		v += 2 * paksha(k, g)
	} else {
		v += paksha(k, g)
	}
	day := k.Birth.Before(k.Sunset)
	start, length := k.Sunrise, k.Sunset.Sub(k.Sunrise)
	thirds := [3]int{mercury, sun, saturn}
	if !day {
		start, length = k.Sunset, k.Sunrise.Add(24*time.Hour).Sub(k.Sunset)
		thirds = [3]int{moon, venus, mars}
	}
	if part := min(int(3*k.Birth.Sub(start)/length), 2); g == jupiter || g == thirds[part] {
		v += 60
	}
	weekday := k.Vara.ID - 1
	first := 0
	for i, lord := range horaOrder {
		if lord == weekdayLord[weekday] {
			first = i
		}
	}
	hora := horaOrder[(first+int(k.Birth.Sub(k.Sunrise).Hours()))%seven]
	for _, held := range []struct {
		lord   int
		points float64
	}{{weekdayLord[c.YearStart], 15}, {weekdayLord[c.MonthStart], 30}, {weekdayLord[weekday], 45}, {hora, 60}} {
		if held.lord == g {
			v += held.points
		}
	}
	ayana := ayanaBala(g, k.Grahas[g].Longitude+k.ayanamsa)
	if g == sun {
		ayana *= 2
	}
	return v + ayana
}

// cheshta is the strength of motion: greatest when a graha is retrograde.
func cheshta(k Kundali, g int) float64 {
	tropical := k.Grahas[g].Longitude + k.ayanamsa
	switch g {
	case sun:
		return ayanaBala(g, tropical)
	case moon:
		return paksha(k, g)
	}
	average, apogee := meanLongitude(g, k.julian), meanLongitude(sun, k.julian)
	// For Budha and Shukra the mean Sun is the mean place and their own mean
	// longitude is the seeghrocca.
	if g == mercury || g == venus {
		average, apogee = apogee, average
	}
	middle := average + math.Remainder(tropical-average, 360)/2
	return apart(apogee, middle) / 3
}

func strength(k Kundali, c Calendar) Strength {
	var signs [seven]int
	for i := range signs {
		signs[i] = k.Grahas[i].Rashi.ID - 1
	}
	round := func(v float64) float64 { return math.Round(v*100) / 100 }
	lagna := k.Lagna.Longitude
	// The house where each graha has no directional strength.
	weak := [seven]float64{sun: 90, moon: 270, mars: 90, mercury: 180, jupiter: 180, venus: 270, saturn: 0}
	var out Strength
	for g := range seven {
		b := Balas{
			Sthana: sthana(k, g, signs), Dig: apart(k.Grahas[g].Longitude, lagna+weak[g]) / 3,
			Kala: kala(k, g, c), Cheshta: cheshta(k, g), Naisargika: naisargika[g],
			Drik: drishti(k, k.Grahas[g].Longitude, g),
		}
		b.Total = b.Sthana + b.Dig + b.Kala + b.Cheshta + b.Naisargika + b.Drik
		b.Required, b.Ratio = required[g], round(b.Total/required[g])
		for _, v := range []*float64{&b.Sthana, &b.Dig, &b.Kala, &b.Cheshta, &b.Drik, &b.Total} {
			*v = round(*v)
		}
		out.Grahas[g] = b
	}
	for i := range out.Bhavas {
		cusp := math.Mod(lagna+float64(i)*30, 360)
		sign, degree := int(cusp/30), math.Mod(cusp, 30)
		// The house in which a sign of this kind is strongest.
		strongest := 0 // human signs: the first
		switch {
		case sign == 3 || sign == 11 || sign == 9 && degree >= 15: // water
			strongest = 3
		case sign == 7: // Vrischika
			strongest = 6
		case sign == 0 || sign == 1 || sign == 4 || sign == 9 || sign == 8 && degree >= 15: // four-footed
			strongest = 9
		}
		steps := (i - strongest + 12) % 12
		h := Bhava{
			House: i + 1, Lord: out.Grahas[signLords[sign]].Total,
			Dig: 60 - 10*float64(min(steps, 12-steps)), Drik: round(drishti(k, cusp, -1)),
		}
		h.Total = round(h.Lord + h.Dig + h.Drik)
		out.Bhavas[i] = h
	}
	return out
}
