package kundali

import (
	"context"
	"slices"
	"time"

	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/nakshatra"
	"nepali-panchanga-be/internal/modules/panchanga"
	"nepali-panchanga-be/internal/modules/rashi"
)

// Ashtakoota matching of two birth Moons, out of 36 gunas, by the tables in
// common North Indian use. Traditions differ in places, and the exceptions that
// cancel a dosha are not applied.

// MoonSign is where the Moon stood at a birth, by the Surya Siddhanta.
type MoonSign struct {
	Rashi     element.Name `json:"rashi"`
	Nakshatra element.Name `json:"nakshatra"`
	Pada      int          `json:"pada"`

	sign, star int // 0-based
	degree     float64
}

// MoonAt places a sidereal Moon longitude, in degrees from 0 Mesha.
func MoonAt(longitude float64) MoonSign {
	star := int(longitude/nakshatra.Kind.Degrees) % 27
	sign := int(longitude/30) % 12
	return MoonSign{
		Rashi: rashi.Moon.Label(sign).Name, Nakshatra: nakshatra.Kind.Label(star).Name,
		Pada: int(longitude/(nakshatra.Kind.Degrees/4))%4 + 1,
		sign: sign, star: star, degree: longitude - float64(sign)*30,
	}
}

// Koota is one of the eight tests. Groom and Bride are what was compared.
type Koota struct {
	element.Name
	Groom  element.Name `json:"groom"`
	Bride  element.Name `json:"bride"`
	Points float64      `json:"points"`
	Max    float64      `json:"max"`
}

// Milan is the match of a bride and groom.
type Milan struct {
	Groom  MoonSign `json:"groom"`
	Bride  MoonSign `json:"bride"`
	Kootas []Koota  `json:"kootas"`
	Total  float64  `json:"total"`
	Max    float64  `json:"max"`
	// Minimum is the total traditionally asked of a match.
	Minimum float64 `json:"minimum"`
	// Doshas names the Bhakoot and Nadi tests when they score nothing.
	Doshas []element.Name `json:"doshas"`
}

// CastMoon finds the birth Moon.
func CastMoon(ctx context.Context, service *panchanga.Service, birth time.Time, zone *time.Location) (MoonSign, error) {
	_, longitudes, err := service.Traditional(ctx, birth, zone)
	if err != nil {
		return MoonSign{}, err
	}
	return MoonAt(longitudes.Moon), nil
}

