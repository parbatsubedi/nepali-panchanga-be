// Command elpcheck validates the ELP 2000-82B Moon theory for research. It is
// not part of the application: it reads the authors' files from a directory
// outside the repository, which the project does not redistribute.
//
//	go run ./cmd/elpcheck -data ../reference-data/elp2000-82b/original
//
// Section numbers refer to the authors' notice elp82b.ps.
package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"nepali-panchanga-be/internal/modules/astronomy/meeus"
)

const (
	arcsecPerRad = 206264.81
	rad          = math.Pi / 180
	a0           = 384747.980674 // km, sect. 6
	precession   = 5029.0966     // "/century in J2000, sect. 6
)

// poly is a polynomial in Julian centuries TDB from J2000, in arcseconds.
type poly [5]float64

func (p poly) at(t float64) float64 {
	return p[0] + t*(p[1]+t*(p[2]+t*(p[3]+t*p[4])))
}

func (p poly) sub(q poly) (r poly) {
	for i := range r {
		r[i] = p[i] - q[i]
	}
	return r
}

func (p poly) linear() poly { return poly{p[0], p[1]} }

func dms(d, m, s float64) float64 { return d*3600 + m*60 + s }

// Arguments fitted to DE200/LE200, sect. 7.
var (
	w1    = poly{dms(218, 18, 59.95571), 1732559343.73604, -5.8883, 0.006604, -0.00003169}
	w2    = poly{dms(83, 21, 11.67475), 14643420.2632, -38.2776, -0.045047, 0.00021301}
	w3    = poly{dms(125, 2, 40.39816), -6967919.3622, 6.3622, 0.007625, -0.00003586}
	earth = poly{dms(100, 27, 59.22059), 129597742.2758, -0.0202, 0.000009, 0.00000015}
	peri  = poly{dms(102, 56, 14.42753), 1161.2283, 0.5327, -0.000138}

	argD  = w1.sub(earth).sub(poly{-dms(180, 0, 0)}) // W1 - T + 180°
	argLs = earth.sub(peri)                          // l'
	argL  = w1.sub(w2)
	argF  = w1.sub(w3)

	// Mercury, Venus, Mars, Jupiter, Saturn, Uranus, Neptune: table F.
	planets = []poly{
		{dms(252, 15, 3.25986), 538101628.68898},
		{dms(181, 58, 47.28305), 210664136.43355},
		{dms(355, 25, 59.78866), 68905077.59284},
		{dms(34, 21, 5.34212), 10925660.42861},
		{dms(50, 4, 38.89694), 4399609.65932},
		{dms(314, 3, 18.01841), 1542481.19393},
		{dms(304, 20, 55.19575), 786550.32074},
	}
)

type term struct {
	amp, phase float64
	args       []poly
	mult       []float64
}

type file struct {
	terms  []term
	coord  int // 0 longitude, 1 latitude, 2 distance
	power  int // multiplied by t^power
	cosine bool
}

// mainCorrection applies the fit to DE200/LE200 to a main problem amplitude (sect. 7).
func mainCorrection(a float64, b []float64, distance bool) float64 {
	const (
		nu     = 1732559343.18
		nPrime = 129597742.34
		muP    = 3.040423956e-6
		dNu    = 0.55604
		dE     = 0.01789
		dGamma = -0.08066
		dNp    = -0.0642
		dEp    = -0.12879
	)
	m := nPrime / nu
	alpha := math.Cbrt(muP * m * m) // a0/a', from equation (3)
	k := b[0] + 2*alpha/(3*m)*b[4]
	first := k
	if distance {
		first += 2 * a / (3 * m)
	}
	return a - m*first*dNu/nu + k*dNp/nu + (b[1]*dGamma+b[2]*dE+b[3]*dEp)/arcsecPerRad
}

// fields cuts a fixed-width record; widths below zero are skipped.
func fields(line string, widths []int) ([]float64, error) {
	var out []float64
	pos := 0
	for _, w := range widths {
		n := max(w, -w)
		if pos+n > len(line) {
			return nil, fmt.Errorf("short record %q", line)
		}
		if w > 0 {
			v, err := strconv.ParseFloat(strings.TrimSpace(line[pos:pos+n]), 64)
			if err != nil {
				return nil, fmt.Errorf("record %q: %w", line, err)
			}
			out = append(out, v)
		}
		pos += n
	}
	return out, nil
}

