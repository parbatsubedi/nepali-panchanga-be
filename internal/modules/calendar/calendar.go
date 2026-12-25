// Package calendar converts between Bikram Sambat and Gregorian civil dates,
// using the month lengths calculated by the engine. It is pure domain code.
package calendar

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"nepali-panchanga-be/internal/engine"
)

// Calculated values are provisional until an approved patro confirms them
// (see verified.go).
const (
	Status = "provisional"
	Source = "engine"
	Note   = "calculated, not checked against an official calendar; a month boundary may differ by one day"
)

var (
	ErrOutOfRange  = errors.New("date is outside the supported BS years")
	ErrInvalidDate = errors.New("invalid BS date")
)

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

// Year is one BS year.
type Year struct {
	Year    int
	Start   time.Time  // AD date of 1 Baisakh, at 00:00 UTC
	Months  [12]int    // days in each month
	Margin  [12]int    // minutes between each month's sankranti and its boundary
	Sources [12]string // publication confirming each month start, else empty
	Status  string
	Source  string
	Note    string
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

// New calculates every supported year and applies the verified month starts.
func New() (*Calendar, error) {
	return NewWith(strings.NewReader(verified))
}

// NewWith is New with another list of verified month starts.
func NewWith(r io.Reader) (*Calendar, error) {
	daylight, err := Daylight()
	if err != nil {
		return nil, err
	}
	years, err := engine.Years(engine.MinYear, engine.MaxYear, daylight)
	if err != nil {
		return nil, err
	}
	out, err := apply(years, r)
	if err != nil {
		return nil, err
	}
	return &Calendar{out}, nil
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
