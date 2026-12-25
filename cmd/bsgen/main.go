// Command bsgen prints calculated BS year rows that follow the last published
// year of the dataset, in the format of calendar/data/bs_years.csv.
package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy/meeus"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/calendar"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/projection"
)

const first, last = 2084, 2100

func main() {
	eph, err := meeus.New()
	if err != nil {
		log.Fatal(err)
	}
	cal, err := calendar.New()
	if err != nil {
		log.Fatal(err)
	}
	years, err := projection.Years(cal, panchanga.NewService(astronomy.NewService(eph)), first, last)
	if err != nil {
		log.Fatal(err)
	}
	w := csv.NewWriter(os.Stdout)
	for _, y := range years {
		row := []string{fmt.Sprint(y.Year), y.Start.Format("2006-01-02")}
		for _, m := range y.Months {
			row = append(row, fmt.Sprint(m))
		}
		if err := w.Write(append(row, y.Status, y.Source, y.Note)); err != nil {
			log.Fatal(err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		log.Fatal(err)
	}
}
