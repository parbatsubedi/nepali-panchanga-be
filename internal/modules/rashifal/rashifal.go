// Package rashifal rates each Moon sign by gochar: where the planets are,
// counted from that sign. It is a traditional reading worked out by rule, not a
// forecast of anyone's life. It is pure domain code.
//
// The favourable houses follow the common gochar tables (as in Phaladeepika,
// chapter 26). The weights that combine several planets into one rating for a
// month or a year are this application's own, and have not been reviewed by a
// jyotishi.
package rashifal

import (
	"slices"

	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/rashi"
)

// The grahas by their place in the usual order.
const (
	Sun = iota
	Moon
	Mars
	Mercury
	Jupiter
	Venus
	Saturn
	Rahu
	Ketu
	count
)

// Sky is the sign (0 for Mesha) of each graha at one instant.
type Sky [count]int

// Period is how long a reading is for.
type Period string

const (
	Day   Period = "day"
	Month Period = "month"
	Year  Period = "year"
)

// favourable lists, for each graha, the houses from the Moon sign where its
// transit is held to be good.
var favourable = [count][]int{
	Sun:     {3, 6, 10, 11},
	Moon:    {1, 3, 6, 7, 10, 11},
	Mars:    {3, 6, 11},
	Mercury: {2, 4, 6, 8, 10, 11},
	Jupiter: {2, 5, 7, 9, 11},
	Venus:   {1, 2, 3, 4, 5, 8, 9, 11, 12},
	Saturn:  {3, 6, 11},
	Rahu:    {3, 6, 11},
	Ketu:    {3, 6, 11},
}

// weights say which grahas count, and how much. The slow ones carry a year.
var weights = map[Period][count]float64{
	Day:   {Moon: 1},
	Month: {Sun: 3, Mars: 2, Mercury: 1, Jupiter: 2, Venus: 1, Saturn: 2},
	Year:  {Jupiter: 3, Saturn: 3, Rahu: 2, Ketu: 1},
}

var grahaNames = []element.Pair{
	{"Surya", "सूर्य"}, {"Chandra", "चन्द्र"}, {"Mangala", "मंगल"}, {"Budha", "बुध"}, {"Guru", "बृहस्पति"},
	{"Shukra", "शुक्र"}, {"Shani", "शनि"}, {"Rahu", "राहु"}, {"Ketu", "केतु"},
}

var ratings = []element.Pair{{"Favourable", "शुभ"}, {"Mixed", "मध्यम"}, {"Take care", "सावधानी"}}

// Rating ids.
const (
	Good = iota + 1
	Mixed
	Care
)

// The Moon's house decides a day: the other two of these are mixed.
var careHouses = []int{4, 8, 12}

var dayLines = [12]element.Pair{
	{"Attention is on you; a good day to begin.", "ध्यान तपाईंतिर छ; काम सुरु गर्न राम्रो दिन।"},
	{"Be measured in what you say and spend.", "बोली र खर्चमा संयम राख्नुहोस्।"},
	{"Effort pays; take the step you were weighing.", "प्रयासको फल मिल्छ; सोचिरहेको कदम चाल्नुहोस्।"},
	{"Keep plans modest and make time to rest.", "योजना सानो राख्नुहोस् र आरामका लागि समय निकाल्नुहोस्।"},
	{"Think twice before deciding, and talk it over.", "निर्णयअघि दुई पटक सोच्नुहोस् र सल्लाह गर्नुहोस्।"},
	{"A good day to clear pending work.", "बाँकी काम फर्स्यौट गर्न राम्रो दिन।"},
	{"Working with others goes well.", "अरूसँग मिलेर गरेको काम राम्रो हुन्छ।"},
	{"Avoid risks and arguments; let what can wait, wait.", "जोखिम र विवादबाट टाढा रहनुहोस्; पर्खन सक्ने काम पर्खाउनुहोस्।"},
	{"Go steadily, and hear the advice of elders.", "बिस्तारै अघि बढ्नुहोस् र अग्रजको सल्लाह सुन्नुहोस्।"},
	{"Keep at your duties; the work is noticed.", "कर्तव्यमा लागिरहनुहोस्; काम देखिन्छ।"},
	{"A favourable day; what you began can bear fruit.", "शुभ दिन; थालेको कामले फल दिन सक्छ।"},
	{"Watch expenses and do not take on too much.", "खर्चमा ध्यान दिनुहोस् र धेरै भार नलिनुहोस्।"},
}

