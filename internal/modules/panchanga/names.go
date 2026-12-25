package panchanga

import "nepali-panchanga-be/internal/modules/element"

// Name is a stable numeric identifier with its display names.
type Name = element.Name

// varaNames is indexed by time.Weekday.
var varaNames = []element.Pair{
	{"Ravivara", "आइतबार"}, {"Somavara", "सोमबार"}, {"Mangalavara", "मंगलबार"}, {"Budhavara", "बुधबार"},
	{"Guruvara", "बिहीबार"}, {"Shukravara", "शुक्रबार"}, {"Shanivara", "शनिबार"},
}
