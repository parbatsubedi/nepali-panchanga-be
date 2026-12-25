package panchanga

import (
	"context"
	"errors"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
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
type Element struct {
	Name
	Paksha *Name     `json:"paksha,omitempty"`
	Number int       `json:"number,omitempty"` // tithi within its paksha, or nakshatra pada
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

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
	Date        string              `json:"date"`
	Vara        Name                `json:"vara"`
	Sunrise     time.Time           `json:"sunrise"`
	Sunset      time.Time           `json:"sunset"`
	NextSunrise time.Time           `json:"next_sunrise"`
	Moonrise    *time.Time          `json:"moonrise"`
	Moonset     *time.Time          `json:"moonset"`
	Elements    Elements            `json:"elements"`
	Longitudes  Longitudes          `json:"longitudes_at_sunrise"` // of the method
	Degrees     Degrees             `json:"degrees_at_sunrise"`    // drik
	Profile     string              `json:"-"`
	AtSunrise   astronomy.Positions `json:"-"`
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

// NextSankranti returns when the Sun next enters a rashi after an instant.
func (s *Service) NextSankranti(after time.Time) (time.Time, error) {
	if err := checkRange(after.UTC().Year()); err != nil {
		return time.Time{}, err
	}
	sp, err := s.e.spanAt(sunRashiKind, after)
	return sp.end, err
}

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
		Vara:      named(varaNames, int(start.Weekday())+1),
		Sunrise:   sunrise.In(loc.Zone),
		Sunset:    sunset.In(loc.Zone),
		AtSunrise: s.e.astro.AtJDE(astronomy.JDE(sunrise)),
	}
	out.NextSunrise = nextSunrise.In(loc.Zone)
	out.Degrees = DegreesOf(out.AtSunrise)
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
		Vara:       named(varaNames, int(day.Weekday())+1),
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
	var out Elements
	for _, item := range []struct {
		dst   *[]Element
		kind  kind
		label func(index int) Element
	}{
		{&out.Tithi, tithiKind, tithiLabel},
		{&out.Nakshatra, nakshatraKind, plain(nakshatraNames)},
		{&out.Pada, padaKind, padaLabel},
		{&out.Yoga, yogaKind, plain(yogaNames)},
		{&out.Karana, karanaKind, karanaLabel},
		{&out.MoonRashi, moonRashiKind, plain(rashiNames)},
		{&out.SunRashi, sunRashiKind, plain(rashiNames)},
	} {
		if err := ctx.Err(); err != nil {
			return Elements{}, err
		}
		spans, err := s.e.spans(item.kind, from, to)
		if err != nil {
			return Elements{}, err
		}
		for _, sp := range spans {
			el := item.label(sp.index)
			el.Start, el.End = sp.start.In(zone), sp.end.In(zone)
			*item.dst = append(*item.dst, el)
		}
	}
	return out, nil
}

func plain(table []pair) func(int) Element {
	return func(i int) Element { return Element{Name: named(table, i+1)} }
}

// tithiLabel maps index 0-29 to IDs 1-30; the ID 30 is Amavasya.
func tithiLabel(i int) Element {
	paksha, number := i/15, i%15+1
	n := number
	if i == 29 {
		n = 16
	}
	name := named(tithiNames, n)
	name.ID = i + 1
	p := named(pakshaNames, paksha+1)
	return Element{Name: name, Paksha: &p, Number: number}
}

// padaLabel names the nakshatra and numbers its quarter.
func padaLabel(i int) Element {
	return Element{Name: named(nakshatraNames, i/4+1), Number: i%4 + 1}
}

// karanaLabel maps the 60 half-tithis to the 11 karanas.
func karanaLabel(i int) Element {
	var id int
	switch {
	case i == 0:
		id = 11 // Kimstughna
	case i >= 57:
		id = i - 57 + 8 // Shakuni, Chatushpada, Naga
	default:
		id = (i-1)%7 + 1
	}
	return Element{Name: named(karanaNames, id)}
}
