package calendar

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"

	"nepali-panchanga-be/internal/engine"
)

//go:embed data/verified.csv
var verified string

// StatusVerified marks dates whose month start comes from an approved patro.
const StatusVerified = "verified"

// Info says how much the dates of a month can be trusted, and where they come from.
func (y Year) Info(month int) (status, source, note string) {
	if s := y.Sources[month-1]; s != "" {
		return StatusVerified, s, ""
	}
	return Status, Source, Note
}

// apply replaces calculated month starts with verified ones and recomputes the
// lengths around them.
func apply(years []engine.Year, r io.Reader) ([]Year, error) {
	var starts []time.Time
	for _, y := range years {
		at := y.Start
		for _, n := range y.Months {
			starts = append(starts, at)
			at = at.AddDate(0, 0, n)
		}
	}
	last := years[len(years)-1]
	n := 0
	for _, m := range last.Months {
		n += m
	}
	starts = append(starts, last.Start.AddDate(0, 0, n))

	reader := csv.NewReader(r)
	reader.Comment, reader.FieldsPerRecord = '#', 4
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("verified months: %w", err)
	}
	sources := make([]string, len(starts))
	for _, row := range rows {
		year, err1 := strconv.Atoi(row[0])
		month, err2 := strconv.Atoi(row[1])
		date, err3 := time.Parse(time.DateOnly, row[2])
		i := (year-years[0].Year)*12 + month - 1
		if err1 != nil || err2 != nil || err3 != nil || month < 1 || month > 12 || i < 0 || i >= len(starts) || row[3] == "" {
			return nil, fmt.Errorf("verified months: bad row %q", row)
		}
		if sources[i] != "" {
			return nil, fmt.Errorf("verified months: %d-%02d given twice", year, month)
		}
		starts[i], sources[i] = date, row[3]
	}

	var out []Year
	for i, y := range years {
		v := Year{Year: y.Year, Start: starts[i*12], Margin: y.Margin, Status: StatusVerified}
		for m := range 12 {
			at := i*12 + m
			v.Months[m] = int(starts[at+1].Sub(starts[at]).Hours() / 24)
			if v.Months[m] < 29 || v.Months[m] > 32 {
				return nil, fmt.Errorf("verified months: %d-%02d would have %d days", y.Year, m+1, v.Months[m])
			}
			v.Sources[m] = sources[at]
			if sources[at] == "" || sources[at+1] == "" {
				v.Status = Status
			}
		}
		// A year is verified only when every boundary of it is.
		if v.Status == Status {
			v.Source, v.Note = Source, Note
		} else {
			v.Source = v.Sources[0]
		}
		out = append(out, v)
	}
	return out, nil
}
