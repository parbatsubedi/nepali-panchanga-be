package official_test

import (
	"image"
	"testing"

	"nepali-panchanga-be/internal/modules/official"
)

// The first row of 5 बैशाख २०८३ as printed.
func printed() official.Values {
	return official.Values{
		"gate": "5", "tithi": "1", "tithi_ghadi": "25|12", "tithi_end": "15:43",
		"nakshatra_ghadi": "13|36", "nakshatra_end": "11:5", "yoga_ghadi": "51|9", "yoga_end": "26:7",
		"karana_ghadi": "52|30", "karana_end": "26:39", "dinaman": "32|7", "sunrise": "5:39", "sunset": "18:30",
	}
}

func TestCheck(t *testing.T) {
	if p := official.Check(printed()); len(p) != 0 {
		t.Fatalf("a row as printed was refused: %v", p)
	}
	for name, change := range map[string]struct{ field, value string }{
		"a misread digit":  {"nakshatra_end", "11:25"},
		"an unread shape":  {"yoga_end", "26:?"},
		"a lost divider":   {"tithi_ghadi", "2512"},
		"impossible clock": {"karana_end", "26:79"},
	} {
		v := printed()
		v[change.field] = change.value
		if len(official.Check(v)) == 0 {
			t.Errorf("%s passed: %s %s", name, change.field, change.value)
		}
	}
}

func TestCheckAllowsWholeDayAndTimesPastMidnight(t *testing.T) {
	v := printed()
	v["nakshatra_ghadi"], v["nakshatra_end"] = official.WholeDay, official.WholeDay
	// 54 घडी 16 पला after 5:32 is 3:14 the next morning.
	v["sunrise"], v["sunset"], v["dinaman"] = "5:32", "18:33", "32|33"
	v["tithi_ghadi"], v["tithi_end"] = "25|0", "15:32"
	v["karana_ghadi"], v["karana_end"] = "50|0", "1:32"
	v["yoga_ghadi"], v["yoga_end"] = "54|16", "3:14"
	if p := official.Check(v); len(p) != 0 {
		t.Fatal(p)
	}
}

func TestCheckAllowsAStackedWholeDay(t *testing.T) {
	v := printed()
	v["yoga_ghadi"], v["yoga_end"] = "6|31;60|0", "8:15"
	if p := official.Check(v); len(p) != 0 {
		t.Fatal(p)
	}
}

func TestCompare(t *testing.T) {
	expected := official.Expected{Sunrise: 5*60 + 36, Sunset: 18*60 + 30, Nakshatra: 11*60 + 5,
		Yoga: 26*60 + 6, Halves: []float64{15*60 + 43, 26*60 + 39}}
	if p := official.Compare(printed(), expected); len(p) != 0 {
		t.Fatal(p)
	}
	v := printed()
	v["yoga_end"] = "2:7" // the same time written from midnight
	if p := official.Compare(v, expected); len(p) != 0 {
		t.Fatal(p)
	}
	v["nakshatra_end"] = "17:5"
	if p := official.Compare(v, expected); len(p) != 1 || p[0].Field != "nakshatra_end" {
		t.Fatal(p)
	}
}

// bar draws a solid mark, standing in for a printed character.
func bar(img *image.Gray, x, y, w, h int) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			img.Pix[j*img.Stride+i] = 0
		}
	}
}

func TestReaderLearnsShapes(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 100, 80))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	bar(img, 10, 20, 24, 36)
	bar(img, 50, 20, 8, 48)
	lines := official.Lines(official.NewBitmap(img), img.Bounds())
	if len(lines) != 1 || len(lines[0]) != 2 {
		t.Fatalf("lines = %v", len(lines))
	}
	var r official.Reader
	if got := r.Read(lines[0]); got != "??" {
		t.Fatalf("read %q before learning", got)
	}
	if r.Learn(lines[0], "1") {
		t.Fatal("learned from text of the wrong length")
	}
	if !r.Learn(lines[0], "७।") || r.Read(lines[0]) != "7|" {
		t.Fatalf("read %q after learning", r.Read(lines[0]))
	}
}
