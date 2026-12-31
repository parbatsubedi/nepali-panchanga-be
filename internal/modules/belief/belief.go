// Package belief holds lists of folk beliefs, in Nepali: what a dream or a mole
// is taken to mean. The wording is our own and no book stands behind it.
package belief

import (
	"embed"
	"encoding/json"
)

//go:embed data/*.json
var files embed.FS

// List is one subject's beliefs, each a thing and its meaning.
type List struct {
	Note    string      `json:"note"`
	Entries [][2]string `json:"entries"`
}

// Get returns the list on a topic, "dreams" or "moles".
func Get(topic string) (List, bool) {
	if topic != "dreams" && topic != "moles" {
		return List{}, false
	}
	var out List
	raw, err := files.ReadFile("data/" + topic + ".json")
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	if err != nil {
		panic(err) // the files are part of the build
	}
	return out, true
}
