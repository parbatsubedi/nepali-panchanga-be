package rashifal_test

import (
	"testing"

	"nepali-panchanga-be/internal/modules/rashifal"
)

// With the Moon in Mesha, each sign counts its own house to it.
func TestDayFollowsTheMoon(t *testing.T) {
	signs := rashifal.Read(rashifal.Day, []rashifal.Sky{{}})
	want := map[int]int{
		0: rashifal.Good,  // Mesha: Moon in the 1st
		1: rashifal.Care,  // Vrisha: 12th
		2: rashifal.Good,  // Mithuna: 11th
		4: rashifal.Mixed, // Simha: 9th
		5: rashifal.Care,  // Kanya: 8th
		9: rashifal.Care,  // Makara: 4th
	}
	for sign, rating := range want {
		if got := signs[sign].Rating.ID; got != rating {
			t.Errorf("%s: rating %d, want %d", signs[sign].Rashi.EN, got, rating)
		}
	}
	if len(signs) != 12 || len(signs[0].Factors) != 1 || signs[0].Factors[0].House != 1 || signs[1].Factors[0].House != 12 {
		t.Fatalf("%+v", signs[:2])
	}
}

// Every graha in Mithuna is in the 3rd from Mesha, favourable for all but
// Mercury and Jupiter; in the 8th from Vrischika it is bad for most.
func TestMonthAndYear(t *testing.T) {
	all := rashifal.Sky{2, 2, 2, 2, 2, 2, 2, 2, 2}
	for period, factors := range map[rashifal.Period]int{rashifal.Month: 6, rashifal.Year: 4} {
		signs := rashifal.Read(period, []rashifal.Sky{all, all, all})
		if signs[0].Rating.ID != rashifal.Good || signs[7].Rating.ID == rashifal.Good {
			t.Errorf("%s: Mesha %d, Vrischika %d", period, signs[0].Rating.ID, signs[7].Rating.ID)
		}
		if len(signs[0].Factors) != factors {
			t.Errorf("%s: %d factors", period, len(signs[0].Factors))
		}
	}
}
