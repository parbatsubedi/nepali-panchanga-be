// Package reading turns an analysed chart into the general reading shown with it:
// favourable things, the dashas, questions by subject, doshas and transits. The
// rules are the common ones, simplified, and the wording (ne.json) is our own;
// none of it is checked against a book. It is pure domain code.
package reading

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"

	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/kundali"
)

//go:embed ne.json
var raw []byte

type texts struct {
	Note   string     `json:"note"`
	Grahas [][]string `json:"grahas"` // number, colour, gem, day
	Dasha  []string   `json:"dasha"`  // by graha
	Topics []struct {
		House     int      `json:"house"`
		Name      string   `json:"name"`
		Questions []string `json:"questions"`
	} `json:"topics"`
	Ratings   []string             `json:"ratings"`
	Answers   []string             `json:"answers"`
	Running   string               `json:"running"`
	DashaPair string               `json:"dashaPair"`
	Doshas    map[string][2]string `json:"doshas"`
	Found     [2]string            `json:"found"`
	Gochar    [2]string            `json:"gochar"`
	// By the birth moon's sign, Mesha first.
	GhatLabels []string   `json:"ghatLabels"`
	Ghat       [][]string `json:"ghat"`
}

var text = func() (t texts) {
	if err := json.Unmarshal(raw, &t); err != nil {
		panic(err) // the file is part of the build
	}
	return t
}()

// Favour is what goes well or badly with the chart.
type Favour struct {
	Numbers string `json:"numbers"`
	Colours string `json:"colours"`
	Gems    string `json:"gems"`
	Days    string `json:"days"`
}

type Period struct {
	Name element.Name `json:"name"`
	Text string       `json:"text"`
}

type Answer struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type Topic struct {
	House int    `json:"house"`
	Name  string `json:"name"`
	// Level is 0 for the strongest houses, 1 the middle and 2 the weakest.
	Level   int      `json:"level"`
	Rating  string   `json:"rating"`
	Answers []Answer `json:"answers"`
}

type Dosha struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Present bool   `json:"present"`
	Status  string `json:"status"`
	Text    string `json:"text"`
}

// Transit is where a graha stands today, counted from the birth moon's sign.
type Transit struct {
	Name       element.Name `json:"name"`
	Rashi      element.Name `json:"rashi"`
	House      int          `json:"house"`
	Favourable bool         `json:"favourable"`
	Status     string       `json:"status"`
}

// Entry is a label and its value.
type Entry struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Reading struct {
	// Mahadashas is what each of the nine stands for, in the order they run.
	Mahadashas []Period  `json:"mahadashas"`
	Note       string    `json:"note"`
	Shubha     Favour    `json:"shubha"`
	Ashubha    Favour    `json:"ashubha"`
	Dasha      []Period  `json:"dasha"` // the running mahadasha, then antardasha
	Topics     []Topic   `json:"topics"`
	Doshas     []Dosha   `json:"doshas"`
	Gochar     []Transit `json:"gochar"`
	// Ghat is the ghat chakra: what is to be avoided for the birth moon's sign.
	Ghat []Entry `json:"ghat"`
}

// Houses from the birth moon where each graha's transit is favourable, Surya to
// Ketu.
var favourableTransit = [9][]int{
	{3, 6, 10, 11}, {1, 3, 6, 7, 10, 11}, {3, 6, 11}, {2, 4, 6, 8, 10, 11},
	{2, 5, 7, 9, 11}, {1, 2, 3, 4, 5, 8, 9, 11, 12}, {3, 6, 11}, {3, 6, 11}, {3, 6, 11},
}

// The graha of each dasha lord, which run Ketu, Shukra, Surya and so on.
var lordGraha = [9]int{8, 5, 0, 1, 2, 7, 4, 6, 3}

const (
	moon, mars, saturn = 1, 2, 6
	rahu               = 7
)

func from(sign, of int) int { return (sign-of+12)%12 + 1 }

