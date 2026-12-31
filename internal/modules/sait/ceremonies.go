package sait

import "slices"

// Planets by graha id less one, as Sky.Planets holds them.
const (
	surya = iota
	chandra
	mangala
	budha
	guru
	shukra
	shani
	rahu
	ketu
)

// Dosha is something that spoils a nakshatra for a ceremony.
type dosha int

const (
	yutiCruel  dosha = 1 << iota // a cruel graha stands in it
	yutiGentle                   // a gentle graha stands in it
	vedhaCruel                   // a cruel graha stands in the nakshatra paired with it
	vedhaGentle
	lattaSurya // a graha "kicks" it from a fixed distance
	lattaGuru
	lattaBudha
	lattaRahu
)

// vedha pairs, each nakshatra with the one that pierces it.
var vedha = map[int]int{
	1: 12, 12: 1, 2: 17, 17: 2, 3: 16, 16: 3, 4: 28, 5: 21, 21: 5, 6: 20, 20: 6, 7: 19, 19: 7,
	8: 18, 18: 8, 9: 23, 23: 9, 10: 22, 22: 10, 13: 26, 26: 13, 14: 25, 25: 14, 15: 24, 24: 15,
}

func doshas(planets [9]int, nakshatra int) (out dosha) {
	paired := vedha[nakshatra]
	for g, at := range planets {
		cruel := g == surya || g == mangala || g == shani || g == rahu || g == ketu
		gentle := g == budha || g == guru || g == shukra
		switch {
		case cruel && at == nakshatra:
			out |= yutiCruel
		case gentle && at == nakshatra:
			out |= yutiGentle
		}
		switch {
		case cruel && at == paired:
			out |= vedhaCruel
		case gentle && at == paired:
			out |= vedhaGentle
		}
	}
	for _, latta := range []struct {
		graha, ahead int
		is           dosha
	}{{surya, 11, lattaSurya}, {guru, 5, lattaGuru}, {budha, -6, lattaBudha}, {rahu, -8, lattaRahu}} {
		if (planets[latta.graha]-1+latta.ahead+27)%27+1 == nakshatra {
			out |= latta.is
		}
	}
	return out
}

// Ceremony is the rule for one occasion. A day is listed when it is open, its
// month, weekday and tithi are allowed, nothing bars the day, and one of its
// nakshatras is allowed, lasts long enough and is free of the doshas.
type Ceremony struct {
	ID         string
	Nakshatras []int
	Tithis     []int // 1 to 30
	Varas      []int
	Months     []int // BS months, which follow the Sun
	// DayOnly counts the nakshatra's hours up to sunset, not to the next sunrise.
	DayOnly  bool
	MinHours float64
	spoils   dosha
	// Days that are barred whole.
	chaturmas, darkEnd, sankranti, badYoga bool
	// Agreement is how much of a published panchanga the rule reproduced, in
	// per cent, on a year it had not been fitted to.
	Agreement int
}

var (
	weekdays     = []int{1, 2, 4, 5, 6}
	everyMonth   = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	usualTithis  = []int{1, 2, 3, 5, 6, 7, 8, 10, 11, 12, 13, 15, 16, 17, 18, 20, 21, 22, 23, 25, 26, 27, 28}
	allButAmavas = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29}
)

