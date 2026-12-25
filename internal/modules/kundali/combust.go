package kundali

import (
	"math"

	"nepali-panchanga-be/internal/modules/graha"
)

// Combust reports whether a graha is too near the Sun to be seen (asta), by the
// Surya Siddhanta's distances in degrees (ch. IX; the Moon's from ch. X).
// Mercury and Venus have a smaller one while retrograde. The Sun and the nodes
// are never asta.
func Combust(g, sun graha.Graha) bool {
	limits := map[string]float64{"Chandra": 12, "Mangala": 17, "Budha": 14, "Guru": 11, "Shukra": 10, "Shani": 15}
	if g.Retrograde {
		limits["Budha"], limits["Shukra"] = 12, 8
	}
	limit, ok := limits[g.EN]
	return ok && math.Abs(math.Remainder(g.Longitude-sun.Longitude, 360)) < limit
}
