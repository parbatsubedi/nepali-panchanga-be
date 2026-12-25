// Command monthrules prints how well each civil month-start rule reproduces a
// BS month table. Research only.
//
//	go run ./cmd/monthrules [bs_years.csv]
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"nepali-panchanga-be/internal/research/monthrules"
)

// Years after this one in the table are our own projections, not references.
const lastPublished = 2083

func main() {
	path := "internal/modules/calendar/data/bs_years.csv"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	months, err := monthrules.ReadMonths(f)
	if err != nil {
		log.Fatal(err)
	}

	for _, table := range []bool{true, false} {
		fmt.Println(map[bool]string{true: "text sine table", false: "\nmodern sine"}[table])
		sankrantis := make([]float64, len(months))
		for i, m := range months {
			sankrantis[i] = m.Sankranti(table)
		}
		for _, rule := range monthrules.Rules {
			var cells []string
			for _, span := range [][2]int{{1975, 2083}, {2001, 2083}, {2070, 2083}, {2081, 2083}} {
				hit, total := 0, 0
				for i, m := range months {
					if m.Year < span[0] || m.Year > span[1] {
						continue
					}
					total++
					if rule.FirstDay(sankrantis[i], m.Sign).Equal(m.Start) {
						hit++
					}
				}
				cells = append(cells, fmt.Sprintf("%d-%d: %d/%d", span[0], span[1], hit, total))
			}
			fmt.Printf("  %-40s %s\n", rule.Name, strings.Join(cells, " | "))
		}
	}

	rule := monthrules.Misramana
	fmt.Printf("\nnot explained by %q:\n", rule.Name)
	var changed []string
	for _, m := range months {
		at := m.Sankranti(true)
		got := rule.FirstDay(at, m.Sign)
		if got.Equal(m.Start) {
			continue
		}
		if m.Year > lastPublished {
			changed = append(changed, fmt.Sprintf("| %d-%02d | %s | %s |", m.Year, m.Sign+1, m.Start.Format(time.DateOnly), got.Format(time.DateOnly)))
			continue
		}
		nepal := time.Unix(int64((at-2440587.5)*86400), 0).In(time.FixedZone("NPT", 5*3600+45*60))
		fmt.Printf("  %d-%02d published %s, sankranti %s NPT\n", m.Year, m.Sign+1, m.Start.Format(time.DateOnly), nepal.Format("15:04"))
	}
	fmt.Printf("\ngenerated years after %d that the rule would change: %d\n%s\n", lastPublished, len(changed), strings.Join(changed, "\n"))
}
