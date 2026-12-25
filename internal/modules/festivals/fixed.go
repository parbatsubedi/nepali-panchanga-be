package festivals

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

// fixedData lists observances on the same BS date every year. Add a row to add
// one; since_bs_year is empty when it has no known starting year.
//
//go:embed data/fixed_dates.csv
var fixedData string

type fixedRule struct {
	month, day, since int
	festival          Festival
}

func loadFixed() ([]fixedRule, error) {
	rows, err := csv.NewReader(strings.NewReader(fixedData)).ReadAll()
	if err != nil || len(rows) < 2 {
		return nil, fmt.Errorf("fixed dates: %d rows: %w", len(rows), err)
	}
	var out []fixedRule
	for _, r := range rows[1:] {
		if len(r) != 6 {
			return nil, fmt.Errorf("fixed dates: bad row %v", r)
		}
		f := fixedRule{festival: Festival{r[3], r[4], r[5]}}
		var err1, err2, err3 error
		f.month, err1 = strconv.Atoi(r[0])
		f.day, err2 = strconv.Atoi(r[1])
		if r[2] != "" {
			f.since, err3 = strconv.Atoi(r[2])
		}
		if err1 != nil || err2 != nil || err3 != nil || f.month < 1 || f.month > 12 || f.day < 1 || f.day > 32 {
			return nil, fmt.Errorf("fixed dates: bad row %v", r)
		}
		out = append(out, f)
	}
	return out, nil
}