var (
	kootaNames = []element.Pair{{"Varna", "वर्ण"}, {"Vashya", "वश्य"}, {"Tara", "तारा"}, {"Yoni", "योनि"},
		{"Graha Maitri", "ग्रह मैत्री"}, {"Gana", "गण"}, {"Bhakoot", "भकूट"}, {"Nadi", "नाडी"}}

	varnaNames = []element.Pair{{"Shudra", "शूद्र"}, {"Vaishya", "वैश्य"}, {"Kshatriya", "क्षत्रिय"}, {"Brahmin", "ब्राह्मण"}}
	// The rank of each rashi's varna, from Mesha.
	varnaOfSign = [12]int{2, 1, 0, 3, 2, 1, 0, 3, 2, 1, 0, 3}

	vashyaNames  = []element.Pair{{"Chatushpada", "चतुष्पद"}, {"Manava", "मानव"}, {"Jalachara", "जलचर"}, {"Vanachara", "वनचर"}, {"Keeta", "कीट"}}
	vashyaPoints = [5][5]float64{
		{2, 1, 1, 0, 1},
		{1, 2, .5, 0, 1},
		{1, .5, 2, 1, 1},
		{0, 0, 1, 2, 0},
		{1, 1, 1, 0, 2},
	}

	yoniNames = []element.Pair{{"Horse", "अश्व"}, {"Elephant", "गज"}, {"Sheep", "मेष"}, {"Serpent", "सर्प"},
		{"Dog", "श्वान"}, {"Cat", "मार्जार"}, {"Rat", "मूषक"}, {"Cow", "गौ"}, {"Buffalo", "महिष"}, {"Tiger", "व्याघ्र"},
		{"Deer", "मृग"}, {"Monkey", "वानर"}, {"Mongoose", "नकुल"}, {"Lion", "सिंह"}}
	// The yoni of each nakshatra, from Ashwini.
	yoniOfStar = [27]int{0, 1, 2, 3, 3, 4, 5, 2, 5, 6, 6, 7, 8, 9, 8, 9, 10, 10, 4, 11, 12, 11, 13, 0, 13, 7, 1}
	yoniPoints = [14][14]float64{
		{4, 2, 2, 3, 2, 2, 2, 1, 0, 1, 3, 3, 2, 1},
		{2, 4, 3, 3, 2, 2, 2, 2, 3, 1, 2, 3, 2, 0},
		{2, 3, 4, 2, 1, 2, 1, 3, 3, 1, 2, 0, 3, 1},
		{3, 3, 2, 4, 2, 1, 1, 1, 1, 2, 2, 2, 0, 2},
		{2, 2, 1, 2, 4, 2, 1, 2, 2, 1, 0, 2, 1, 1},
		{2, 2, 2, 1, 2, 4, 0, 2, 2, 1, 3, 3, 2, 1},
		{2, 2, 1, 1, 1, 0, 4, 2, 2, 2, 2, 2, 1, 2},
		{1, 2, 3, 1, 2, 2, 2, 4, 3, 0, 3, 2, 2, 1},
		{0, 3, 3, 1, 2, 2, 2, 3, 4, 1, 2, 2, 2, 1},
		{1, 1, 1, 2, 1, 1, 2, 0, 1, 4, 1, 1, 2, 1},
		{3, 2, 2, 2, 0, 3, 2, 3, 2, 1, 4, 2, 2, 1},
		{3, 3, 0, 2, 2, 3, 2, 2, 2, 1, 2, 4, 3, 2},
		{2, 2, 3, 0, 1, 2, 1, 2, 2, 2, 2, 3, 4, 2},
		{1, 0, 1, 2, 1, 1, 2, 1, 1, 1, 1, 2, 2, 4},
	}

	// The lords: Sun, Moon, Mars, Mercury, Jupiter, Venus, Saturn.
	lordNames = []element.Pair{{"Surya", "सूर्य"}, {"Chandra", "चन्द्र"}, {"Mangala", "मङ्गल"}, {"Budha", "बुध"},
		{"Guru", "बृहस्पति"}, {"Shukra", "शुक्र"}, {"Shani", "शनि"}}
	lordOfSign = [12]int{2, 5, 3, 1, 0, 3, 5, 2, 4, 6, 6, 4}
	// How each lord (row) regards the others: 1 friend, 0 neutral, -1 enemy.
	regard = [7][7]int{
		{1, 1, 1, 0, 1, -1, -1},
		{1, 1, 0, 1, 0, 0, 0},
		{1, 1, 1, -1, 1, 0, 0},
		{1, -1, 0, 1, 0, 1, 0},
		{1, 1, 1, -1, 1, -1, 0},
		{-1, -1, 0, 1, 0, 1, 1},
		{-1, -1, -1, 1, 0, 1, 1},
	}

	ganaNames  = []element.Pair{{"Deva", "देव"}, {"Manushya", "मनुष्य"}, {"Rakshasa", "राक्षस"}}
	ganaOfStar = [27]int{0, 1, 2, 1, 0, 1, 0, 0, 2, 2, 1, 1, 0, 2, 0, 2, 0, 2, 2, 1, 1, 0, 2, 2, 1, 1, 0}
	ganaPoints = [3][3]float64{{6, 6, 0}, {5, 6, 0}, {1, 0, 6}} // [groom][bride]

	nadiNames = []element.Pair{{"Adi", "आदि"}, {"Madhya", "मध्य"}, {"Antya", "अन्त्य"}}
	nadiOrder = [6]int{0, 1, 2, 2, 1, 0}

	taraNames = []element.Pair{{"Janma", "जन्म"}, {"Sampat", "सम्पत्"}, {"Vipat", "विपत्"}, {"Kshema", "क्षेम"},
		{"Pratyari", "प्रत्यरि"}, {"Sadhaka", "साधक"}, {"Vadha", "वध"}, {"Mitra", "मित्र"}, {"Ati Mitra", "अति मित्र"}}
)

