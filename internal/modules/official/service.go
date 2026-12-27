package official

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"nepali-panchanga-be/internal/modules/calendar"
)

// The shapes learned from the 2083 rashtriya panchanga.
//
//go:embed data/glyphs.json
var seed []byte

var (
	ErrNotPDF   = errors.New("the file is not a readable PDF")
	ErrNotFound = errors.New("no such upload or page")
	ErrNoTable  = errors.New("no day table was found on this page")
	ErrRows     = errors.New("the rows cannot be approved")
)

// Expected is what our own calculation gives for a day, in minutes after its
// midnight.
type Expected struct {
	Sunrise, Sunset, Nakshatra, Yoga float64
	// Halves are the karana boundaries of the day: the printed karana ends at one
	// of them, and so does the printed tithi.
	Halves []float64
}

// Almanac calculates a civil date, for comparison with the printed one.
type Almanac func(ctx context.Context, ad time.Time) (Expected, error)

// Row is one day as read, waiting for a person.
type Row struct {
	Date     string    `json:"date"`
	Values   Values    `json:"values"`
	Problems []Problem `json:"problems"`
	// Cells are pictures of the printed values that have a problem.
	Cells map[string]string `json:"cells,omitempty"`
}

// Approved is a row a person has accepted.
type Approved struct {
	Date   string `json:"date"`
	Values Values `json:"values"`
	// AsPrinted accepts values that fail a check because the page prints them so.
	AsPrinted bool `json:"as_printed"`
}

// Day is a verified day of the official panchanga.
type Day struct {
	Date      string `json:"date"`
	Values    Values `json:"values"`
	AsPrinted bool   `json:"as_printed,omitempty"`
	Upload    string `json:"upload"`
	Page      int    `json:"page"`
	Approved  string `json:"approved_at"`
}

// Service keeps uploads, the learned shapes and the approved days under dir.
// Approvals are added as new files and never overwritten.
type Service struct {
	dir     string
	cal     *calendar.Calendar
	almanac Almanac
	mu      sync.Mutex
}

func NewService(dir string, cal *calendar.Calendar, almanac Almanac) *Service {
	return &Service{dir: dir, cal: cal, almanac: almanac}
}

// The places of the two values that mark a row as a day.
const dinamanColumn, sunriseColumn = 16, 17

var uploadID = regexp.MustCompile(`^[0-9]{8}T[0-9]{9}$`)

// Upload stores a PDF and returns its id and number of pages.
func (s *Service) Upload(ctx context.Context, pdf []byte) (string, int, error) {
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return "", 0, ErrNotPDF
	}
	id := strings.Replace(time.Now().UTC().Format("20060102T150405.000"), ".", "", 1)
	dir := filepath.Join(s.dir, "uploads", id)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", 0, err
	}
	path := filepath.Join(dir, "source.pdf")
	if err := os.WriteFile(path, pdf, 0o640); err != nil {
		return "", 0, err
	}
	out, err := exec.CommandContext(ctx, "pdfinfo", path).Output()
	if err != nil {
		return "", 0, ErrNotPDF
	}
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "Pages:"); ok {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			return id, n, err
		}
	}
	return "", 0, ErrNotPDF
}

// page renders one page and finds its table.
func (s *Service) page(ctx context.Context, id string, n int) (*Bitmap, Table, error) {
	if !uploadID.MatchString(id) || n < 1 || n > 500 {
		return nil, nil, ErrNotFound
	}
	dir := filepath.Join(s.dir, "uploads", id)
	file := filepath.Join(dir, fmt.Sprintf("page-%d", n))
	if _, err := os.Stat(file + ".png"); err != nil {
		cmd := exec.CommandContext(ctx, "pdftoppm", "-r", strconv.Itoa(DPI), "-png",
			"-singlefile", "-f", strconv.Itoa(n), "-l", strconv.Itoa(n), filepath.Join(dir, "source.pdf"), file)
		if err := cmd.Run(); err != nil {
			return nil, nil, ErrNotFound
		}
	}
	f, err := os.Open(file + ".png")
	if err != nil {
		return nil, nil, ErrNotFound
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, nil, err
	}
	b := NewBitmap(img)
	table, ok := FindTable(b)
	if ok {
		r, err := s.reader()
		if err != nil {
			return nil, nil, err
		}
		table = days(r, b, table)
	}
	if len(table) == 0 {
		return nil, nil, ErrNoTable
	}
	return b, table, nil
}