// Of reads an analysed chart. today holds the nine grahas at the moment of asking,
// in the chart's order.
func Of(k kundali.Kundali, a kundali.Analysis, today []kundali.Graha) Reading {
	out := Reading{Note: text.Note, Dasha: []Period{}}
	owns := func(graha int, houses ...int) bool {
		return slices.ContainsFunc(a.Grahas[graha].Owns, func(h int) bool { return slices.Contains(houses, h) })
	}
	// Lords of the 1st, 5th and 9th are favourable; lords of the 6th, 8th and 12th
	// that are not also one of those are not.
	var good, bad []int
	for i := range 7 {
		switch {
		case owns(i, 1, 5, 9):
			good = append(good, i)
		case owns(i, 6, 8, 12):
			bad = append(bad, i)
		}
	}
	favour := func(grahas []int) Favour {
		join := func(part int) string {
			// Two grahas may share a colour, so each is named once.
			var all []string
			for _, g := range grahas {
				for _, one := range strings.Split(text.Grahas[g][part], ", ") {
					if !slices.Contains(all, one) {
						all = append(all, one)
					}
				}
			}
			return strings.Join(all, ", ")
		}
		return Favour{join(0), join(1), join(2), join(3)}
	}
	out.Shubha, out.Ashubha = favour(good), favour(bad)

	// The lords of the running mahadasha and antardasha, as graha indices.
	var running []int
	for _, d := range k.Dashas {
		out.Mahadashas = append(out.Mahadashas, Period{d.Name, text.Dasha[d.ID-1]})
		if !d.Current {
			continue
		}
		out.Dasha = append(out.Dasha, Period{d.Name, text.Dasha[d.ID-1]})
		running = append(running, lordGraha[d.ID-1])
		for _, s := range d.Antar {
			if s.Current {
				pair := strings.NewReplacer("{main}", d.NE, "{sub}", s.NE, "{text}", text.Dasha[s.ID-1])
				out.Dasha = append(out.Dasha, Period{s.Name, pair.Replace(text.DashaPair)})
				running = append(running, lordGraha[s.ID-1])
			}
		}
	}

	byStrength := slices.Clone(a.Strength.Bhavas[:])
	slices.SortStableFunc(byStrength, func(x, y kundali.Bhava) int {
		if x.Total > y.Total {
			return -1
		}
		return 1
	})
	lagna := k.Lagna.Rashi.ID
	for _, topic := range text.Topics {
		rank := slices.IndexFunc(byStrength, func(b kundali.Bhava) bool { return b.House == topic.House })
		level := min(rank/4, 2)
		t := Topic{House: topic.House, Name: topic.Name, Level: level, Rating: text.Ratings[level]}
		lord := slices.IndexFunc(a.Grahas, func(s kundali.State) bool { return slices.Contains(s.Owns, topic.House) })
		for n, question := range topic.Questions {
			// The house's strength, then where its lord sits; each question also
			// counts the house as far from it as its place in the list.
			score := 1 - level
			switch house := from(k.Grahas[lord].Rashi.ID, lagna); house {
			case 1, 4, 5, 7, 9, 10:
				score++
			case 6, 8, 12:
				score--
			}
			other := (topic.House-1+n)%12 + 1
			switch at := slices.IndexFunc(byStrength, func(b kundali.Bhava) bool { return b.House == other }); {
			case at < 4:
				score++
			case at >= 8:
				score--
			}
			verdict := 1
			if score >= 2 {
				verdict = 0
			} else if score < 0 {
				verdict = 2
			}
			answer := text.Answers[verdict]
			if slices.Contains(running, lord) {
				answer += " " + text.Running
			}
			t.Answers = append(t.Answers, Answer{question, answer})
		}
		out.Topics = append(out.Topics, t)
	}

	moonSign := k.Grahas[moon].Rashi.ID
	for i, value := range text.Ghat[moonSign-1] {
		out.Ghat = append(out.Ghat, Entry{text.GhatLabels[i], value})
	}
	for i, g := range today {
		house := from(g.Rashi.ID, moonSign)
		favourable := slices.Contains(favourableTransit[i], house)
		status := text.Gochar[1]
		if favourable {
			status = text.Gochar[0]
		}
		out.Gochar = append(out.Gochar, Transit{g.Name, g.Rashi, house, favourable, status})
	}

	dosha := func(id string, present bool) {
		status := text.Found[1]
		if present {
			status = text.Found[0]
		}
		out.Doshas = append(out.Doshas, Dosha{id, text.Doshas[id][0], present, status, text.Doshas[id][1]})
	}
	mangalHouses := []int{1, 2, 4, 7, 8, 12}
	dosha("mangal", slices.Contains(mangalHouses, from(k.Grahas[mars].Rashi.ID, lagna)) ||
		slices.Contains(mangalHouses, from(k.Grahas[mars].Rashi.ID, moonSign)))
	ahead := 0
	for i := range 7 {
		if k.Grahas[i].Longitude-k.Grahas[rahu].Longitude >= 0 && k.Grahas[i].Longitude-k.Grahas[rahu].Longitude < 180 ||
			k.Grahas[i].Longitude-k.Grahas[rahu].Longitude < -180 {
			ahead++
		}
	}
	dosha("kalsarpa", ahead == 0 || ahead == 7)
	if len(today) > saturn {
		shani := from(today[saturn].Rashi.ID, moonSign)
		dosha("sadesati", shani == 12 || shani <= 2)
		dosha("dhaiya", shani == 4 || shani == 8)
	}
	return out
}
