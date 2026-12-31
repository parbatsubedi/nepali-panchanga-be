package kundali

// bindus lists, for each of the seven grahas, the houses counted from each of
// Surya to Shani and then the lagna where it gets a point (BPHS).
var bindus = [seven][8][]int{
	sun: {
		{1, 2, 4, 7, 8, 9, 10, 11}, {3, 6, 10, 11}, {1, 2, 4, 7, 8, 9, 10, 11}, {3, 5, 6, 9, 10, 11, 12},
		{5, 6, 9, 11}, {6, 7, 12}, {1, 2, 4, 7, 8, 9, 10, 11}, {3, 4, 6, 10, 11, 12},
	},
	moon: {
		{3, 6, 7, 8, 10, 11}, {1, 3, 6, 7, 10, 11}, {2, 3, 5, 6, 9, 10, 11}, {1, 3, 4, 5, 7, 8, 10, 11},
		{1, 4, 7, 8, 10, 11, 12}, {3, 4, 5, 7, 9, 10, 11}, {3, 5, 6, 11}, {3, 6, 10, 11},
	},
	mars: {
		{3, 5, 6, 10, 11}, {3, 6, 11}, {1, 2, 4, 7, 8, 10, 11}, {3, 5, 6, 11},
		{6, 10, 11, 12}, {6, 8, 11, 12}, {1, 4, 7, 8, 9, 10, 11}, {1, 3, 6, 10, 11},
	},
	mercury: {
		{5, 6, 9, 11, 12}, {2, 4, 6, 8, 10, 11}, {1, 2, 4, 7, 8, 9, 10, 11}, {1, 3, 5, 6, 9, 10, 11, 12},
		{6, 8, 11, 12}, {1, 2, 3, 4, 5, 8, 9, 11}, {1, 2, 4, 7, 8, 9, 10, 11}, {1, 2, 4, 6, 8, 10, 11},
	},
	jupiter: {
		{1, 2, 3, 4, 7, 8, 9, 10, 11}, {2, 5, 7, 9, 11}, {1, 2, 4, 7, 8, 10, 11}, {1, 2, 4, 5, 6, 9, 10, 11},
		{1, 2, 3, 4, 7, 8, 10, 11}, {2, 5, 6, 9, 10, 11}, {3, 5, 6, 12}, {1, 2, 4, 5, 6, 7, 9, 10, 11},
	},
	venus: {
		{8, 11, 12}, {1, 2, 3, 4, 5, 8, 9, 11, 12}, {3, 5, 6, 9, 11, 12}, {3, 5, 6, 9, 11},
		{5, 8, 9, 10, 11}, {1, 2, 3, 4, 5, 8, 9, 10, 11}, {3, 4, 5, 8, 9, 10, 11}, {1, 2, 3, 4, 5, 8, 9, 11},
	},
	saturn: {
		{1, 2, 4, 7, 8, 10, 11}, {3, 6, 11}, {3, 5, 6, 10, 11, 12}, {6, 8, 9, 10, 11, 12},
		{5, 6, 11, 12}, {6, 11, 12}, {3, 5, 6, 11}, {1, 3, 4, 6, 10, 11},
	},
}

// Ashtakavarga counts the points of each sign, Mesha first, before any
// reduction (shodhana).
type Ashtakavarga struct {
	Grahas [seven][12]int `json:"grahas"` // Surya to Shani
	Total  [12]int        `json:"total"`  // sarvashtakavarga
}

func ashtakavarga(k Kundali) Ashtakavarga {
	var from [8]int
	for i := range seven {
		from[i] = k.Grahas[i].Rashi.ID - 1
	}
	from[seven] = k.Lagna.Rashi.ID - 1
	var out Ashtakavarga
	for g, givers := range bindus {
		for giver, houses := range givers {
			for _, h := range houses {
				sign := (from[giver] + h - 1) % 12
				out.Grahas[g][sign]++
				out.Total[sign]++
			}
		}
	}
	return out
}
