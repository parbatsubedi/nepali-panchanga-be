// Package panchanga composes the element modules (tithi, nakshatra, yoga, karana,
// rashi) with vara, rise and set into a day. It is pure domain code.
package panchanga

import (
	"context"
	"errors"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/graha"
	"nepali-panchanga-be/internal/modules/karana"
	"nepali-panchanga-be/internal/modules/nakshatra"
	"nepali-panchanga-be/internal/modules/rashi"
	"nepali-panchanga-be/internal/modules/tithi"
	"nepali-panchanga-be/internal/modules/yoga"
)

// MaxLatitude keeps the Sun rising and setting every day.
const MaxLatitude = 65

var (
	ErrLocation  = errors.New("latitude must be within ±65 and longitude within ±180")
	errNoSunrise = errors.New("no sunrise or sunset found")
)

type Location struct {
	Latitude  float64
	Longitude float64
	Zone      *time.Location
}

func (l Location) validate() error {
	// Written so that NaN fails.
	if !(l.Latitude >= -MaxLatitude && l.Latitude <= MaxLatitude && l.Longitude >= -180 && l.Longitude <= 180) || l.Zone == nil {
		return ErrLocation
	}
	return nil
}

// Element is a tithi, nakshatra, yoga, karana or rashi in force.
type Element = element.Element

// Elements lists, per element, the spans covering a period.
type Elements struct {
	Tithi     []Element `json:"tithi"`
	Nakshatra []Element `json:"nakshatra"`
	Pada      []Element `json:"nakshatra_pada"`
	Yoga      []Element `json:"yoga"`
	Karana    []Element `json:"karana"`
	MoonRashi []Element `json:"moon_rashi"`
	SunRashi  []Element `json:"sun_rashi"`
}

// Day is the panchanga of one local civil date, sunrise to next sunrise. The
// first entry of each element list is the one in force at sunrise (udaya).
type Day struct {
	Date        string     `json:"date"`
	Vara        Name       `json:"vara"`
	Sunrise     time.Time  `json:"sunrise"`
	Sunset      time.Time  `json:"sunset"`
	NextSunrise time.Time  `json:"next_sunrise"`
	Moonrise    *time.Time `json:"moonrise"`
	Moonset     *time.Time `json:"moonset"`
	Elements    Elements   `json:"elements"`
	Timings     Timings    `json:"timings"`
	Longitudes  Longitudes `json:"longitudes_at_sunrise"` // of the method
	Degrees     Degrees    `json:"degrees_at_sunrise"`    // drik
	// TithiTimeline is every drik tithi from sunrise to the next sunrise,
	// without a gap. Elements.Tithi keeps the method's own list.
	TithiTimeline []Element           `json:"tithi_timeline"`
	Grahas        []graha.Graha       `json:"grahas_at_sunrise"`
	Profile       string              `json:"-"`
	AtSunrise     astronomy.Positions `json:"-"`
}

// Instant is the panchanga in force at one instant.
type Instant struct {
	Vara       Name
	Elements   Elements
	Positions  astronomy.Positions
	Longitudes Longitudes
	Profile    string
}

type Service struct{ e engine }

// NewService uses the Surya method; see WithMethod.
func NewService(a *astronomy.Service) *Service { return &Service{engine{a, Surya}} }

func checkRange(year int) error {
	if year < astronomy.MinYear || year > astronomy.MaxYear {
		return astronomy.ErrOutOfRange
	}
	return nil
}

func midnight(y int, m time.Month, d int, zone *time.Location) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, zone)
}

func (s *Service) sun(day time.Time, loc Location) (rise, set time.Time, err error) {
	r, st := s.e.events(day, day.AddDate(0, 0, 1), loc, false)
	if r == nil || st == nil {
		return rise, set, errNoSunrise
	}
	return *r, *st, nil
}

// Day computes the panchanga of a civil date; only the date of the argument is
// used, interpreted in the location's zone.
func (s *Service) Day(ctx context.Context, date time.Time, loc Location) (Day, error) {
	y, m, d := date.Date()
	if err := errors.Join(loc.validate(), checkRange(y)); err != nil {
		return Day{}, err
	}
	start := midnight(y, m, d, loc.Zone)
	sunrise, sunset, err := s.sun(start, loc)
	if err != nil {
		return Day{}, err
	}
	nextSunrise, _, err := s.sun(start.AddDate(0, 0, 1), loc)
	if err != nil {
		return Day{}, err
	}
	out := Day{
		Date:      start.Format(time.DateOnly),
		Vara:      element.Named(varaNames, int(start.Weekday())+1),
		Sunrise:   sunrise.In(loc.Zone),
		Sunset:    sunset.In(loc.Zone),
		AtSunrise: s.e.astro.AtJDE(astronomy.JDE(sunrise)),
	}
	out.NextSunrise = nextSunrise.In(loc.Zone)
	out.Degrees = DegreesOf(out.AtSunrise)
	out.Timings = TimingsOf(start.Weekday(), out.Sunrise, out.Sunset, out.NextSunrise)
	out.Grahas = graha.Positions(astronomy.JDE(sunrise), s.e.astro.AtJDE)
	if out.TithiTimeline, err = s.tithiTimeline(sunrise, nextSunrise, loc.Zone); err != nil {
		return Day{}, err
	}
	out.Longitudes, out.Profile = s.e.at(astronomy.JDE(sunrise)), s.e.profile()
	moonrise, moonset := s.e.events(start, start.AddDate(0, 0, 1), loc, true)
	out.Moonrise, out.Moonset = inZone(moonrise, loc.Zone), inZone(moonset, loc.Zone)
	out.Elements, err = s.Elements(ctx, sunrise, nextSunrise, loc.Zone)
	return out, err
}

