// Package meeus implements astronomy.Ephemeris: the Sun from the full VSOP87D
// Earth series, the Moon from Meeus, Astronomical Algorithms, chapter 47.
package meeus

import (
	"bufio"
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/soniakeys/meeus/v3/moonposition"
	"github.com/soniakeys/meeus/v3/nutation"

	"nepali-panchanga-be/internal/modules/astronomy"
)

//go:embed data/VSOP87D.ear
var earthData string

const arcsec = 1.0 / 3600

type term struct{ a, b, c float64 }

// Ephemeris is immutable after New and safe for concurrent use.
type Ephemeris struct {
	earth [3][6][]term // variable (L, B, R), power of T, terms
}

func New() (*Ephemeris, error) {
	e := &Ephemeris{}
	variable, power, count := 0, 0, 0
	sc := bufio.NewScanner(strings.NewReader(earthData))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, " VSOP87") {
			var err1, err2 error
			variable, err1 = strconv.Atoi(line[41:42])
			power, err2 = strconv.Atoi(line[59:60])
			if err1 != nil || err2 != nil || variable < 1 || variable > 3 || power > 5 {
				return nil, fmt.Errorf("vsop87: bad header %q", line)
			}
			continue
		}
		f := strings.Fields(line)
		if len(f) < 3 {
			return nil, fmt.Errorf("vsop87: bad term %q", line)
		}
		var v [3]float64
		for i, s := range f[len(f)-3:] {
			x, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return nil, fmt.Errorf("vsop87: bad term %q: %w", line, err)
			}
			v[i] = x
		}
		e.earth[variable-1][power] = append(e.earth[variable-1][power], term{v[0], v[1], v[2]})
		count++
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if count < 2000 {
		return nil, fmt.Errorf("vsop87: only %d terms loaded", count)
	}
	return e, nil
}

func (e *Ephemeris) Name() string { return "vsop87d+meeus47" }

// series evaluates one VSOP87 variable; tau is in Julian millennia from J2000.
func (e *Ephemeris) series(variable int, tau float64) float64 {
	var sum float64
	for p := 5; p >= 0; p-- {
		var s float64
		for _, t := range e.earth[variable][p] {
			s += t.a * math.Cos(t.b+t.c*tau)
		}
		sum = sum*tau + s
	}
	return sum
}

func (e *Ephemeris) Sun(jde float64) astronomy.Position {
	tau := (jde - 2451545) / 365250
	l := e.series(0, tau) * 180 / math.Pi
	b := e.series(1, tau) * 180 / math.Pi
	r := e.series(2, tau) // astronomical units
	// Geocentric, converted to FK5, then nutation and aberration.
	lon := l + 180 - 0.09033*arcsec + e.Nutation(jde) - 20.4898*arcsec/r
	return astronomy.Position{Longitude: astronomy.Normalize(lon), Latitude: -b, Distance: r}
}

func (e *Ephemeris) Moon(jde float64) astronomy.Position {
	lon, lat, dist := moonposition.Position(jde)
	return astronomy.Position{
		Longitude: astronomy.Normalize(lon.Deg() + e.Nutation(jde)),
		Latitude:  lat.Deg(),
		Distance:  dist,
	}
}

func (e *Ephemeris) Nutation(jde float64) float64 {
	dpsi, _ := nutation.Nutation(jde)
	return dpsi.Deg()
}

// Obliquity is the mean obliquity plus nutation in obliquity (Meeus, ch. 22).
func (e *Ephemeris) Obliquity(jde float64) float64 {
	_, dEps := nutation.Nutation(jde)
	return (nutation.MeanObliquity(jde) + dEps).Deg()
}