// vashyaOf is the group of the Moon's sign; Dhanu and Makara change half way.
func vashyaOf(moon MoonSign) int {
	switch moon.sign {
	case 0, 1:
		return 0
	case 3, 11:
		return 2
	case 4:
		return 3
	case 7:
		return 4
	case 8:
		if moon.degree < 15 {
			return 1
		}
		return 0
	case 9:
		if moon.degree < 15 {
			return 0
		}
		return 2
	}
	return 1
}

// maitri scores how two sign lords regard each other.
func maitri(first, second int) float64 {
	if first == second {
		return 5
	}
	low, high := regard[first][second], regard[second][first]
	low, high = min(low, high), max(low, high)
	switch {
	case low == 1:
		return 5
	case low == 0 && high == 1:
		return 4
	case low == 0 && high == 0:
		return 3
	case low == -1 && high == 1:
		return 1
	case low == -1 && high == 0:
		return .5
	}
	return 0
}

// tara is which of the nine taras the star "to" is, counted from "from".
func tara(from, to int) int { return (to - from + 27) % 27 % 9 }

// Match scores the eight kootas.
func Match(groom, bride MoonSign) Milan {
	milan := Milan{Groom: groom, Bride: bride, Max: 36, Minimum: 18, Doshas: []element.Name{}}
	add := func(names []element.Pair, groomValue, brideValue int, points, maximum float64) {
		milan.Kootas = append(milan.Kootas, Koota{
			Name: element.Named(kootaNames, len(milan.Kootas)+1), Groom: element.Named(names, groomValue+1),
			Bride: element.Named(names, brideValue+1), Points: points, Max: maximum,
		})
		milan.Total += points
	}
	score := func(good bool, points float64) float64 {
		if good {
			return points
		}
		return 0
	}

	add(varnaNames, varnaOfSign[groom.sign], varnaOfSign[bride.sign], score(varnaOfSign[groom.sign] >= varnaOfSign[bride.sign], 1), 1)
	add(vashyaNames, vashyaOf(groom), vashyaOf(bride), vashyaPoints[vashyaOf(groom)][vashyaOf(bride)], 2)

	// Each is the tara of that person counted from the other; 3rd, 5th and 7th are bad.
	groomTara, brideTara := tara(bride.star, groom.star), tara(groom.star, bride.star)
	good := func(value int) bool { return !slices.Contains([]int{2, 4, 6}, value) }
	add(taraNames, groomTara, brideTara, score(good(groomTara), 1.5)+score(good(brideTara), 1.5), 3)

	add(yoniNames, yoniOfStar[groom.star], yoniOfStar[bride.star], yoniPoints[yoniOfStar[groom.star]][yoniOfStar[bride.star]], 4)
	add(lordNames, lordOfSign[groom.sign], lordOfSign[bride.sign], maitri(lordOfSign[groom.sign], lordOfSign[bride.sign]), 5)
	add(ganaNames, ganaOfStar[groom.star], ganaOfStar[bride.star], ganaPoints[ganaOfStar[groom.star]][ganaOfStar[bride.star]], 6)

	// Signs 2/12, 5/9 or 6/8 from each other are Bhakoot dosha.
	apart := (groom.sign - bride.sign + 12) % 12
	bhakoot := score(!slices.Contains([]int{1, 11, 4, 8, 5, 7}, apart), 7)
	milan.Kootas = append(milan.Kootas, Koota{Name: element.Named(kootaNames, 7), Groom: groom.Rashi, Bride: bride.Rashi, Points: bhakoot, Max: 7})
	milan.Total += bhakoot

	groomNadi, brideNadi := nadiOrder[groom.star%6], nadiOrder[bride.star%6]
	add(nadiNames, groomNadi, brideNadi, score(groomNadi != brideNadi, 8), 8)

	for _, koota := range milan.Kootas[6:] {
		if koota.Points == 0 {
			milan.Doshas = append(milan.Doshas, koota.Name)
		}
	}
	return milan
}
