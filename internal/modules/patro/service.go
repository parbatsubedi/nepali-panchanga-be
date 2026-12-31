// Package patro joins the BS calendar, the panchanga and the festivals into day,
// month and year views. Everything in them is calculated. It is pure domain code.
package patro

import (
	"context"
	"time"

	"nepali-panchanga-be/internal/engine"
	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/festivals"
	"nepali-panchanga-be/internal/modules/panchanga"
)

type Service struct {
	cal       *calendar.Calendar
	panchanga *panchanga.Service
	festivals *festivals.Service
}

func NewService(cal *calendar.Calendar, p *panchanga.Service) (*Service, error) {
	fest, err := festivals.NewService(cal, p)
	if err != nil {
		return nil, err
	}
	return &Service{cal, p, fest}, nil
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
	Festivals  []festivals.Festival `json:"festivals"` // from rules
}

func bsDate(d calendar.Date) BSDate {
	n := calendar.MonthNames[d.Month-1]
	return BSDate{d, d.String(), n[0], n[1]}
}

// ErasOf derives the year counts. Shaka turns over at the new moon that opens
// lunar Chaitra, which comes before 1 Baisakh. Nepal Sambat turns over at the
// one that opens lunar Kartika.
func ErasOf(bs calendar.Date, ad time.Time, m panchanga.LunarMonth) Eras {
	const chaitra, kartika = 1, 8
	shaka := bs.Year - 135
	// Lunar Chaitra in the last months of a BS year already belongs to the next.
	if m.ID == chaitra && bs.Month >= 11 {
		shaka++
	}
	ns := ad.Year() - 880
	if ad.Month() >= time.October && m.ID >= kartika && !(m.ID == kartika && m.Adhik) {
		ns++
	}
	return Eras{Shaka: shaka, NepalSambat: ns}
}

// WithMethod returns the service using another calculation method.
func (s *Service) WithMethod(m panchanga.Method) (*Service, error) {
	p, err := s.panchanga.WithMethod(m)
	if err != nil {
		return nil, err
	}
	return &Service{s.cal, p, s.festivals}, nil
}

// Shown prepares days for display; see panchanga.Service.Shown.
func (s *Service) Shown(ctx context.Context, days ...*Day) error {
	for _, day := range days {
		if err := s.panchanga.ShownDay(ctx, &day.Panchanga); err != nil {
			return err
		}
	}
	return nil
}

// Day returns the patro of an AD civil date.
func (s *Service) Day(ctx context.Context, ad time.Time, loc panchanga.Location) (Day, error) {
	return s.day(ctx, ad, loc, s.festivals.Scan())
}

func (s *Service) day(ctx context.Context, ad time.Time, loc panchanga.Location, scan *festivals.Scan) (Day, error) {
	bs, err := s.cal.FromAD(ad)
	if err != nil {
		return Day{}, err
	}
	year, err := s.cal.Year(bs.Year)
	if err != nil {
		return Day{}, err
	}
	status, _, _ := year.Info(bs.Month)
	p, err := s.panchanga.Day(ctx, ad, loc)
	if err != nil {
		return Day{}, err
	}
	month, err := s.panchanga.LunarMonth(p.Sunrise, loc.Zone)
	if err != nil {
		return Day{}, err
	}
	out := Day{
		BS: bsDate(bs), AD: p.Date, Status: status,
		Eras: ErasOf(bs, ad, month), LunarMonth: month, Panchanga: p,
	}
	if out.Festivals, err = scan.On(ctx, ad); err != nil {
		return Day{}, err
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
	status, _, _ := y.Info(m)
	return Month{
		Year: y.Year, Month: m,
		Name: calendar.MonthNames[m-1][0], NameNE: calendar.MonthNames[m-1][1],
		Status: status, Length: n,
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
	scan := s.festivals.Scan()
	for i := range out.Length {
		d, err := s.day(ctx, y.MonthStart(bsMonth).AddDate(0, 0, i), loc, scan)
		if err != nil {
			return Month{}, err
		}
		out.Days = append(out.Days, d)
	}
	return out, nil
}

type Year struct {
	Year      int             `json:"year"`
	Status    string          `json:"calendar_status"`
	Source    string          `json:"source"`
	Note      string          `json:"note,omitempty"`
	Days      int             `json:"days"`
	Shaka     int             `json:"shaka_samvat"`
	Months    []Month         `json:"months"`
	Festivals []DatedFestival `json:"festivals"`
	Rule      string          `json:"calendar_rule_version"`
}

// DatedFestival is a calculated festival with its date.
type DatedFestival struct {
	Date string `json:"date"`
	AD   string `json:"ad"`
	festivals.Festival
	// Vara and Tithi are those of the day in Kathmandu, as the festival rules use.
	Vara  panchanga.Name    `json:"vara"`
	Tithi panchanga.Element `json:"tithi"`
}

// Year returns the month layout and the festivals of a BS year.
func (s *Service) Year(ctx context.Context, bsYear int) (Year, error) {
	y, err := s.cal.Year(bsYear)
	if err != nil {
		return Year{}, err
	}
	out := Year{
		Year: y.Year, Status: y.Status, Source: y.Source, Note: y.Note, Days: y.Days(),
		Shaka: y.Year - 135, Rule: engine.RuleVersion,
	}
	scan := s.festivals.Scan()
	out.Festivals = []DatedFestival{}
	for i := range y.Days() {
		ad := y.Start.AddDate(0, 0, i)
		list, err := scan.On(ctx, ad)
		if err != nil {
			return Year{}, err
		}
		bs, err := s.cal.FromAD(ad)
		if err != nil {
			return Year{}, err
		}
		if len(list) == 0 {
			continue
		}
		sky, err := s.panchanga.Day(ctx, ad, festivals.Location())
		if err != nil {
			return Year{}, err
		}
		for _, f := range list {
			out.Festivals = append(out.Festivals, DatedFestival{bs.String(), ad.Format(time.DateOnly), f, sky.Vara, sky.Elements.Tithi[0]})
		}
	}
	for m := 1; m <= 12; m++ {
		out.Months = append(out.Months, month(y, m))
	}
	return out, nil
}

// Profile identifies the methodology behind the calculated values.
func Profile() map[string]string {
	return map[string]string{
		"engine_version": astronomy.EngineVersion, "calendar_rule_version": engine.RuleVersion,
		"festival_rules_version": festivals.RulesVersion,
	}
}
