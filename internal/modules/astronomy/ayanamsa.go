package astronomy

// Lahiri (Chitrapaksha): mean ayanamsa at the epoch 1956-03-21 0h TT, as used
// by the Indian Astronomical Ephemeris, carried by IAU 2006 precession.
const (
	lahiriEpoch = 2435553.5
	lahiriValue = 23.245524743
)

// MeanLahiri returns the mean Lahiri ayanamsa in degrees, without nutation.
func MeanLahiri(jde float64) float64 {
	precession := func(jd float64) float64 {
		t := (jd - julianJ2000) / 36525
		return (5028.796195*t + 1.1054348*t*t) / 3600
	}
	return lahiriValue + precession(jde) - precession(lahiriEpoch)
}
