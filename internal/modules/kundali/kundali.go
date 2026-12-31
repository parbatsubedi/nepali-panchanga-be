// Package kundali casts a birth chart: lagna and grahas in whole-sign houses,
// the navamsa, and the Vimshottari dasha. Grahas and lagna are modern (drik); the
// panchanga and dashas are by the Surya Siddhanta.
// It gives no interpretation. It is pure domain code.
package kundali

import (
	"context"
	"errors"
	"math"
	"time"

	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/graha"
	"nepali-panchanga-be/internal/modules/nakshatra"
	"nepali-panchanga-be/internal/modules/panchanga"
	"nepali-panchanga-be/internal/modules/rashi"
)

// Placement is where something falls in the birth chart and in the navamsa.
// Houses are whole signs counted from the lagna's sign.
type Placement struct {
	graha.Point
	House        int          `json:"house"`
	Navamsa      element.Name `json:"navamsa_rashi"`
	NavamsaHouse int          `json:"navamsa_house"`
}

type Graha struct {
	element.Name
	Placement
	Speed      float64 `json:"speed"` // degrees a day
	Combust    bool    `json:"combust"`
	Retrograde bool    `json:"retrograde"`
}

// Kundali is a birth chart.
type Kundali struct {
	Birth      time.Time          `json:"birth"`
	Lagna      Placement          `json:"lagna"`
	Grahas     []Graha            `json:"grahas"`
	Vara       element.Name       `json:"vara"`
	Panchanga  panchanga.Elements `json:"panchanga"` // at birth
	Dashas     []Dasha            `json:"vimshottari"`
	Tribhagi   []Period           `json:"tribhagi"`
	Yogini     []Period           `json:"yogini"`
	Samvatsara element.Name       `json:"samvatsara"`
	// The same dashas with the elapsed part not deducted (bhukti nakataeko):
	// the first period runs its full length from the birth.
	DashasUncut   []Dasha  `json:"vimshottari_uncut"`
	TribhagiUncut []Period `json:"tribhagi_uncut"`
	YoginiUncut   []Period `json:"yogini_uncut"`
	// Of the grahas' instant, for the strengths.
	ayanamsa, julian float64
	// The day of the birth runs from the sunrise before it to the next one.
	Sunrise time.Time `json:"sunrise"`
	Sunset  time.Time `json:"sunset"`
	Ishta   GhadiPala `json:"ishta_kaal"` // since sunrise
	Dinaman GhadiPala `json:"dinaman"`    // sunrise to sunset
	// In force at that sunrise, each with how long after it they end.
	Udaya Udaya `json:"udaya"`
	// Of the birth nakshatra: the time passed before birth and its whole length.
	Bhukta     GhadiPala            `json:"nakshatra_bhukta"`
	Bhabhoga   GhadiPala            `json:"nakshatra_bhabhoga"`
	LunarMonth panchanga.LunarMonth `json:"lunar_month"`
}

var errNoSunrise = errors.New("no sunrise or sunset found")

// Lasting is an element with the time from sunrise to its end.
type Lasting struct {
	panchanga.Element
	Ghadi GhadiPala `json:"ends_after_sunrise"`
}

type Udaya struct {
	Tithi     Lasting `json:"tithi"`
	Nakshatra Lasting `json:"nakshatra"`
	Yoga      Lasting `json:"yoga"`
	// Those that follow the sunrise tithi and nakshatra.
	NextTithi       element.Name  `json:"next_tithi"`
	NextTithiPaksha *element.Name `json:"next_tithi_paksha"`
	NextNakshatra   element.Name  `json:"next_nakshatra"`
}

// GhadiPala is a duration in the traditional units: 60 pala make a ghadi of 24
// minutes.
type GhadiPala struct {
	Ghadi int `json:"ghadi"`
	Pala  int `json:"pala"`
}

func ghadiPala(d time.Duration) GhadiPala {
	palas := int(d / (24 * time.Second))
	return GhadiPala{palas / 60, palas % 60}
}

// navamsaSign is the sign, 0 for Mesha, of the ninth part of a sign that a
// longitude falls in. The parts run through the zodiac in order from 0 Mesha.
func navamsaSign(longitude float64) int { return int(longitude*9/30) % 12 }

func house(sign, lagnaSign int) int { return (sign-lagnaSign+12)%12 + 1 }

