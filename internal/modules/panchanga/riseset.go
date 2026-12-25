package panchanga

import (
	"math"
	"time"

	"github.com/soniakeys/meeus/v3/nutation"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
)

const (
	earthRadiusKm = 6378.14
	refraction    = 0.5667 // degrees at the horizon
	sunAltitude   = -0.8333
	rad           = math.Pi / 180
)

// aboveHorizon is positive while the upper limb of the body is visible.
func (e engine) aboveHorizon(at time.Time, loc Location, moon bool) float64 {
	p := e.astro.AtJDE(astronomy.JDE(at))
	body := p.Sun
	if moon {
		body = p.Moon
	}
	meanObliquity := nutation.MeanObliquity(p.JulianTT)
	_, dEps := nutation.Nutation(p.JulianTT)
	sinE, cosE := math.Sincos((meanObliquity + dEps).Rad())

	sinL, cosL := math.Sincos(body.Tropical * rad)
	sinB, cosB := math.Sincos(body.Latitude * rad)
	ra := math.Atan2(sinL*cosE-sinB/cosB*sinE, cosL)
	sinDec := sinB*cosE + cosB*sinE*sinL

	// Apparent sidereal time at Greenwich, degrees.
	d := p.JulianUT - 2451545
	t := d / 36525
	gast := 280.46061837 + 360.98564736629*d + 0.000387933*t*t + p.Nutation*cosE

	hourAngle := (gast+loc.Longitude)*rad - ra
	sinPhi, cosPhi := math.Sincos(loc.Latitude * rad)
	alt := math.Asin(sinPhi*sinDec+cosPhi*math.Sqrt(1-sinDec*sinDec)*math.Cos(hourAngle)) / rad

	h0 := sunAltitude
	if moon {
		parallax := math.Asin(earthRadiusKm/body.Distance) / rad
		h0 = 0.7275*parallax - refraction
	}
	return alt - h0
}

// events returns the first rise and first set in [from, to). Either is nil
// when it does not occur, which happens to the Moon about once a month.
func (e engine) events(from, to time.Time, loc Location, moon bool) (rise, set *time.Time) {
	prev, prevAlt := from, e.aboveHorizon(from, loc, moon)
	for prev.Before(to) {
		next := prev.Add(time.Hour)
		if next.After(to) {
			next = to
		}
		alt := e.aboveHorizon(next, loc, moon)
		if (prevAlt < 0) != (alt < 0) {
			lo, hi := prev, next
			for hi.Sub(lo) > time.Second {
				mid := lo.Add(hi.Sub(lo) / 2)
				if (e.aboveHorizon(mid, loc, moon) < 0) == (prevAlt < 0) {
					lo = mid
				} else {
					hi = mid
				}
			}
			t := hi.Round(time.Second)
			if prevAlt < 0 && rise == nil {
				rise = &t
			} else if prevAlt >= 0 && set == nil {
				set = &t
			}
		}
		prev, prevAlt = next, alt
	}
	return rise, set
}
