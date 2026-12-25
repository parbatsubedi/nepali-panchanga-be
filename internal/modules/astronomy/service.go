package astronomy

import (
	"errors"
	"time"
)

const (
	// EngineVersion changes whenever calculated values can change.
	EngineVersion = "0.4.0"
	// ProfileID names an immutable methodology: apparent geocentric
	// longitudes, mean Lahiri ayanamsa, Espenak-Meeus delta T, and rise/set of
	// the upper limb at a sea-level horizon with 34' refraction.
	ProfileID = "drik-lahiri-v1"

	MinYear = 1900
	MaxYear = 2100
)

var ErrOutOfRange = errors.New("instant is outside the supported years 1900-2100")

// Body holds both longitudes of one body, in degrees.
type Body struct {
	Tropical float64
	Sidereal float64
	Latitude float64
	Distance float64 // Sun: AU; Moon: km
}

type Positions struct {
	Instant   time.Time // UTC
	JulianUT  float64
	JulianTT  float64
	DeltaT    float64 // seconds
	Ayanamsa  float64 // degrees, mean
	Nutation  float64 // degrees, in longitude
	Obliquity float64 // degrees, true
	Sun       Body
	Moon      Body
	Profile   string
	Engine    string
	Ephemeris string
}

type Service struct{ eph Ephemeris }

func NewService(eph Ephemeris) *Service { return &Service{eph: eph} }

// Positions returns Sun and Moon degrees at an instant.
func (s *Service) Positions(at time.Time) (Positions, error) {
	at = at.UTC()
	if at.Year() < MinYear || at.Year() > MaxYear {
		return Positions{}, ErrOutOfRange
	}
	p := s.AtJDE(JDE(at))
	p.Instant = at
	return p, nil
}

// AtJDE returns the degrees at a Julian day in Terrestrial Time. It does not
// check the supported range; callers validate their input first.
func (s *Service) AtJDE(jde float64) Positions {
	ayanamsa, nutation := MeanLahiri(jde), s.eph.Nutation(jde)
	// The sidereal zero point does not nutate, so nutation is removed from
	// the apparent longitude along with the mean ayanamsa.
	body := func(p Position) Body {
		return Body{
			Tropical: p.Longitude,
			Sidereal: Normalize(p.Longitude - nutation - ayanamsa),
			Latitude: p.Latitude,
			Distance: p.Distance,
		}
	}
	at := TimeFromJDE(jde)
	jd := JulianDay(at)
	return Positions{
		Instant: at, JulianUT: jd, JulianTT: jde, DeltaT: (jde - jd) * 86400,
		Ayanamsa: ayanamsa, Nutation: nutation, Obliquity: s.eph.Obliquity(jde),
		Sun: body(s.eph.Sun(jde)), Moon: body(s.eph.Moon(jde)),
		Profile: ProfileID, Engine: EngineVersion, Ephemeris: s.eph.Name(),
	}
}