func place(p, lagna graha.Point) Placement {
	n := navamsaSign(p.Longitude)
	return Placement{
		Point:        p,
		House:        house(p.Rashi.ID-1, lagna.Rashi.ID-1),
		Navamsa:      rashi.Moon.Label(n).Name,
		NavamsaHouse: house(n, navamsaSign(lagna.Longitude)),
	}
}

// Cast computes the chart for a birth instant and place.
func Cast(ctx context.Context, s *panchanga.Service, birth time.Time, loc panchanga.Location) (Kundali, error) {
	drik, err := s.WithMethod(panchanga.Drik)
	if err != nil {
		return Kundali{}, err
	}
	sky, err := drik.Grahas(birth, loc)
	if err != nil {
		return Kundali{}, err
	}
	drik.Saura(sky.Grahas, birth)
	at, err := drik.At(ctx, birth, loc)
	if err != nil {
		return Kundali{}, err
	}
	// As the national panchanga committee asks of a patro, the Sun, Moon,
	// panchanga and dashas follow the Surya Siddhanta. The other grahas and the
	// lagna stay modern.
	elements, longitudes, err := s.Traditional(ctx, birth, loc.Zone)
	if err != nil {
		return Kundali{}, err
	}
	out := Kundali{
		ayanamsa: sky.Ayanamsa, julian: sky.JulianTT,
		Birth: birth.In(loc.Zone), Lagna: place(sky.Lagna, sky.Lagna),
		Vara: at.Vara, Panchanga: elements,
	}
	for _, g := range sky.Grahas {
		out.Grahas = append(out.Grahas, Graha{g.Name, place(g.Point, sky.Lagna), g.Speed, Combust(g, sky.Grahas[0]), g.Retrograde})
	}
	y, m, d := out.Birth.Date()
	from := time.Date(y, m, d, 0, 0, 0, 0, loc.Zone)
	rise, set, err := drik.RiseSet(from, from.AddDate(0, 0, 1), loc, false)
	if err == nil && rise != nil && birth.Before(*rise) {
		rise, set, err = drik.RiseSet(from.AddDate(0, 0, -1), from, loc, false)
	}
	if err != nil {
		return Kundali{}, err
	}
	if rise == nil || set == nil {
		return Kundali{}, errNoSunrise
	}
	out.Sunrise, out.Sunset = rise.In(loc.Zone), set.In(loc.Zone)
	out.Ishta, out.Dinaman = ghadiPala(birth.Sub(*rise)), ghadiPala(set.Sub(*rise))
	star := elements.Nakshatra[0]
	dawn, _, err := s.Traditional(ctx, *rise, loc.Zone)
	if err != nil {
		return Kundali{}, err
	}
	lasting := func(e panchanga.Element) Lasting { return Lasting{e, ghadiPala(e.End.Sub(*rise))} }
	following := func(e panchanga.Element) (panchanga.Elements, error) {
		in, _, err := s.Traditional(ctx, e.End.Add(time.Minute), loc.Zone)
		return in, err
	}
	afterTithi, err := following(dawn.Tithi[0])
	if err != nil {
		return Kundali{}, err
	}
	afterStar, err := following(dawn.Nakshatra[0])
	if err != nil {
		return Kundali{}, err
	}
	out.Udaya = Udaya{
		Tithi: lasting(dawn.Tithi[0]), Nakshatra: lasting(dawn.Nakshatra[0]), Yoga: lasting(dawn.Yoga[0]),
		NextTithi: afterTithi.Tithi[0].Name, NextTithiPaksha: afterTithi.Tithi[0].Paksha, NextNakshatra: afterStar.Nakshatra[0].Name,
	}
	out.Bhukta, out.Bhabhoga = ghadiPala(birth.Sub(star.Start)), ghadiPala(star.End.Sub(star.Start))
	if out.LunarMonth, err = drik.LunarMonth(birth, loc.Zone); err != nil {
		return Kundali{}, err
	}
	stars := longitudes.Moon / nakshatra.Kind.Degrees
	out.Dashas, out.DashasUncut = Vimshottari(stars, out.Birth), Vimshottari(math.Floor(stars), out.Birth)
	out.Tribhagi, out.TribhagiUncut = Tribhagi(stars, out.Birth), Tribhagi(math.Floor(stars), out.Birth)
	out.Yogini, out.YoginiUncut = Yogini(stars, out.Birth), Yogini(math.Floor(stars), out.Birth)
	if out.Samvatsara, err = samvatsara(drik, birth, loc.Zone); err != nil {
		return Kundali{}, err
	}
	return out, nil
}