// At computes what is in force at an instant. The vara changes at sunrise.
func (s *Service) At(ctx context.Context, at time.Time, loc Location) (Instant, error) {
	if err := errors.Join(loc.validate(), checkRange(at.UTC().Year())); err != nil {
		return Instant{}, err
	}
	local := at.In(loc.Zone)
	y, m, d := local.Date()
	day := midnight(y, m, d, loc.Zone)
	sunrise, _, err := s.sun(day, loc)
	if err != nil {
		return Instant{}, err
	}
	if at.Before(sunrise) {
		day = day.AddDate(0, 0, -1)
	}
	elements, err := s.Elements(ctx, at, at, loc.Zone)
	return Instant{
		Vara:       element.Named(varaNames, int(day.Weekday())+1),
		Elements:   elements,
		Positions:  s.e.astro.AtJDE(astronomy.JDE(at)),
		Longitudes: s.e.at(astronomy.JDE(at)),
		Profile:    s.e.profile(),
	}, err
}

// RiseSet returns the first rise and set of the Sun, or of the Moon, in
// [from, to). Either is nil when it does not occur.
func (s *Service) RiseSet(from, to time.Time, loc Location, moon bool) (rise, set *time.Time, err error) {
	if err := errors.Join(loc.validate(), checkRange(from.UTC().Year())); err != nil {
		return nil, nil, err
	}
	rise, set = s.e.events(from, to, loc, moon)
	return rise, set, nil
}

func inZone(t *time.Time, zone *time.Location) *time.Time {
	if t == nil {
		return nil
	}
	v := t.In(zone)
	return &v
}

// Elements lists every span of each element overlapping [from, to), or in
// force at from when to equals it.
func (s *Service) Elements(ctx context.Context, from, to time.Time, zone *time.Location) (Elements, error) {
	return s.elements(ctx, from, to, zone, s.e.method == Surya)
}

// Traditional gives the elements in force at an instant wholly by the Surya
// Siddhanta, start and end times included, and the longitudes they come from. A
// birth chart needs both to agree: the nakshatra named at birth, the time of it
// already passed and the dasha then running.
func (s *Service) Traditional(ctx context.Context, at time.Time, zone *time.Location) (Elements, Longitudes, error) {
	if err := checkRange(at.UTC().Year()); err != nil {
		return Elements{}, Longitudes{}, err
	}
	surya := &Service{engine{s.e.astro, Surya}}
	out, err := surya.elements(ctx, at, at, zone, false)
	return out, surya.e.at(astronomy.JDE(at)), err
}

func (s *Service) elements(ctx context.Context, from, to time.Time, zone *time.Location, modernTithi bool) (Elements, error) {
	var out Elements
	for _, item := range []struct {
		dst  *[]Element
		kind element.Kind
	}{
		{&out.Tithi, tithi.Kind},
		{&out.Nakshatra, nakshatra.Kind},
		{&out.Pada, nakshatra.Pada},
		{&out.Yoga, yoga.Kind},
		{&out.Karana, karana.Kind},
		{&out.MoonRashi, rashi.Moon},
		{&out.SunRashi, rashi.Sun},
	} {
		if err := ctx.Err(); err != nil {
			return Elements{}, err
		}
		spans, err := s.e.solver().Spans(item.kind, from, to)
		if err != nil {
			return Elements{}, err
		}
		if item.dst == &out.Tithi && modernTithi {
			if err := s.modernTimes(tithi.Kind, spans); err != nil {
				return Elements{}, err
			}
		}
		for _, sp := range spans {
			el := item.kind.Label(sp.Index)
			el.Start, el.End = sp.Start.In(zone), sp.End.In(zone)
			*item.dst = append(*item.dst, el)
		}
	}
	return out, nil
}

func (s *Service) tithiTimeline(from, to time.Time, zone *time.Location) ([]Element, error) {
	spans, err := engine{s.e.astro, Drik}.solver().Spans(tithi.Kind, from, to)
	if err != nil {
		return nil, err
	}
	out := make([]Element, len(spans))
	for i, sp := range spans {
		out[i] = tithi.Kind.Label(sp.Index)
		out[i].Start, out[i].End = sp.Start.In(zone), sp.End.In(zone)
	}
	return out, nil
}
