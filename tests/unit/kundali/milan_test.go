package kundali_test

import (
	"testing"

	"nepali-panchanga-be/internal/modules/kundali"
)

// middle is a Moon in the middle of a pada; there are 108 padas of 10/3 degrees.
func middle(pada int) kundali.MoonSign { return kundali.MoonAt((float64(pada) + .5) * 10 / 3) }

// Every pairing stays within each koota's maximum, and the totals add up.
func TestMatchBounds(t *testing.T) {
	for groom := range 108 {
		for bride := range 108 {
			milan := kundali.Match(middle(groom), middle(bride))
			total := 0.0
			for _, koota := range milan.Kootas {
				if koota.Points < 0 || koota.Points > koota.Max {
					t.Fatalf("%d %d: %s scores %v of %v", groom, bride, koota.EN, koota.Points, koota.Max)
				}
				total += koota.Points
			}
			if len(milan.Kootas) != 8 || total != milan.Total || total > 36 {
				t.Fatalf("%d %d: %d kootas, %v of %v", groom, bride, len(milan.Kootas), total, milan.Total)
			}
		}
	}
}

// Two people born under the same star share everything but the Nadi.
func TestMatchSameStar(t *testing.T) {
	moon := middle(0)
	milan := kundali.Match(moon, moon)
	if milan.Total != 28 || len(milan.Doshas) != 1 || milan.Doshas[0].EN != "Nadi" {
		t.Fatalf("%v %v", milan.Total, milan.Doshas)
	}
}

// Worked by hand: groom in Ashwini (Mesha), bride in Rohini (Vrisha).
func TestMatchAshwiniRohini(t *testing.T) {
	milan := kundali.Match(kundali.MoonAt(5), kundali.MoonAt(45))
	want := []float64{1, 2, 1.5, 3, 3, 6, 0, 8}
	for i, koota := range milan.Kootas {
		if koota.Points != want[i] {
			t.Errorf("%s: %v, want %v", koota.EN, koota.Points, want[i])
		}
	}
}
