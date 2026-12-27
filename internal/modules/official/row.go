package official

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Field is one value the reader takes from a row of the day table.
type Field struct {
	Name string
	// Column is its place in the printed table, counting from the gate.
	Column int
}

// Fields are the values read from each day, in printed order.
var Fields = []Field{
	{"gate", 0}, {"tithi", 2}, {"tithi_ghadi", 3}, {"tithi_end", 4},
	{"nakshatra_ghadi", 6}, {"nakshatra_end", 7}, {"yoga_ghadi", 9}, {"yoga_end", 10},
	{"karana_ghadi", 12}, {"karana_end", 13}, {"dinaman", 16}, {"sunrise", 17}, {"sunset", 18},
}

// tolerance is the rounding the printed values allow, in minutes.
const tolerance = 1.5

// WholeDay stands for अहोरात्र, printed when something lasts past the next sunrise.
const WholeDay = "A"

// Values are one day's readings. A stacked cell holds two values split by ";".
type Values map[string]string

// Problem is a reading a person has to look at.
type Problem struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// pair parses "a:b" or "a|b".
func pair(s, sep string) (int, int, bool) {
	a, b, ok := strings.Cut(s, sep)
	x, errA := strconv.Atoi(a)
	y, errB := strconv.Atoi(b)
	return x, y, ok && errA == nil && errB == nil && x >= 0 && y >= 0 && y < 60
}

// Minutes is a printed clock time after midnight; past 24:00 is the next day.
func Minutes(s string) (float64, bool) {
	h, m, ok := pair(s, ":")
	return float64(h*60 + m), ok && h < 48
}

// ghadiMinutes is a ghadi|pala duration: a ghadi is 24 minutes.
func ghadiMinutes(s string) (float64, bool) {
	g, p, ok := pair(s, "|")
	return float64(g)*24 + float64(p)*0.4, ok && g <= 60
}

// Check looks for readings that cannot be right: an unreadable value, a wrong
// form, or a duration that disagrees with the clock time printed beside it.
func Check(v Values) []Problem {
	var out []Problem
	add := func(field, format string, args ...any) {
		out = append(out, Problem{field, fmt.Sprintf(format, args...)})
	}
	for _, f := range Fields {
		s := v[f.Name]
		if s == "" || strings.ContainsRune(s, Unknown) {
			add(f.Name, "could not be read")
			continue
		}
		for _, one := range strings.Split(s, ";") {
			ok := false
			switch {
			case one == WholeDay && (strings.HasSuffix(f.Name, "_end") || strings.HasSuffix(f.Name, "_ghadi")):
				ok = true
			case strings.HasSuffix(f.Name, "_end"), f.Name == "sunrise", f.Name == "sunset":
				_, ok = Minutes(one)
			case strings.HasSuffix(f.Name, "_ghadi"), f.Name == "dinaman":
				_, ok = ghadiMinutes(one)
			default:
				n, err := strconv.Atoi(one)
				ok = err == nil && n >= 1 && n <= 32
			}
			if !ok {
				add(f.Name, "%q is not the expected form", one)
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	rise, _ := Minutes(v["sunrise"])
	agree := func(duration, clock string, from float64) {
		d, c := strings.Split(v[duration], ";"), strings.Split(v[clock], ";")
		// 60 घडी stacked under a value means the next one lasts all day, and no
		// time is printed for it.
		if len(d) == len(c)+1 && d[len(d)-1] == "60|0" {
			d = d[:len(c)]
		}
		if len(d) != len(c) {
			add(clock, "has %d values but %s has %d", len(c), duration, len(d))
			return
		}
		for i := range d {
			if d[i] == WholeDay || c[i] == WholeDay {
				if d[i] != c[i] {
					add(clock, "%s does not go with %s", c[i], d[i])
				}
				continue
			}
			length, _ := ghadiMinutes(d[i])
			end, _ := Minutes(c[i])
			// A time after midnight is printed either past 24:00 or from 0:00.
			if math.Abs(from+length-end) > tolerance && math.Abs(from+length-end-24*60) > tolerance {
				add(clock, "%s after sunrise does not give %s", d[i], c[i])
			}
		}
	}
	for _, e := range []string{"tithi", "nakshatra", "yoga", "karana"} {
		agree(e+"_ghadi", e+"_end", rise)
	}
	agree("dinaman", "sunset", rise)
	return out
}
