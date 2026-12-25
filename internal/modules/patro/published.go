package patro

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

// Published data is Miti's, CC BY 4.0; see data/README.md.
const (
	publishedYear = 2083
	Attribution   = "Published 2083 panchanga, events and muhurta: मिति (Yarsa Himalaya), https://miti.yarsahimalaya.com, CC BY 4.0"
)

var (
	//go:embed data/events_2083.csv
	eventsCSV string
	//go:embed data/panchanga_2083.csv
	panchangaCSV string
	//go:embed data/muhurta_2083.csv
	muhurtaCSV string
)

type Event struct {
	Name     string `json:"name"`
	NameNE   string `json:"name_ne"`
	Holiday  bool   `json:"is_holiday"`
	Category string `json:"category"`
	Scope    string `json:"scope"`
}

// PublishedElement is an element at sunrise as printed. GhadiPala is its end,
// counted from sunrise; a space separates a second element ending that day.
type PublishedElement struct {
	Value     string `json:"value"`
	GhadiPala string `json:"ghadi_pala"`
}

// Published is the printed panchanga of a day, kept apart from calculations.
type Published struct {
	Sunrise   string           `json:"sunrise"`
	Sunset    string           `json:"sunset"`
	Tithi     PublishedElement `json:"tithi"`
	Nakshatra PublishedElement `json:"nakshatra"`
	Yoga      PublishedElement `json:"yoga"`
	Karana    PublishedElement `json:"karana"`
}

type dayKey struct{ month, day int }

type published struct {
	events    map[dayKey][]Event
	panchanga map[dayKey]Published
	muhurta   map[dayKey][]string
}

func records(name, data string) ([][]string, error) {
	rows, err := csv.NewReader(strings.NewReader(data)).ReadAll()
	if err != nil || len(rows) < 2 {
		return nil, fmt.Errorf("%s: %d rows: %w", name, len(rows), err)
	}
	return rows, nil
}

func key(month, day string) (dayKey, error) {
	m, err1 := strconv.Atoi(month)
	d, err2 := strconv.Atoi(day)
	if err1 != nil || err2 != nil {
		return dayKey{}, fmt.Errorf("bad published date %q-%q", month, day)
	}
	return dayKey{m, d}, nil
}

func loadPublished() (published, error) {
	p := published{map[dayKey][]Event{}, map[dayKey]Published{}, map[dayKey][]string{}}

	rows, err := records("events", eventsCSV)
	if err != nil {
		return p, err
	}
	for _, r := range rows[1:] {
		k, err := key(r[0], r[1])
		if err != nil {
			return p, err
		}
		p.events[k] = append(p.events[k], Event{r[2], r[3], r[4] == "1", r[5], r[6]})
	}

	if rows, err = records("panchanga", panchangaCSV); err != nil {
		return p, err
	}
	col := map[string]int{}
	for i, name := range rows[0] {
		col[name] = i
	}
	for _, name := range []string{"month", "day", "sunrise", "sunset", "tithi", "tithi_ghadi_pala",
		"nakhestra", "nakhestra_ghadi_pala", "yog", "yog_ghadi_pala", "karan", "karan_ghadi_pala"} {
		if _, ok := col[name]; !ok {
			return p, fmt.Errorf("panchanga: missing column %s", name)
		}
	}
	for _, r := range rows[1:] {
		k, err := key(r[col["month"]], r[col["day"]])
		if err != nil {
			return p, err
		}
		element := func(name string) PublishedElement {
			return PublishedElement{r[col[name]], r[col[name+"_ghadi_pala"]]}
		}
		p.panchanga[k] = Published{
			Sunrise: r[col["sunrise"]], Sunset: r[col["sunset"]],
			Tithi: element("tithi"), Nakshatra: element("nakhestra"),
			Yoga: element("yog"), Karana: element("karan"),
		}
	}

	if rows, err = records("muhurta", muhurtaCSV); err != nil {
		return p, err
	}
	for _, r := range rows[1:] {
		for i, cell := range r {
			if cell == "" {
				continue
			}
			month, day, _ := strings.Cut(cell, "-")
			k, err := key(month, day)
			if err != nil {
				return p, err
			}
			p.muhurta[k] = append(p.muhurta[k], rows[0][i])
		}
	}
	return p, nil
}
