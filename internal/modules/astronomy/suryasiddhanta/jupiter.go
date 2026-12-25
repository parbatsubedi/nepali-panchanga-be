package suryasiddhanta

import "math"

// Jupiter's revolutions per mahayuga (Surya Siddhanta I.29-32), without bija:
// with it the names of BS 2079-2083 come out one behind.
const jupiterRevs = 364220

// Samvatsara returns which of the sixty Jovian years is running at a Julian day
// on the UT scale, 0 for Prabhava. The years are the signs crossed by mean
// Jupiter, counted from Vijaya at the start of the Kali age (Surya Siddhanta
// I.55).
func Samvatsara(jdUT float64) int {
	const vijaya = 26
	days := jdUT + ujjainLongitude/360 - kaliEpochJD
	signs := int(math.Floor(days * jupiterRevs * 12 / civilDays))
	return (signs + vijaya) % 60
}
