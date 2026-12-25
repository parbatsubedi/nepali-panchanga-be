// Package patro joins the BS calendar, the calculated panchanga and published
// data into day, month and year views. It is pure domain code.
package patro

import (
	"context"
	"time"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/calendar"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga"
)

type Service struct {
	cal       *calendar.Calendar
	panchanga *panchanga.Service
	published published
}

func NewService(cal *calendar.Calendar, p *panchanga.Service) (*Service, error) {
	pub, err := loadPublished()
	if err != nil {
		return nil, err
	}
	return &Service{cal, p, pub}, nil
}

// BSDate is a BS date with its names.
type BSDate struct {
	calendar.Date
	Text        string `json:"date"`
	MonthName   string `json:"month_name"`
	MonthNameNE string `json:"month_name_ne"`
}

// Eras are the other year counts in use on a date.
type Eras struct {
	Shaka       int `json:"shaka_samvat"`
	NepalSambat int `json:"nepal_sambat"`
}

type Day struct {
	BS         BSDate               `json:"bs"`
	AD         string               `json:"ad"`
	Status     string               `json:"calendar_status"`
	Eras       Eras                 `json:"eras"`
	LunarMonth panchanga.LunarMonth `json:"lunar_month"`
	Panchanga  panchanga.Day        `json:"panchanga"`
	Events     []Event              `json:"events"`
	Holiday    bool                 `json:"is_holiday"` // a published holiday, not the weekly one
	Muhurta    []string             `json:"muhurta"`
	Published  *Published           `json:"published"`
}

func bsDate(d calendar.Date) BSDate {
	n := calendar.MonthNames[d.Month-1]
	return BSDate{d, d.String(), n[0], n[1]}
}

// eras derives the year counts. Shaka turns over with 1 Baisakh. Nepal Sambat
// turns over at the new moon that opens lunar Kartika.
func eras(bsYear int, ad time.Time, m panchanga.LunarMonth) Eras {
	const kartika = 8
	ns := ad.Year() - 880
	if ad.Month() >= time.October && m.ID >= kartika && !(m.ID == kartika && m.Adhik) {
		ns++
	}
	return Eras{Shaka: bsYear - 135, NepalSambat: ns}
}

// WithMethod returns the service using another calculation method.
func (s *Service) WithMethod(m panchanga.Method) (*Service, error) {
	p, err := s.panchanga.WithMethod(m)
	if err != nil {
		return nil, err
	}
	return &Service{s.cal, p, s.published}, nil
}

// Day returns the patro of an AD civil date.
func (s *Service) Day(ctx context.Context, ad time.Time, loc panchanga.Location) (Day, error) {
	bs, err := s.cal.FromAD(ad)
	if err != nil {
		return Day{}, err
	}
	year, err := s.cal.Year(bs.Year)
	if err != nil {
		return Day{}, err
	}
	p, err := s.panchanga.Day(ctx, ad, loc)
	if err != nil {
		return Day{}, err
	}
	month, err := s.panchanga.LunarMonth(p.Sunrise, loc.Zone)
	if err != nil {
		return Day{}, err
	}
	out := Day{
		BS: bsDate(bs), AD: p.Date, Status: year.Status,
		Eras: eras(bs.Year, ad, month), LunarMonth: month, Panchanga: p,
		Events: []Event{}, Muhurta: []string{},
	}
	if bs.Year == publishedYear {
		k := dayKey{bs.Month, bs.Day}
		out.Events = append(out.Events, s.published.events[k]...)
		out.Muhurta = append(out.Muhurta, s.published.muhurta[k]...)
		if v, ok := s.published.panchanga[k]; ok {
			out.Published = &v
		}
	}
	for _, e := range out.Events {
		out.Holiday = out.Holiday || e.Holiday
	}
	return out, nil
}

type Month struct {
	Year      int    `json:"year"`
	Month     int    `json:"month"`
	Name      string `json:"name"`
	NameNE    string `json:"name_ne"`
	Status    string `json:"calendar_status"`
	Length    int    `json:"length"`
	StartAD   string `json:"start_ad"`
	EndAD     string `json:"end_ad"`
	FirstVara int    `json:"first_weekday"` // 0 is Sunday
	Days      []Day  `json:"days,omitempty"`
}

func month(y calendar.Year, m int) Month {
	start, n := y.MonthStart(m), y.Months[m-1]
	return Month{
		Year: y.Year, Month: m,
		Name: calendar.MonthNames[m-1][0], NameNE: calendar.MonthNames[m-1][1],
		Status: y.Status, Length: n,
		StartAD:   start.Format(time.DateOnly),
		EndAD:     start.AddDate(0, 0, n-1).Format(time.DateOnly),
		FirstVara: int(start.Weekday()),
	}
}

// Month returns every day of a BS month.
func (s *Service) Month(ctx context.Context, bsYear, bsMonth int, loc panchanga.Location) (Month, error) {
	y, err := s.cal.Year(bsYear)
	if err != nil {
		return Month{}, err
	}
	if bsMonth < 1 || bsMonth > 12 {
		return Month{}, calendar.ErrInvalidDate
	}
	out := month(y, bsMonth)
	for i := range out.Length {
		d, err := s.Day(ctx, y.MonthStart(bsMonth).AddDate(0, 0, i), loc)
		if err != nil {
			return Month{}, err
		}
		out.Days = append(out.Days, d)
	}
	return out, nil
}

// DatedEvent is a published event with its BS date.
type DatedEvent struct {
	Date string `json:"date"`
	Event
}

type Year struct {
	Year    int          `json:"year"`
	Status  string       `json:"calendar_status"`
	Source  string       `json:"source"`
	Note    string       `json:"note,omitempty"`
	Days    int          `json:"days"`
	Shaka   int          `json:"shaka_samvat"`
	Months  []Month      `json:"months"`
	Events  []DatedEvent `json:"events"`
	Dataset string       `json:"dataset_version"`
}

// Year returns the month layout and published events; it calculates nothing.
func (s *Service) Year(bsYear int) (Year, error) {
	y, err := s.cal.Year(bsYear)
	if err != nil {
		return Year{}, err
	}
	out := Year{
		Year: y.Year, Status: y.Status, Source: y.Source, Note: y.Note, Days: y.Days(),
		Shaka: y.Year - 135, Events: []DatedEvent{}, Dataset: calendar.DatasetVersion,
	}
	for m := 1; m <= 12; m++ {
		out.Months = append(out.Months, month(y, m))
		if y.Year != publishedYear {
			continue
		}
		for d := 1; d <= y.Months[m-1]; d++ {
			for _, e := range s.published.events[dayKey{m, d}] {
				out.Events = append(out.Events, DatedEvent{calendar.Date{Year: y.Year, Month: m, Day: d}.String(), e})
			}
		}
	}
	return out, nil
}

// Profile identifies the methodology behind the calculated values.
func Profile() map[string]string {
	return map[string]string{
		"engine_version": astronomy.EngineVersion, "dataset_version": calendar.DatasetVersion,
	}
}
