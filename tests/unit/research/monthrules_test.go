package research_test

import (
	"testing"
	"time"

	"nepali-panchanga-be/internal/research/monthrules"
)

func TestMisramanaRule(t *testing.T) {
	cases := []struct {
		name string
		sign int
		want string
	}{
		{"Magh 1 2082: sankranti after sunset moves to the next day", 9, "2026-01-15"},
		{"Shrawan 1 2078: sankranti before sunrise belongs to the previous day", 3, "2021-07-16"},
		{"Baisakh 1 2083", 0, "2026-04-14"},
	}
	for _, c := range cases {
		want, err := time.Parse(time.DateOnly, c.want)
		if err != nil {
			t.Fatal(err)
		}
		at := monthrules.Month{Sign: c.sign, Start: want}.Sankranti(true)
		if got := monthrules.Misramana.FirstDay(at, c.sign); !got.Equal(want) {
			t.Errorf("%s: got %s", c.name, got.Format(time.DateOnly))
		}
	}
}
