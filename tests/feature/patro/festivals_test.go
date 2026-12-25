package patro_test

import (
	"context"
	"encoding/csv"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/calendar"
)

// Calculated festivals against the 2083 published events of the same name.
func TestFestivalsAgainstPublished(t *testing.T) {
	s := newService(t)
	f, err := os.Open("../../../internal/modules/patro/data/events_2083.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	published := map[string][]string{}
	for _, r := range rows[1:] {
		m, _ := strconv.Atoi(r[0])
		d, _ := strconv.Atoi(r[1])
		name := simplify(r[2])
		published[name] = append(published[name], calendar.Date{Year: 2083, Month: m, Day: d}.String())
	}

	y, err := s.Year(context.Background(), 2083)
	if err != nil {
		t.Fatal(err)
	}
	compared, agreed := 0, 0
	for _, fest := range y.Festivals {
		dates := published[simplify(fest.Name)]
		if dates == nil {
			t.Logf("no published event named %s (%s)", fest.Name, fest.Date)
			continue
		}
		compared++
		if slices.Contains(dates, fest.Date) {
			agreed++
		} else {
			t.Logf("%s: calculated %s, published %v", fest.Name, fest.Date, dates)
		}
	}
	t.Logf("%d of %d festivals on the published date", agreed, compared)
	if compared < 55 || agreed < compared-3 {
		t.Error("festival rules no longer match 2083")
	}
}

// Spellings differ between the two lists.
func simplify(name string) string {
	return strings.NewReplacer("Ekdashi", "Ekadashi", "Pampakusha", "Papankusha", "Aausi", "Aunsi",
		"Matatirtha", "Mata Tirtha", "Haripariwartani", "Haripariwartini", "Bijaya Ekadashi", "Vijaya Ekadashi",
		"Ropne", "Ropne").Replace(name)
}

// A future year has each yearly festival exactly once, in season.
func TestFutureFestivals(t *testing.T) {
	s := newService(t)
	for _, year := range []int{2084, 2090} {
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

// Dates seen on Hamro Patro for years the rules were not tuned on.
func TestFestivalsInEarlierYears(t *testing.T) {
	s := newService(t)
	for year, want := range map[int]map[string]string{
		2080: {"krishna_janmashtami": "05-20", "vijaya_dashami": "07-07", "maha_shivaratri": "11-25"},
		2081: {"krishna_janmashtami": "05-10", "vijaya_dashami": "06-26", "laxmi_puja": "07-15"},
		2082: {"krishna_janmashtami": "04-31", "vijaya_dashami": "06-16", "bhai_tika": "07-06"},
	} {
		y, err := s.Year(context.Background(), year)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, f := range y.Festivals {
			got[f.ID] = f.Date[5:]
		}
		for id, date := range want {
			if got[id] != date {
				t.Errorf("%d %s: %s, want %s", year, id, got[id], date)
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