// Ceremonies are classical rules. Their sets were tuned against printed lists
// for BS 2082 and 2083, and Agreement is how they then did on 2081. Vehicle puja
// is the general vehicle muhurta, with no list to measure it against.
//
// From chudakarma on, the rules are the usual muhurta-shastra sets written from
// general knowledge. They are neither checked against a book nor measured, so
// their Agreement is 0.
var Ceremonies = []Ceremony{
	{ID: "vivah", Nakshatras: []int{4, 5, 10, 12, 13, 15, 17, 19, 21, 26, 27}, Tithis: allButAmavas,
		Varas: []int{1, 2, 3, 4, 5, 6, 7}, Months: []int{1, 2, 3, 8, 10, 11}, MinHours: 3,
		spoils: yutiCruel | vedhaCruel, chaturmas: true, darkEnd: true, Agreement: 52},
	{ID: "bratabandha", Nakshatras: []int{5, 7, 8, 9, 11, 13, 14, 15, 18, 19, 22, 23, 24, 25, 26, 27},
		Tithis: []int{2, 3, 5, 10, 11, 12, 17, 18, 20}, Varas: weekdays, Months: []int{1, 2, 3, 10, 11, 12}, DayOnly: true,
		spoils: yutiCruel | vedhaCruel | vedhaGentle | lattaSurya, chaturmas: true, sankranti: true, Agreement: 67},
	{ID: "pasni", Nakshatras: []int{1, 4, 5, 7, 8, 12, 13, 14, 15, 17, 21, 22, 23, 24, 26, 27},
		Tithis: []int{2, 3, 5, 7, 10, 13, 15, 17, 18, 20, 22, 25}, Varas: weekdays, Months: everyMonth, DayOnly: true, MinHours: 5,
		spoils: yutiCruel | vedhaCruel | vedhaGentle, Agreement: 46},
	{ID: "griha_pravesh", Nakshatras: []int{5, 12, 14, 21, 27}, Tithis: usualTithis, Varas: weekdays,
		Months: []int{1, 2, 10, 11}, DayOnly: true, MinHours: 5,
		spoils: yutiCruel | vedhaCruel | vedhaGentle | lattaGuru, chaturmas: true, darkEnd: true, badYoga: true, Agreement: 33},
	{ID: "griharambha", Nakshatras: []int{4, 5, 8, 14, 17, 23, 24}, Tithis: usualTithis, Varas: weekdays,
		Months: []int{1, 4, 5, 7, 8, 9, 11}, DayOnly: true, MinHours: 3,
		spoils: yutiCruel | yutiGentle | lattaBudha | lattaRahu, chaturmas: true, darkEnd: true, Agreement: 15},
	{ID: "business", Nakshatras: []int{1, 4, 5, 8, 12, 13, 14, 17, 21, 26, 27}, Tithis: usualTithis, Varas: weekdays,
		Months: everyMonth, DayOnly: true, MinHours: 5,
		spoils: yutiCruel | vedhaCruel | lattaBudha, darkEnd: true, Agreement: 64},
	{ID: "gadi_puja", Nakshatras: []int{1, 5, 7, 8, 13, 14, 15, 22, 23, 24, 27},
		Tithis: []int{2, 3, 5, 7, 10, 11, 13, 15, 17, 18, 20, 22, 25}, Varas: []int{2, 4, 5, 6},
		Months: everyMonth, DayOnly: true, MinHours: 3},
	{ID: "chudakarma", Nakshatras: []int{1, 5, 7, 8, 13, 14, 15, 18, 22, 23, 24, 27},
		Tithis: []int{2, 3, 5, 7, 10, 11, 13, 17, 18, 20}, Varas: []int{2, 4, 5, 6}, Months: []int{1, 2, 3, 10, 11},
		DayOnly: true, MinHours: 3, spoils: yutiCruel | vedhaCruel, chaturmas: true, sankranti: true},
	{ID: "vidyarambha", Nakshatras: []int{1, 6, 7, 8, 13, 14, 15, 17, 22, 27},
		Tithis: []int{2, 3, 5, 10, 11, 12, 17, 18, 20}, Varas: []int{1, 4, 5, 6}, Months: []int{1, 2, 3, 10, 11, 12},
		DayOnly: true, MinHours: 3, spoils: yutiCruel | vedhaCruel, chaturmas: true},
	{ID: "vastu_puja", Nakshatras: []int{1, 4, 5, 8, 12, 13, 14, 15, 17, 21, 22, 23, 24, 26, 27},
		Tithis: usualTithis, Varas: weekdays, Months: everyMonth, DayOnly: true, MinHours: 3,
		spoils: yutiCruel | vedhaCruel, darkEnd: true},
	{ID: "jirna_griha_pravesh", Nakshatras: []int{4, 5, 8, 12, 14, 15, 17, 21, 23, 24, 26, 27},
		Tithis: usualTithis, Varas: weekdays, Months: []int{1, 2, 4, 7, 8, 10, 11}, DayOnly: true, MinHours: 3,
		spoils: yutiCruel | vedhaCruel, darkEnd: true},
	{ID: "main_door", Nakshatras: []int{1, 4, 5, 8, 12, 13, 15, 21, 22, 26, 27},
		Tithis: usualTithis, Varas: weekdays, Months: everyMonth, DayOnly: true, MinHours: 3,
		spoils: yutiCruel | vedhaCruel, darkEnd: true},
	{ID: "cattle_shed", Nakshatras: []int{1, 7, 8, 13, 16, 18, 23, 24, 27},
		Tithis: []int{2, 3, 5, 6, 7, 10, 11, 12, 13, 15, 17, 18, 20, 21, 22, 25, 26, 27, 28}, Varas: weekdays,
		Months: everyMonth, DayOnly: true, MinHours: 3, spoils: yutiCruel | vedhaCruel},
	{ID: "lending", Nakshatras: []int{1, 5, 7, 8, 14, 15, 16, 17, 22, 23, 24, 27},
		Tithis: usualTithis, Varas: []int{2, 5, 6}, Months: everyMonth, DayOnly: true, MinHours: 3,
		spoils: yutiCruel | vedhaCruel, sankranti: true},
	{ID: "grain_store", Nakshatras: []int{1, 4, 5, 7, 8, 12, 13, 15, 17, 21, 22, 23, 24, 26, 27},
		Tithis: usualTithis, Varas: weekdays, Months: everyMonth, DayOnly: true, MinHours: 3,
		spoils: yutiCruel | vedhaCruel},
}

// Fits applies the rule to a day that is not blocked.
func (c Ceremony) Fits(s Sky) bool {
	if !slices.Contains(c.Months, s.Month) || !slices.Contains(c.Varas, s.Vara) || !slices.Contains(c.Tithis, s.Tithi) {
		return false
	}
	// Vishnu sleeps from Ashadh Shukla 11 to Kartik Shukla 11.
	asleep := (s.LunarMonth == 4 && s.Tithi >= 11) || (s.LunarMonth >= 5 && s.LunarMonth <= 7) || (s.LunarMonth == 8 && s.Tithi < 11)
	switch {
	case c.chaturmas && asleep,
		c.darkEnd && (s.Tithi >= 28 || s.Tithi == 1),
		c.sankranti && s.Sankranti,
		c.badYoga && slices.Contains([]int{1, 6, 9, 10, 13, 15, 17, 19, 27}, s.Yoga):
		return false
	}
	for _, n := range s.Nakshatras {
		hours := n.Hours
		if c.DayOnly {
			hours = n.DayHours
		}
		if hours > 0 && hours >= c.MinHours && slices.Contains(c.Nakshatras, n.ID) && doshas(s.Planets, n.ID)&c.spoils == 0 {
			return true
		}
	}
	return false
}