// days drops ruled rows below the table that hold no day: every day prints a
// sunrise, "5:39", and a day length, "32|7".
func days(r *Reader, b *Bitmap, t Table) Table {
	return slices.DeleteFunc(t, func(row []image.Rectangle) bool {
		return !strings.Contains(text(r, Lines(b, row[sunriseColumn])), ":") &&
			!strings.Contains(text(r, Lines(b, row[dinamanColumn])), "|")
	})
}

// reader has the shapes shipped with the service and those learned since.
func (s *Service) reader() (*Reader, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, "glyphs.json"))
	if errors.Is(err, os.ErrNotExist) {
		data, err = seed, nil
	}
	if err != nil {
		return nil, err
	}
	var r Reader
	return &r, json.Unmarshal(data, &r.Glyphs)
}

// text reads a cell, stacked lines split by ";". अहोरात्र is one shape.
func text(r *Reader, lines [][]Glyph) string {
	parts := make([]string, len(lines))
	for i, l := range lines {
		parts[i] = r.Read(l)
	}
	return strings.Join(parts, ";")
}

// dates gives the BS date of each of n rows from the first.
func (s *Service) dates(start string, n int) ([]calendar.Date, []time.Time, error) {
	first, err := calendar.Parse(start)
	if err != nil {
		return nil, nil, err
	}
	ad, err := s.cal.ToAD(first)
	if err != nil {
		return nil, nil, err
	}
	bs, civil := make([]calendar.Date, n), make([]time.Time, n)
	for i := range n {
		civil[i] = ad.AddDate(0, 0, i)
		if bs[i], err = s.cal.FromAD(civil[i]); err != nil {
			return nil, nil, err
		}
	}
	return bs, civil, nil
}

// Read reads a page whose first row is the BS date start. It also returns the
// date the next page starts on.
func (s *Service) Read(ctx context.Context, id string, page int, start string) ([]Row, string, error) {
	b, table, err := s.page(ctx, id, page)
	if err != nil {
		return nil, "", err
	}
	bs, ad, err := s.dates(start, len(table))
	if err != nil {
		return nil, "", err
	}
	reader, err := s.reader()
	if err != nil {
		return nil, "", err
	}
	rows := make([]Row, len(table))
	for i, cells := range table {
		v := Values{}
		for _, f := range Fields {
			v[f.Name] = text(reader, Lines(b, cells[f.Column]))
		}
		row := Row{Date: bs[i].String(), Values: v, Problems: Check(v), Cells: map[string]string{}}
		if n, err := strconv.Atoi(v["gate"]); err == nil && n != bs[i].Day {
			row.Problems = append(row.Problems, Problem{"gate", fmt.Sprintf("the page says %d but the date is %s", n, row.Date)})
		}
		if len(row.Problems) == 0 {
			expected, err := s.almanac(ctx, ad[i])
			if err != nil {
				return nil, "", err
			}
			row.Problems = Compare(v, expected)
		}
		for _, p := range row.Problems {
			for _, f := range Fields {
				if f.Name == p.Field {
					if row.Cells[f.Name], err = picture(b, cells[f.Column]); err != nil {
						return nil, "", err
					}
				}
			}
		}
		rows[i] = row
	}
	next, err := s.cal.FromAD(ad[len(ad)-1].AddDate(0, 0, 1))
	if err != nil {
		return nil, "", err
	}
	return rows, next.String(), nil
}

