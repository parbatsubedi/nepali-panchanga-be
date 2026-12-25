// Command bsverify compares the engine with month starts read from a printed
// calendar. The file has one "bs_year,bs_month,ad_date" line per month, for
// example "2083,1,2026-04-14"; lines starting with # are ignored.
//
//	go run ./cmd/bsverify printed.csv
package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"time"

	"nepali-panchanga-be/internal/engine"
	"nepali-panchanga-be/internal/modules/calendar"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: bsverify printed.csv")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	r := csv.NewReader(f)
	r.Comment, r.FieldsPerRecord = '#', 3
	daylight, err := calendar.Daylight()
	if err != nil {
		log.Fatal(err)
	}

	agree, total := 0, 0
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		year, err1 := strconv.Atoi(row[0])
		month, err2 := strconv.Atoi(row[1])
		printed, err3 := time.Parse(time.DateOnly, row[2])
		if err1 != nil || err2 != nil || err3 != nil || month < 1 || month > 12 {
			log.Fatalf("bad row %v", row)
		}
		years, err := engine.Years(year, year, daylight)
		if err != nil {
			log.Fatal(err)
		}
		start := years[0].Start
		for _, length := range years[0].Months[:month-1] {
			start = start.AddDate(0, 0, length)
		}
		total++
		if start.Equal(printed) {
			agree++
			continue
		}
		fmt.Printf("%d-%02d printed %s, engine %s (margin %d min)\n",
			year, month, row[2], start.Format(time.DateOnly), years[0].Margin[month-1])
	}
	fmt.Printf("%d of %d month starts agree (%s)\n", agree, total, engine.RuleVersion)
}
