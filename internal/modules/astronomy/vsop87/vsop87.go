// Package vsop87 evaluates the VSOP87D planetary series and reduces them to
// geocentric positions. It uses only the standard library.
package vsop87

import (
	"bufio"
	"embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

//go:embed data/VSOP87D.*
var files embed.FS

// Planet names a series.
type Planet int

const (
	Mercury Planet = iota
	Venus
	Earth
	Mars
	Jupiter
	Saturn
)

var extensions = [...]string{"mer", "ven", "ear", "mar", "jup", "sat"}

type term struct{ a, b, c float64 }

// Series holds one planet: variable (L, B, R), power of T, terms.
type Series [3][6][]term

var load = sync.OnceValues(func() (*[len(extensions)]Series, error) {
	var all [len(extensions)]Series
	for i, ext := range extensions {
		if err := parse(&all[i], "data/VSOP87D."+ext); err != nil {
			return nil, err
		}
	}
	return &all, nil
})

// Load reads the series once, so that a bad file fails at start-up.
func Load() error {
	_, err := load()
	return err
}

func parse(s *Series, name string) error {
	data, err := files.ReadFile(name)
	if err != nil {
		return err
	}
	variable, power, count := 0, 0, 0
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, " VSOP87") {
			var err1, err2 error
			variable, err1 = strconv.Atoi(line[41:42])
			power, err2 = strconv.Atoi(line[59:60])
			if err1 != nil || err2 != nil || variable < 1 || variable > 3 || power > 5 {
				return fmt.Errorf("%s: bad header %q", name, line)
			}
			continue
		}
		f := strings.Fields(line)
		if len(f) < 3 || variable == 0 {
			return fmt.Errorf("%s: bad term %q", name, line)
		}
		var v [3]float64
		for i, field := range f[len(f)-3:] {
			if v[i], err = strconv.ParseFloat(field, 64); err != nil {
				return fmt.Errorf("%s: bad term %q: %w", name, line, err)
			}
		}
		s[variable-1][power] = append(s[variable-1][power], term{v[0], v[1], v[2]})
		count++
	}
	if count < 1000 {
		return fmt.Errorf("%s: only %d terms loaded", name, count)
	}
	return sc.Err()
}

// Heliocentric returns longitude and latitude in radians and the distance in
// astronomical units, at a Julian day in Terrestrial Time. Load must succeed
// first.
func Heliocentric(p Planet, jde float64) (l, b, r float64) {
	all, err := load()
	if err != nil {
		panic(err)
	}
	tau := (jde - 2451545) / 365250 // Julian millennia
	var out [3]float64
	for v := range out {
		for power := 5; power >= 0; power-- {
			var sum float64
			for _, t := range all[p][v][power] {
				sum += t.a * math.Cos(t.b+t.c*tau)
			}
			out[v] = out[v]*tau + sum
		}
	}
	return out[0], out[1], out[2]
}

func rectangular(p Planet, jde float64) (x, y, z float64) {
	l, b, r := Heliocentric(p, jde)
	return r * math.Cos(b) * math.Cos(l), r * math.Cos(b) * math.Sin(l), r * math.Sin(b)
}

// Longitude returns a planet's geocentric longitude in degrees, referred to the
// mean equinox of date (FK5), without nutation. Planet and Earth are both taken
// one light time earlier, which allows for light time and aberration together.
func Longitude(p Planet, jde float64) float64 {
	const lightDaysPerAU = 0.0057755183
	var x, y, delay float64
	for range 3 {
		px, py, pz := rectangular(p, jde-delay)
		ex, ey, ez := rectangular(Earth, jde-delay)
		x, y = px-ex, py-ey
		z := pz - ez
		delay = lightDaysPerAU * math.Sqrt(x*x+y*y+z*z)
	}
	lon := math.Atan2(y, x)*180/math.Pi - 0.09033/3600
	return math.Mod(lon+360, 360)
}
