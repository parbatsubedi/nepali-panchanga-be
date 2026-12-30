// Package gotra lists the gotras with their pravar and surnames. It is a
// community list, not verified: families differ, and their own record decides.
package gotra

import (
	_ "embed"
	"strings"
)

// Source says where the list comes from.
const Source = "http://changu-narayan.blogspot.com/2015/12/gotra-thar-pravar.html"

//go:embed data/gotras.txt
var data string

type Gotra struct {
	Name     string   `json:"name"`
	NameNE   string   `json:"name_ne"`
	Pravar   string   `json:"pravar"`   // Devanagari; empty when the source gives none
	Surnames []string `json:"surnames"` // Devanagari
}

// All is every gotra in the source's order, with Name in English.
func All() []Gotra {
	var list []Gotra
	for line := range strings.Lines(data) {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		part := strings.Split(line, "|")
		list = append(list, Gotra{Name: part[1], NameNE: part[0], Pravar: part[2], Surnames: strings.Split(part[3], ";")})
	}
	return list
}
