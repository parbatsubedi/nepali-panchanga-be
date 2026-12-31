// Package patrika writes the sentences of a vratapatrika or lagnapatrika, in
// Nepali whatever the request's language. What a person is asked for stays as
// {name}, {father}, {gotra}, {bride}, {brideFather}, {facing} and {place} in the
// text, so names are filled in on the reader's device and never sent here.
package patrika

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
)

//go:embed ne.json
var raw []byte

var wording = func() (w map[string]string) {
	if err := json.Unmarshal(raw, &w); err != nil {
		panic(err) // the file is part of the build
	}
	return w
}()

// Day is the panchanga a patrika opens with, in Nepali.
type Day struct {
	Shaka, Year, Date                      int
	Month, LunarMonth, Paksha, Tithi, Vara string
	Nakshatra, Yoga, Karana                string
}

// Kind is the wording of one of the two patrikas.
type Kind struct {
	Title  string `json:"title"`
	Shloka string `json:"shloka"`
	Body   string `json:"body"`
}

type Text struct {
	Invocation string `json:"invocation"`
	Panchanga  string `json:"panchanga"`
	Vrata      Kind   `json:"vrata"`
	Vivah      Kind   `json:"vivah"`
	Purvanga   string `json:"purvanga"`
	Closing    string `json:"closing"`
	Computed   string `json:"computed"`
	East       string `json:"east"`
	North      string `json:"north"`
}

var digits = strings.NewReplacer("0", "०", "1", "१", "2", "२", "3", "३", "4", "४", "5", "५", "6", "६", "7", "७", "8", "८", "9", "९")

// Digits writes a number in Nepali digits.
func Digits(n int) string { return digits.Replace(strconv.Itoa(n)) }

// Write fills the day into the wording.
func Write(d Day) Text {
	day := strings.NewReplacer(
		"{shaka}", Digits(d.Shaka), "{year}", Digits(d.Year), "{month}", d.Month, "{day}", Digits(d.Date),
		"{lunarMonth}", d.LunarMonth, "{paksha}", d.Paksha, "{tithi}", d.Tithi, "{vara}", d.Vara,
		"{nakshatra}", d.Nakshatra, "{yoga}", d.Yoga, "{karana}", d.Karana,
	)
	kind := func(id, body string) Kind {
		title := wording[id]
		return Kind{title, strings.ReplaceAll(wording["shloka"], "{kind}", title), wording[body]}
	}
	return Text{
		Invocation: wording["invocation"], Panchanga: day.Replace(wording["panchanga"]),
		Vrata: kind("bratabandha", "bratabandhaBody"), Vivah: kind("vivah", "vivahBody"),
		Purvanga: wording["purvanga"], Closing: wording["closing"], Computed: wording["computed"],
		East: wording["east"], North: wording["north"],
	}
}

// Muhurta is the sentence for a chosen lagna: its time since sunrise and by the
// clock, with the lagna and navamsa.
func Muhurta(ghadi, pala int, clock, lagna, navamsa string) string {
	return strings.NewReplacer(
		"{ghadi}", Digits(ghadi), "{pala}", Digits(pala), "{clock}", digits.Replace(clock),
		"{lagna}", lagna, "{navamsa}", navamsa,
	).Replace(wording["muhurta"])
}