// picture is a cell as a PNG data URI.
func picture(b *Bitmap, r image.Rectangle) (string, error) {
	img := image.NewGray(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := range r.Dy() {
		for x := range r.Dx() {
			img.Pix[y*img.Stride+x] = 255
			if b.At(r.Min.X+x, r.Min.Y+y) {
				img.Pix[y*img.Stride+x] = 0
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes()), nil
}

// Compare looks for values far from our own calculation: likely misreadings,
// or misprints.
func Compare(v Values, e Expected) []Problem {
	var out []Problem
	near := func(field string, limit float64, expected ...float64) {
		first, _, _ := strings.Cut(v[field], ";")
		if first == WholeDay {
			return
		}
		printed, ok := Minutes(first)
		if !ok || len(expected) == 0 {
			return
		}
		for _, x := range expected {
			// Times after midnight are printed with or without 24 hours added.
			if d := math.Mod(math.Abs(printed-x), 24*60); min(d, 24*60-d) <= limit {
				return
			}
		}
		at := int(math.Round(expected[0])) % (24 * 60)
		out = append(out, Problem{field, fmt.Sprintf("%s is printed but we calculate %d:%02d", first, at/60, at%60)})
	}
	near("sunrise", 5, e.Sunrise)
	near("sunset", 5, e.Sunset)
	near("tithi_end", 3, e.Halves...)
	near("nakshatra_end", 3, e.Nakshatra)
	near("yoga_end", 3, e.Yoga)
	// 60 घडी means no karana ends before the next sunrise.
	if v["karana_ghadi"] != "60|0" {
		near("karana_end", 3, e.Halves...)
	}
	return out
}

// Approve saves the rows of a page that a person has checked, and learns the
// shapes of the values they corrected.
func (s *Service) Approve(ctx context.Context, id string, page int, rows []Approved) error {
	b, table, err := s.page(ctx, id, page)
	if err != nil {
		return err
	}
	if len(rows) != len(table) {
		return fmt.Errorf("%w: the page has %d rows and %d were sent", ErrRows, len(table), len(rows))
	}
	_, ad, err := s.dates(rows[0].Date, len(rows))
	if err != nil {
		return err
	}
	days := make([]Day, len(rows))
	now := time.Now().UTC().Format(time.RFC3339)
	for i, row := range rows {
		bs, err := s.cal.FromAD(ad[i])
		if err != nil || bs.String() != row.Date {
			return fmt.Errorf("%w: the dates are not consecutive at %s", ErrRows, row.Date)
		}
		v := Values{}
		for _, f := range Fields {
			v[f.Name] = Normalise(row.Values[f.Name])
			if v[f.Name] == "" || strings.ContainsRune(v[f.Name], Unknown) {
				return fmt.Errorf("%w: %s of %s is still empty", ErrRows, f.Name, row.Date)
			}
		}
		if p := Check(v); len(p) > 0 && !row.AsPrinted {
			return fmt.Errorf("%w: %s of %s: %s", ErrRows, p[0].Field, row.Date, p[0].Reason)
		}
		days[i] = Day{row.Date, v, row.AsPrinted, id, page, now}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	reader, err := s.reader()
	if err != nil {
		return err
	}
	for i, cells := range table {
		for _, f := range Fields {
			lines := Lines(b, cells[f.Column])
			read := strings.Split(text(reader, lines), ";")
			typed := strings.Split(days[i].Values[f.Name], ";")
			if len(typed) != len(lines) {
				continue
			}
			for k, line := range lines {
				if read[k] != typed[k] {
					reader.Learn(line, typed[k])
				}
			}
		}
	}
	glyphs, err := json.Marshal(reader.Glyphs)
	if err != nil {
		return err
	}
	if err := write(filepath.Join(s.dir, "glyphs.json"), glyphs); err != nil {
		return err
	}
	batch, err := json.MarshalIndent(days, "", " ")
	if err != nil {
		return err
	}
	name := strings.Replace(time.Now().UTC().Format("20060102T150405.000000"), ".", "", 1)
	return write(filepath.Join(s.dir, "approved", name+".json"), batch)
}

// write replaces a file in one step.
func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", data, 0o640); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// Day returns the latest approval of a BS date.
func (s *Service) Day(date string) (Day, bool, error) {
	files, err := filepath.Glob(filepath.Join(s.dir, "approved", "*.json"))
	if err != nil {
		return Day{}, false, err
	}
	slices.Sort(files)
	for _, file := range slices.Backward(files) {
		data, err := os.ReadFile(file)
		if err != nil {
			return Day{}, false, err
		}
		var days []Day
		if err := json.Unmarshal(data, &days); err != nil {
			return Day{}, false, err
		}
		for _, d := range days {
			if d.Date == date {
				return d, true, nil
			}
		}
	}
	return Day{}, false, nil
}
