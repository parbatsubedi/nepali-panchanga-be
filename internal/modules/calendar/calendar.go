// Package calendar converts between Bikram Sambat and Gregorian civil dates
// from a versioned table of month lengths. It is pure domain code.
package calendar

import (
	_ "embed"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DatasetVersion changes with any change to data/bs_years.csv.
const DatasetVersion = "2026.12.0"

var (
	ErrOutOfRange  = errors.New("date is outside the BS years in the dataset")
	ErrInvalidDate = errors.New("invalid BS date")
)

//go:embed data/bs_years.csv
var data string

// Date is a BS civil date.
type Date struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

func (d Date) String() string { return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day) }

// Parse reads YYYY-MM-DD. It checks the shape only; ToAD checks the date exists.
func Parse(s string) (Date, error) {
	p := strings.Split(s, "-")
	if len(p) != 3 || len(p[0]) != 4 || len(p[1]) != 2 || len(p[2]) != 2 {
		return Date{}, ErrInvalidDate
	}
	var n [3]int
	for i, v := range p {
		u, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return Date{}, ErrInvalidDate
		}
		n[i] = int(u)
	}
	return Date{n[0], n[1], n[2]}, nil
}

// Year is one row of the dataset.
type Year struct {
	Year   int
	Start  time.Time // AD date of 1 Baisakh, at 00:00 UTC
	Months [12]int   // days in each month
	Status string    // verified, consensus, disputed or provisional
	Source string
	Note   string
}

func (y Year) Days() int {
	n := 0
	for _, m := range y.Months {
		n += m
	}
	return n
}

// MonthStart returns the AD date of the first day of month 1-12.
func (y Year) MonthStart(month int) time.Time {
	n := 0
	for _, m := range y.Months[:month-1] {
		n += m
	}
	return y.Start.AddDate(0, 0, n)
}

// MonthNames are the BS months in order, in English and Nepali.
var MonthNames = [12][2]string{
	{"Baisakh", "वैशाख"}, {"Jestha", "जेठ"}, {"Ashadh", "असार"}, {"Shrawan", "साउन"},
	{"Bhadra", "भदौ"}, {"Ashwin", "असोज"}, {"Kartik", "कात्तिक"}, {"Mangsir", "मंसिर"},
	{"Poush", "पुस"}, {"Magh", "माघ"}, {"Falgun", "फागुन"}, {"Chaitra", "चैत"},
}

// Calendar is immutable after New and safe for concurrent use.
type Calendar struct{ years []Year }

func New() (*Calendar, error) { return parse(data) }

// parse rejects a table with gaps, broken chaining or impossible lengths.
func parse(table string) (*Calendar, error) {
	rows, err := csv.NewReader(strings.NewReader(table)).ReadAll()
	if err != nil || len(rows) < 2 {
		return nil, fmt.Errorf("bs dataset: %d rows: %w", len(rows), err)
	}
	c := &Calendar{}
	for _, r := range rows[1:] {
		if len(r) != 17 {
			return nil, fmt.Errorf("bs dataset: bad row %v", r)
		}
		y := Year{Status: r[14], Source: r[15], Note: r[16]}
		if y.Year, err = strconv.Atoi(r[0]); err != nil {
			return nil, fmt.Errorf("bs dataset: year %q: %w", r[0], err)
		}
		if y.Start, err = time.Parse(time.DateOnly, r[1]); err != nil {
			return nil, fmt.Errorf("bs dataset %d: %w", y.Year, err)
		}
		for i := range y.Months {
			if y.Months[i], err = strconv.Atoi(r[2+i]); err != nil || y.Months[i] < 29 || y.Months[i] > 32 {
				return nil, fmt.Errorf("bs dataset %d: month %d is %q", y.Year, i+1, r[2+i])
			}
		}
		switch y.Status {
		case "verified", "consensus", "disputed", "provisional":
		default:
			return nil, fmt.Errorf("bs dataset %d: status %q", y.Year, y.Status)
		}
		if d := y.Days(); d != 365 && d != 366 {
			return nil, fmt.Errorf("bs dataset %d: %d days", y.Year, d)
		}
		if n := len(c.years); n > 0 {
			prev := c.years[n-1]
			if y.Year != prev.Year+1 || !y.Start.Equal(prev.Start.AddDate(0, 0, prev.Days())) {
				return nil, fmt.Errorf("bs dataset %d: does not follow %d", y.Year, prev.Year)
			}
		}
		c.years = append(c.years, y)
	}
	return c, nil
}

// Range returns the first and last BS years.
func (c *Calendar) Range() (first, last int) {
	return c.years[0].Year, c.years[len(c.years)-1].Year
}

func (c *Calendar) Year(year int) (Year, error) {
	first, last := c.Range()
	if year < first || year > last {
		return Year{}, ErrOutOfRange
	}
	return c.years[year-first], nil
}

// ToAD returns the AD civil date, at 00:00 UTC.
func (c *Calendar) ToAD(d Date) (time.Time, error) {
	y, err := c.Year(d.Year)
	if err != nil {
		return time.Time{}, err
	}
	if d.Month < 1 || d.Month > 12 || d.Day < 1 || d.Day > y.Months[d.Month-1] {
		return time.Time{}, ErrInvalidDate
	}
	return y.MonthStart(d.Month).AddDate(0, 0, d.Day-1), nil
}

// FromAD converts the civil date of t; its clock time and zone are ignored.
func (c *Calendar) FromAD(t time.Time) (Date, error) {
	yy, mm, dd := t.Date()
	civil := time.Date(yy, mm, dd, 0, 0, 0, 0, time.UTC)
	for i := len(c.years) - 1; i >= 0; i-- {
		y := c.years[i]
		if civil.Before(y.Start) {
			continue
		}
		n := int(civil.Sub(y.Start).Hours() / 24)
		for m, length := range y.Months {
			if n < length {
				return Date{y.Year, m + 1, n + 1}, nil
			}
			n -= length
		}
		break
	}
	return Date{}, ErrOutOfRange
}
