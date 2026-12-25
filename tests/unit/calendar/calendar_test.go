package calendar_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/calendar"
)

func load(t *testing.T) *calendar.Calendar {
	t.Helper()
	c, err := calendar.New()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestKnownDates(t *testing.T) {
	c := load(t)
	for bs, ad := range map[string]string{
		"1975-01-01": "1918-04-13", "2062-02-01": "2005-05-15",
		"2081-01-01": "2024-04-13", "2083-01-01": "2026-04-14",
	} {
		d, err := calendar.Parse(bs)
		if err != nil {
			t.Fatal(err)
		}
		got, err := c.ToAD(d)
		if err != nil || got.Format(time.DateOnly) != ad {
			t.Errorf("%s -> %v %v, want %s", bs, got, err, ad)
		}
	}
}

// Every day in the range round-trips and follows the one before.
func TestEveryDayRoundTrips(t *testing.T) {
	c := load(t)
	first, last := c.Range()
	if first != 1975 || last != 2100 {
		t.Fatalf("range %d-%d", first, last)
	}
	y, _ := c.Year(first)
	want := y.Start
	for n := first; n <= last; n++ {
		y, _ := c.Year(n)
		for m := 1; m <= 12; m++ {
			for d := 1; d <= y.Months[m-1]; d++ {
				date := calendar.Date{Year: n, Month: m, Day: d}
				ad, err := c.ToAD(date)
				if err != nil || !ad.Equal(want) {
					t.Fatalf("%s -> %v %v, want %v", date, ad, err, want)
				}
				if back, err := c.FromAD(ad); err != nil || back != date {
					t.Fatalf("%v -> %v %v, want %s", ad, back, err, date)
				}
				want = want.AddDate(0, 0, 1)
			}
		}
	}
	if _, err := c.FromAD(want); !errors.Is(err, calendar.ErrOutOfRange) {
		t.Errorf("day after the range: %v", err)
	}
	y, _ = c.Year(first)
	if _, err := c.FromAD(y.Start.AddDate(0, 0, -1)); !errors.Is(err, calendar.ErrOutOfRange) {
		t.Errorf("day before the range: %v", err)
	}
}

func TestInvalid(t *testing.T) {
	c := load(t)
	for _, s := range []string{"", "2083-1-1", "2083/01/01", "2083-+1-01", "abcd-01-01"} {
		if _, err := calendar.Parse(s); !errors.Is(err, calendar.ErrInvalidDate) {
			t.Errorf("Parse(%q) = %v", s, err)
		}
	}
	for d, want := range map[calendar.Date]error{
		{Year: 2083, Month: 0, Day: 1}: calendar.ErrInvalidDate, {Year: 2083, Month: 13, Day: 1}: calendar.ErrInvalidDate, {Year: 2083, Month: 1, Day: 0}: calendar.ErrInvalidDate,
		{Year: 2083, Month: 1, Day: 32}: calendar.ErrInvalidDate, {Year: 1974, Month: 1, Day: 1}: calendar.ErrOutOfRange, {Year: 2101, Month: 1, Day: 1}: calendar.ErrOutOfRange,
	} {
		if _, err := c.ToAD(d); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", d, err, want)
		}
	}
}

// Nothing is confirmed by a primary publication yet.
func TestStatus(t *testing.T) {
	c := load(t)
	for _, year := range []int{1975, 2083, 2100} {
		if y, _ := c.Year(year); y.Status != "provisional" {
			t.Errorf("%d: %s", year, y.Status)
		}
	}
}

// A verified month start moves the boundary, and only the dates it covers
// become verified.
func TestVerifiedMonthStart(t *testing.T) {
	base := load(t)
	before, _ := base.Year(2083)
	moved := before.MonthStart(2).AddDate(0, 0, 1)
	c, err := calendar.NewWith(strings.NewReader("2083,2," + moved.Format(time.DateOnly) + ",Test patro p. 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	y, _ := c.Year(2083)
	if !y.MonthStart(2).Equal(moved) || y.Months[0] != before.Months[0]+1 || y.Months[1] != before.Months[1]-1 {
		t.Errorf("boundary not moved: %v", y.Months)
	}
	if status, source, _ := y.Info(2); status != calendar.StatusVerified || source != "Test patro p. 1" {
		t.Errorf("month 2: %s %q", status, source)
	}
	if status, _, _ := y.Info(1); status != calendar.Status {
		t.Errorf("month 1: %s", status)
	}
	if y.Status != calendar.Status {
		t.Errorf("year: %s", y.Status)
	}
}

func TestVerifiedRejectsBadRows(t *testing.T) {
	for _, row := range []string{
		"2083,13,2026-05-15,x", "2083,2,2026-05-15,", "2083,2,2026-07-15,x",
		"2083,2,2026-05-15,x\n2083,2,2026-05-15,x",
	} {
		if _, err := calendar.NewWith(strings.NewReader(row)); err == nil {
			t.Errorf("accepted %q", row)
		}
	}
}
