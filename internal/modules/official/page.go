// Package official reads the printed tables of an official panchanga, so that
// its values can be checked by a person and then shown in place of calculated ones.
package official

import (
	"image"
	"image/color"
	"sort"
)

// Sizes below are in pixels of a page rendered at DPI.
const (
	DPI = 400
	// ink is the gray level under which a pixel counts as printed.
	ink = 140
	// gap is the widest break in a rule that is still one rule.
	gap = 8
)

// Bitmap is a page as ink and paper.
type Bitmap struct {
	W, H int
	pix  []bool
}

// NewBitmap thresholds a rendered page.
func NewBitmap(img image.Image) *Bitmap {
	r := img.Bounds()
	b := &Bitmap{W: r.Dx(), H: r.Dy(), pix: make([]bool, r.Dx()*r.Dy())}
	for y := range b.H {
		for x := range b.W {
			g := color.GrayModel.Convert(img.At(r.Min.X+x, r.Min.Y+y)).(color.Gray)
			b.pix[y*b.W+x] = g.Y <= ink
		}
	}
	return b
}

// At reports whether the pixel is printed.
func (b *Bitmap) At(x, y int) bool {
	return x >= 0 && y >= 0 && x < b.W && y < b.H && b.pix[y*b.W+x]
}

// Table is the ruled day table of a page: cell boxes by row and column.
type Table [][]image.Rectangle

type rule struct{ y, x0, x1 int }

// longRules finds the horizontal lines at least a fifth of the page wide.
func longRules(b *Bitmap) []rule {
	var out []rule
	for y := range b.H {
		best, start, last := rule{y: y}, -1, -1
		// Small breaks in a printed rule are bridged.
		for x := 0; x <= b.W+gap; x++ {
			switch {
			case b.At(x, y) || b.At(x, y+1):
				if start < 0 {
					start = x
				}
				last = x
			case start >= 0 && x-last > gap:
				if last+1-start > best.x1-best.x0 {
					best.x0, best.x1 = start, last+1
				}
				start = -1
			}
		}
		if best.x1-best.x0 < b.W/5 {
			continue
		}
		// A printed rule is several pixels thick: keep its longest row.
		if n := len(out); n > 0 && y-out[n-1].y <= 6 {
			if best.x1-best.x0 > out[n-1].x1-out[n-1].x0 {
				out[n-1] = best
			}
			continue
		}
		out = append(out, best)
	}
	return out
}

// lastColumn is the place of the last value read, the sunset.
const lastColumn = 18

// FindTable returns the topmost evenly ruled rows that have the day columns.
func FindTable(b *Bitmap) (Table, bool) {
	rules := longRules(b)
	for i := 0; i+3 < len(rules); i++ {
		pitch := rules[i+1].y - rules[i].y
		if pitch < b.H/80 || pitch > b.H/20 {
			continue
		}
		ys := []int{rules[i].y, rules[i+1].y}
		// Rows keep their spacing to the foot of the table. Lines of other
		// boxes on the same height are passed over.
		for _, next := range rules[i+2:] {
			step := next.y - ys[len(ys)-1]
			if abs(next.x0-rules[i].x0) > 90 || step < pitch*3/4 {
				continue
			}
			if abs(step-pitch) > pitch/8 {
				break
			}
			ys = append(ys, next.y)
		}
		if len(ys) < 4 {
			continue
		}
		cols := columns(b, rules[i].x0, rules[i].x1, ys[0], ys[len(ys)-1])
		// The day table has a column for each value; other tables have fewer.
		if len(cols) <= lastColumn+1 {
			continue
		}
		var t Table
		for k := 0; k+1 < len(ys); k++ {
			var row []image.Rectangle
			for c := 0; c+1 < len(cols); c++ {
				row = append(row, image.Rect(cols[c]+6, ys[k]+6, cols[c+1]-4, ys[k+1]-3))
			}
			t = append(t, row)
		}
		return t, true
	}
	return nil, false
}

// columns finds the vertical rules that cross most of the rows.
func columns(b *Bitmap, x0, x1, top, bottom int) []int {
	var out []int
	for x := max(x0-6, 0); x < min(x1+6, b.W); x++ {
		n := 0
		for y := top; y < bottom; y++ {
			if b.At(x, y) {
				n++
			}
		}
		if n*100 < (bottom-top)*80 {
			continue
		}
		if len(out) > 0 && x-out[len(out)-1] <= 20 {
			continue
		}
		out = append(out, x)
	}
	sort.Ints(out)
	return out
}

func abs(v int) int { return max(v, -v) }
