package gotra_test

import (
	"slices"
	"testing"

	"nepali-panchanga-be/internal/modules/gotra"
)

func TestAll(t *testing.T) {
	list := gotra.All()
	if len(list) != 27 {
		t.Fatalf("%d gotras", len(list))
	}
	seen := map[string]bool{}
	for _, entry := range list {
		if entry.Name == "" || entry.NameNE == "" || len(entry.Surnames) == 0 || slices.Contains(entry.Surnames, "") || seen[entry.NameNE] {
			t.Errorf("bad entry: %+v", entry)
		}
		seen[entry.NameNE] = true
	}
	if !slices.Contains(list[slices.IndexFunc(list, func(g gotra.Gotra) bool { return g.Name == "Bharadwaj" })].Surnames, "सुवेदी") {
		t.Error("Bharadwaj has lost a surname")
	}
}
