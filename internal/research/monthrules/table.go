package monthrules

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"
)

// Month is one month start of a reference table.
type Month struct {
	Year  int
	Sign  int // 0 Baisakh ... 11 Chaitra
	Start time.Time
}

// Sankranti is the sankranti that opens this month.
func (m Month) Sankranti(table bool) float64 {
	return Sankranti(float64(m.Start.Unix()/86400+unixJDN), m.Sign, table)
}

// ReadMonths reads a table with columns bs_year, baisakh1_ad, m01..m12.
func ReadMonths(r io.Reader) ([]Month, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Month
	for _, row := range rows[1:] {
		if len(row) < 14 {
			return nil, fmt.Errorf("short row %v", row)
		}
		year, err := strconv.Atoi(row[0])
		if err != nil {
			return nil, err
		}
		start, err := time.Parse(time.DateOnly, row[1])
		if err != nil {
			return nil, err
		}
		for sign := range 12 {
			length, err := strconv.Atoi(row[2+sign])
			if err != nil {
				return nil, err
			}
			out = append(out, Month{year, sign, start})
			start = start.AddDate(0, 0, length)
		}
	}
	return out, nil
}
