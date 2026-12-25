package patro_test

import (
	"context"
	"testing"
	"time"
)

// A year has each yearly festival exactly once, in season.
func TestYearlyFestivals(t *testing.T) {
	s := newService(t)
	for _, year := range []int{2070, 2083, 2090} {
		y, err := s.Year(context.Background(), year)
		if err != nil {
			t.Fatal(err)
		}
		count := map[string]int{}
		for _, f := range y.Festivals {
			count[f.ID]++
			if f.ID == "vijaya_dashami" {
				ad, err := time.Parse(time.DateOnly, f.AD)
				if err != nil || ad.Month() < time.September || ad.Month() > time.October {
					t.Errorf("%d: Vijaya Dashami on %s", year, f.AD)
				}
			}
		}
		for _, id := range []string{"ghatasthapana", "vijaya_dashami", "laxmi_puja", "bhai_tika",
			"maha_shivaratri", "buddha_jayanti", "haritalika_teej", "fagu_purnima", "new_year"} {
			if count[id] != 1 {
				t.Errorf("%d: %s occurs %d times", year, id, count[id])
			}
		}
	}
}

// A fixed-date day is not shown before the year it began.
func TestFixedDatesStartWhenTheyBegan(t *testing.T) {
	s := newService(t)
	for bs, want := range map[string]bool{"2071-06-03": false, "2072-06-03": true} {
		found := false
		for _, f := range s.mustDay(t, bs).Festivals {
			found = found || f.ID == "constitution_day"
		}
		if found != want {
			t.Errorf("%s: constitution day = %v, want %v", bs, found, want)
		}
	}
}