var periodLines = map[Period][3]element.Pair{
	Month: {
		{"A supportive month; move ahead with what you have planned.", "सहयोगी महिना; योजना गरेका काम अघि बढाउनुहोस्।"},
		{"A month of give and take; choose what matters first.", "उतारचढावको महिना; महत्त्वपूर्ण काम पहिले रोज्नुहोस्।"},
		{"A slower month; be patient and avoid needless risk.", "सुस्त महिना; धैर्य राख्नुहोस् र अनावश्यक जोखिम नलिनुहोस्।"},
	},
	Year: {
		{"The slow planets are with you; a year to build.", "ढिला ग्रह अनुकूल छन्; निर्माणको वर्ष।"},
		{"Some support and some friction; steady effort counts.", "केही साथ, केही अवरोध; निरन्तर प्रयासले काम गर्छ।"},
		{"A year that asks for patience; keep commitments within reach.", "धैर्य माग्ने वर्ष; पूरा गर्न सकिने जिम्मेवारी मात्र लिनुहोस्।"},
	},
}

// Factor is one graha's part in a sign's reading.
type Factor struct {
	Graha element.Name `json:"graha"`
	House int          `json:"house"`
	Good  bool         `json:"good"`
}

// Sign is the reading of one Moon sign.
type Sign struct {
	Rashi   element.Name `json:"rashi"`
	Rating  element.Name `json:"rating"`
	Text    element.Name `json:"text"`
	Factors []Factor     `json:"factors"`
}

func house(of, from int) int { return (of-from+12)%12 + 1 }

// Read rates the twelve signs. samples are the skies across the period, in
// order; the middle one is the one the factors describe.
func Read(period Period, samples []Sky) []Sign {
	signs := make([]Sign, 12)
	weight := weights[period]
	middle := samples[len(samples)/2]
	for sign := range signs {
		reading := Sign{Rashi: rashi.Moon.Label(sign).Name, Factors: []Factor{}}
		for graha, houses := range favourable {
			if weight[graha] == 0 {
				continue
			}
			at := house(middle[graha], sign)
			reading.Factors = append(reading.Factors, Factor{
				Graha: element.Named(grahaNames, graha+1), House: at, Good: slices.Contains(houses, at),
			})
		}
		var rating int
		var line element.Pair
		if period == Day {
			at := house(middle[Moon], sign)
			switch {
			case slices.Contains(favourable[Moon], at):
				rating = Good
			case slices.Contains(careHouses, at):
				rating = Care
			default:
				rating = Mixed
			}
			line = dayLines[at-1]
		} else {
			rating = rate(score(weight, sign, samples))
			line = periodLines[period][rating-1]
		}
		reading.Rating = element.Named(ratings, rating)
		reading.Text = element.Name{ID: rating, EN: line[0], NE: line[1]}
		signs[sign] = reading
	}
	return signs
}

// score is the weighted share of favourable transits over the samples, 0 to 1.
func score(weight [count]float64, sign int, samples []Sky) float64 {
	var good, all float64
	for _, sky := range samples {
		for graha, houses := range favourable {
			all += weight[graha]
			if slices.Contains(houses, house(sky[graha], sign)) {
				good += weight[graha]
			}
		}
	}
	return good / all
}

// Fewer than half the houses are favourable for most grahas, so the bar for a
// favourable period is set below what an even split would suggest.
func rate(share float64) int {
	switch {
	case share >= .5:
		return Good
	case share >= .3:
		return Mixed
	}
	return Care
}
