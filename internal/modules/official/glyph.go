package official

import (
	"image"
	"math"
	"sort"
	"strings"
)

// The size every character is scaled to before it is compared.
const gw, gh = 20, 28

const (
	// sure is the largest mean difference at which a shape is taken as known.
	sure = 0.11
	// margin is how much closer the best character must be than the next one.
	margin = 0.03
)

// Unknown stands in a reading for a shape the reader has not learned.
const Unknown = '?'

// Glyph is the shape of one printed character: its ink scaled to gw by gh,
// and its size before scaling.
type Glyph struct {
	Char rune   `json:"char"`
	Ink  []byte `json:"ink"`
	W    int    `json:"w"`
	H    int    `json:"h"`
}

// tall is the least height of a digit; lower shapes are dots and marks.
const tall = 24

// Lines cuts a cell into its lines of characters, left to right. A cell has
// two lines where the panchanga stacks two values.
func Lines(b *Bitmap, cell image.Rectangle) [][]Glyph {
	var parts []shape
	for _, p := range shapes(b, cell) {
		parts = append(parts, p.part()...)
	}
	// The digits say where the lines are: their middles, top to bottom.
	var middles []int
	for _, p := range parts {
		if p.box.Dy() >= tall {
			middles = append(middles, (p.box.Min.Y+p.box.Max.Y)/2)
		}
	}
	sort.Ints(middles)
	var rows []int
	for _, m := range middles {
		if len(rows) == 0 || m-rows[len(rows)-1] > tall {
			rows = append(rows, m)
		}
	}
	if len(rows) == 0 {
		return nil
	}
	// Every other shape belongs to the line nearest it.
	lines := make([][]shape, len(rows))
	for _, p := range parts {
		middle, near := (p.box.Min.Y+p.box.Max.Y)/2, 0
		for i := range rows {
			if abs(middle-rows[i]) < abs(middle-rows[near]) {
				near = i
			}
		}
		lines[near] = append(lines[near], p)
	}
	out := make([][]Glyph, len(rows))
	for i, line := range lines {
		out[i] = characters(line)
	}
	return out
}

// part splits a mark taller than any character, and wide enough not to be a
// divider, at its thinnest row: digits of two stacked lines that touch.
func (s shape) part() []shape {
	h := s.box.Dy()
	if h <= 56 || s.box.Dx() < 14 {
		return []shape{s}
	}
	row := make([]int, h)
	for _, p := range s.points {
		row[p.Y-s.box.Min.Y]++
	}
	at := h / 3
	for y := h / 3; y < h*2/3; y++ {
		if row[y] < row[at] {
			at = y
		}
	}
	halves := make([]shape, 2)
	for _, p := range s.points {
		i := 0
		if p.Y-s.box.Min.Y >= at {
			i = 1
		}
		dot := image.Rectangle{p, p.Add(image.Pt(1, 1))}
		halves[i].points = append(halves[i].points, p)
		halves[i].box = halves[i].box.Union(dot)
	}
	return halves
}

// shapes finds the connected marks in a cell.
func shapes(b *Bitmap, cell image.Rectangle) []shape {
	seen := map[image.Point]bool{}
	var parts []shape
	for x := cell.Min.X; x < cell.Max.X; x++ {
		for y := cell.Min.Y; y < cell.Max.Y; y++ {
			p := image.Pt(x, y)
			if !b.At(x, y) || seen[p] {
				continue
			}
			seen[p] = true
			s := shape{box: image.Rectangle{p, p.Add(image.Pt(1, 1))}}
			for stack := []image.Point{p}; len(stack) > 0; {
				q := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				s.points = append(s.points, q)
				s.box = s.box.Union(image.Rectangle{q, q.Add(image.Pt(1, 1))})
				for dx := -1; dx <= 1; dx++ {
					for dy := -1; dy <= 1; dy++ {
						n := q.Add(image.Pt(dx, dy))
						if n.In(cell) && !seen[n] && b.At(n.X, n.Y) {
							seen[n] = true
							stack = append(stack, n)
						}
					}
				}
			}
			if len(s.points) > 8 {
				parts = append(parts, s)
			}
		}
	}
	return parts
}