func repeat(n int, ws ...int) (out []int) {
	for range n {
		out = append(out, ws...)
	}
	return out
}

// load reads file ELPn. prec is the truncation level in arcseconds; 0 keeps all.
func load(dir string, n int, prec float64) (file, error) {
	out := file{coord: (n - 1) % 3}
	var widths []int
	var args []poly
	delaunay := []poly{argD.linear(), argLs.linear(), argL.linear(), argF.linear()}
	planet := func(i int) poly { return planets[i] }
	switch {
	case n <= 3: // main problem: i1..i4, A, B1..B6
		widths = append(repeat(4, 3), append([]int{-2, 13}, repeat(6, -2, 10)...)...)
		args = []poly{argD, argLs, argL, argF}
		out.cosine = n == 3
	case n <= 9 || n >= 22: // i1..i5 (zeta first), phase, amplitude
		widths = append(repeat(5, 3), -1, 9, -1, 9)
		zeta := w1.linear()
		zeta[1] += precession
		args = append([]poly{zeta}, delaunay...)
	default: // planetary: i1..i11, phase, amplitude
		widths = append(repeat(11, 3), -1, 9, -1, 9)
		args = []poly{planet(0), planet(1), earth.linear(), planet(2), planet(3), planet(4), planet(5)}
		if n <= 15 {
			args = append(args, planet(6), delaunay[0], delaunay[2], delaunay[3])
		} else {
			args = append(args, delaunay...)
		}
	}
	switch {
	case n >= 34:
		out.power = 2
	case (n >= 7 && n <= 9) || (n >= 13 && n <= 15) || (n >= 19 && n <= 21) || (n >= 25 && n <= 27):
		out.power = 1
	}
	limit := prec
	if out.coord == 2 {
		limit = prec / arcsecPerRad * a0
	}

	f, err := os.Open(filepath.Join(dir, fmt.Sprintf("ELP%d", n)))
	if err != nil {
		return out, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Scan() // title
	for sc.Scan() {
		v, err := fields(sc.Text(), widths)
		if err != nil {
			return out, fmt.Errorf("ELP%d: %w", n, err)
		}
		t := term{args: args, mult: v[:len(args)]}
		if n <= 3 {
			t.amp = mainCorrection(v[4], v[5:], n == 3)
		} else {
			t.phase, t.amp = v[len(args)]*3600, v[len(args)+1]
		}
		if math.Abs(t.amp) >= limit {
			out.terms = append(out.terms, t)
		}
	}
	return out, sc.Err()
}

type theory []file

func read(dir string, prec float64) (theory, int, error) {
	var th theory
	count := 0
	for n := 1; n <= 36; n++ {
		f, err := load(dir, n, prec)
		if err != nil {
			return nil, 0, err
		}
		th = append(th, f)
		count += len(f.terms)
	}
	return th, count, nil
}

// spherical returns longitude and latitude in radians, referred to the inertial
// mean ecliptic of date and departure point, and distance in km (sect. 8).
func (th theory) spherical(t float64) (v, u, r float64) {
	var sum [3]float64
	for _, f := range th {
		var s float64
		for _, term := range f.terms {
			arg := term.phase
			for i, m := range term.mult {
				if m != 0 {
					arg += m * term.args[i].at(t)
				}
			}
			arg = math.Mod(arg, 1296000) / arcsecPerRad
			if f.cosine {
				s += term.amp * math.Cos(arg)
			} else {
				s += term.amp * math.Sin(arg)
			}
		}
		sum[f.coord] += s * math.Pow(t, float64(f.power))
	}
	v = math.Mod(w1.at(t)+sum[0], 1296000) / arcsecPerRad
	return v, sum[1] / arcsecPerRad, sum[2]
}

// j2000 gives rectangular km on the inertial mean ecliptic and equinox of J2000.
func (th theory) j2000(jd float64) [3]float64 {
	t := (jd - 2451545) / 36525
	v, u, r := th.spherical(t)
	x, y, z := r*math.Cos(v)*math.Cos(u), r*math.Sin(v)*math.Cos(u), r*math.Sin(u)
	p := t * (0.10180391e-4 + t*(0.47020439e-6+t*(-0.5417367e-9+t*(-0.2507948e-11+t*0.463486e-14))))
	q := t * (-0.113469002e-3 + t*(0.12372674e-6+t*(0.12654170e-8+t*(-0.1371808e-11+t*-0.320334e-14))))
	s := math.Sqrt(1 - p*p - q*q)
	return [3]float64{
		(1-2*p*p)*x + 2*p*q*y + 2*p*s*z,
		2*p*q*x + (1-2*q*q)*y - 2*q*s*z,
		-2*p*s*x + 2*q*s*y + (1-2*p*p-2*q*q)*z,
	}
}

// Table H, the authors' check values with all terms.
var checks = []struct {
	jd      float64
	x, y, z float64
}{
	{2469000.5, -361602.98536, 44996.99510, -30696.65316},
	{2449000.5, -363132.34248, 35863.65378, -33196.00409},
	{2429000.5, -371577.58161, 75271.14315, -32227.94618},
	{2409000.5, -373896.15893, 127406.79129, -30037.79225},
	{2389000.5, -346331.77361, 206365.40364, -28502.11732},
}

// apparent is the longitude of date in degrees, for comparison with Horizons:
// light time, precession (sect. 8) and nutation (supplied by the caller).
func (th theory) apparent(jde, nutation float64) (lon, lat float64) {
	_, _, r := th.spherical((jde - 2451545) / 36525)
	t := (jde - r/299792.458/86400 - 2451545) / 36525
	v, u, _ := th.spherical(t)
	pa := t * (5029.0966 + t*(1.1120+t*(0.000077-t*0.00002353)))
	return math.Mod(v/rad+pa/3600+nutation+720, 360), u / rad
}

func main() {
	dir := flag.String("data", "", "directory holding ELP1..ELP36")
	fixtures := flag.String("horizons", "tests/testdata/astronomy/horizons_moon.csv", "JPL Horizons longitudes")
	flag.Parse()
	full, count, err := read(*dir, 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("terms: %d\n\nTable H (difference in metres)\n", count)
	for _, c := range checks {
		p := full.j2000(c.jd)
		fmt.Printf("  %.1f  dx %7.3f  dy %7.3f  dz %7.3f\n", c.jd, (p[0]-c.x)*1000, (p[1]-c.y)*1000, (p[2]-c.z)*1000)
	}

	f, err := os.Open(*fixtures)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		log.Fatal(err)
	}
	library, err := meeus.New()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\nAgainst JPL Horizons, apparent longitude (arcseconds)\n  jde  elp  current")
	var worst, worstLib, worstLat float64
	for _, row := range rows[1:] {
		jde, _ := strconv.ParseFloat(row[0], 64)
		want, _ := strconv.ParseFloat(row[1], 64)
		wantLat, _ := strconv.ParseFloat(row[2], 64)
		lon, lat := full.apparent(jde, library.Nutation(jde))
		d := math.Remainder(lon-want, 360) * 3600
		old := math.Remainder(library.Moon(jde).Longitude-want, 360) * 3600
		worst, worstLib = max(worst, math.Abs(d)), max(worstLib, math.Abs(old))
		worstLat = max(worstLat, math.Abs(lat-wantLat)*3600)
		fmt.Printf("  %.2f  %7.2f  %7.2f\n", jde, d, old)
	}
	fmt.Printf("worst longitude: elp %.2f, current %.2f; elp latitude %.2f (%d instants)\n", worst, worstLib, worstLat, len(rows)-1)

	fmt.Println("\nTruncation, against all terms, every 37.3 days 1900-2100")
	for _, prec := range []float64{0.0001, 0.001, 0.01} {
		th, n, err := read(*dir, prec)
		if err != nil {
			log.Fatal(err)
		}
		var w float64
		for jd := 2415020.5; jd < 2488070; jd += 37.3 {
			t := (jd - 2451545) / 36525
			a, _, _ := full.spherical(t)
			b, _, _ := th.spherical(t)
			w = max(w, math.Abs(math.Remainder(a-b, 2*math.Pi))*arcsecPerRad)
		}
		fmt.Printf("  threshold %g\": %d terms, worst longitude error %.3f\"\n", prec, n, w)
	}
}