// characters orders a line's shapes, joining those above each other, such as
// the two dots of a colon.
func characters(parts []shape) []Glyph {
	sort.Slice(parts, func(i, j int) bool { return parts[i].box.Min.X < parts[j].box.Min.X })
	var joined []shape
	for _, p := range parts {
		if n := len(joined); n > 0 {
			last := &joined[n-1]
			shared := min(last.box.Max.X, p.box.Max.X) - max(last.box.Min.X, p.box.Min.X)
			if shared*10 > min(last.box.Dx(), p.box.Dx())*6 {
				last.points = append(last.points, p.points...)
				last.box = last.box.Union(p.box)
				continue
			}
		}
		joined = append(joined, p)
	}
	out := make([]Glyph, len(joined))
	for i, s := range joined {
		out[i] = s.glyph()
	}
	return out
}

type shape struct {
	box    image.Rectangle
	points []image.Point
}

func (s shape) glyph() Glyph {
	w, h := s.box.Dx(), s.box.Dy()
	full := make([]bool, w*h)
	for _, p := range s.points {
		full[(p.Y-s.box.Min.Y)*w+p.X-s.box.Min.X] = true
	}
	g := Glyph{Ink: make([]byte, gw*gh), W: w, H: h}
	for y := range gh {
		for x := range gw {
			// The share of ink in the part of the shape this pixel covers.
			x0, y0 := x*w/gw, y*h/gh
			x1, y1 := max((x+1)*w/gw, x0+1), max((y+1)*h/gh, y0+1)
			n := 0
			for j := y0; j < y1; j++ {
				for i := x0; i < x1; i++ {
					if full[j*w+i] {
						n++
					}
				}
			}
			g.Ink[y*gw+x] = byte(255 * n / ((x1 - x0) * (y1 - y0)))
		}
	}
	return g
}

// distance is how unlike two shapes are, from 0 to about 1.
func distance(a, b Glyph) float64 {
	sum := 0
	for i := range a.Ink {
		sum += abs(int(a.Ink[i]) - int(b.Ink[i]))
	}
	// Scaling hides size, so a bar and a digit are told apart by it.
	size := math.Abs(float64(a.W-b.W))/float64(max(a.W, b.W)) + math.Abs(float64(a.H-b.H))/float64(max(a.H, b.H))
	return float64(sum)/float64(255*len(a.Ink)) + size/4
}

// Reader recognises characters by the shapes it has learned.
type Reader struct {
	Glyphs []Glyph
}

// Read returns the line as text, with Unknown for each shape it is not sure of.
func (r *Reader) Read(line []Glyph) string {
	var out strings.Builder
	for _, g := range line {
		best, next := math.Inf(1), math.Inf(1)
		char := rune(Unknown)
		for _, known := range r.Glyphs {
			d := distance(g, known)
			switch {
			case d < best:
				if known.Char != char {
					next = best
				}
				best, char = d, known.Char
			case d < next && known.Char != char:
				next = d
			}
		}
		if best > sure || next-best < margin {
			char = Unknown
		}
		out.WriteRune(char)
	}
	return out.String()
}

// Learn takes the text a person read for a line. It reports false when the text
// does not have one character for each shape, so nothing can be learned.
func (r *Reader) Learn(line []Glyph, text string) bool {
	chars := []rune(Normalise(text))
	if len(chars) != len(line) {
		return false
	}
	for i, g := range line {
		g.Char = chars[i]
		if !r.knows(g) {
			r.Glyphs = append(r.Glyphs, g)
		}
	}
	return true
}

// knows reports whether a shape this close is already stored for the character.
func (r *Reader) knows(g Glyph) bool {
	for _, k := range r.Glyphs {
		if k.Char == g.Char && distance(g, k) < 0.03 {
			return true
		}
	}
	return false
}

var normal = strings.NewReplacer(
	"०", "0", "१", "1", "२", "2", "३", "3", "४", "4", "५", "5", "६", "6", "७", "7", "८", "8", "९", "9",
	"।", "|", "॥", "|", " ", "",
)

// Normalise writes a reading with ASCII digits and one kind of divider.
func Normalise(s string) string { return normal.Replace(s) }
