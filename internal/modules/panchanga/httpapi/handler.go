// Package httpapi exposes the panchanga service over HTTP.
package httpapi

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"
	_ "time/tzdata" // zone rules independent of the host

	"github.com/gin-gonic/gin"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/panchanga"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/platform/response"
)

var kathmandu = struct {
	lat, lon float64
	zone     string
}{27.7172, 85.3240, "Asia/Kathmandu"}

type Handler struct{ svc *panchanga.Service }

func New(svc *panchanga.Service) *Handler { return &Handler{svc} }

func (h *Handler) Register(r gin.IRouter) {
	r.GET("/panchanga/day", h.day)
	r.GET("/panchanga/at", h.at)
}

type LocationDTO struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

// Location reads lat, lon and tz: all three, or none for Kathmandu.
func Location(c *gin.Context) (panchanga.Location, LocationDTO, bool) {
	dto := LocationDTO{kathmandu.lat, kathmandu.lon, kathmandu.zone}
	lat, hasLat := c.GetQuery("lat")
	lon, hasLon := c.GetQuery("lon")
	zone, hasZone := c.GetQuery("tz")
	if hasLat || hasLon || hasZone {
		var err1, err2 error
		dto.Latitude, err1 = strconv.ParseFloat(lat, 64)
		dto.Longitude, err2 = strconv.ParseFloat(lon, 64)
		dto.Timezone = zone
		if err1 != nil || err2 != nil || zone == "" || zone == "Local" {
			return panchanga.Location{}, dto, false
		}
	}
	loaded, err := time.LoadLocation(dto.Timezone)
	if err != nil {
		return panchanga.Location{}, dto, false
	}
	return panchanga.Location{Latitude: dto.Latitude, Longitude: dto.Longitude, Zone: loaded}, dto, true
}

const BadLocation = "give lat, lon and tz (IANA zone name) together, or none"

// Method reads the optional method query parameter.
func Method(c *gin.Context) panchanga.Method {
	return panchanga.Method(c.DefaultQuery("method", string(panchanga.Surya)))
}

func meta(profile string, p astronomy.Positions, loc LocationDTO) map[string]any {
	return map[string]any{
		"profile": profile, "degrees_profile": p.Profile, "engine_version": p.Engine, "ephemeris": p.Ephemeris, "location": loc,
	}
}

type degreesDTO struct {
	Ayanamsa     float64 `json:"ayanamsa"`
	SunTropical  float64 `json:"sun_tropical"`
	SunSidereal  float64 `json:"sun_sidereal"`
	MoonTropical float64 `json:"moon_tropical"`
	MoonSidereal float64 `json:"moon_sidereal"`
	Elongation   float64 `json:"moon_sun_elongation"`
}

func angle(v float64) float64 { return astronomy.Normalize(math.Round(v*1e6) / 1e6) }

func degrees(p astronomy.Positions) degreesDTO {
	return degreesDTO{
		Ayanamsa:    angle(p.Ayanamsa),
		SunTropical: angle(p.Sun.Tropical), SunSidereal: angle(p.Sun.Sidereal),
		MoonTropical: angle(p.Moon.Tropical), MoonSidereal: angle(p.Moon.Sidereal),
		Elongation: angle(astronomy.Normalize(p.Moon.Tropical - p.Sun.Tropical)),
	}
}

func Fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, panchanga.ErrMethod):
		response.Fail(c, http.StatusBadRequest, "INVALID_METHOD", panchanga.ErrMethod.Error())
	case errors.Is(err, panchanga.ErrLocation):
		response.Fail(c, http.StatusBadRequest, "INVALID_LOCATION", panchanga.ErrLocation.Error())
	case errors.Is(err, astronomy.ErrOutOfRange):
		response.Fail(c, http.StatusBadRequest, "DATE_OUT_OF_RANGE", astronomy.ErrOutOfRange.Error())
	default:
		slog.ErrorContext(c.Request.Context(), "panchanga calculation", "error", err)
		response.Fail(c, http.StatusInternalServerError, "CALCULATION_FAILED", "Calculation failed")
	}
}

func (h *Handler) day(c *gin.Context) {
	loc, dto, ok := Location(c)
	if !ok {
		response.Fail(c, http.StatusBadRequest, "INVALID_LOCATION", BadLocation)
		return
	}
	date := time.Now().In(loc.Zone)
	if raw, given := c.GetQuery("date"); given {
		var err error
		if date, err = time.Parse(time.DateOnly, raw); err != nil {
			response.Fail(c, http.StatusBadRequest, "INVALID_DATE", "date must be an AD date, YYYY-MM-DD")
			return
		}
	}
	svc, err := h.svc.WithMethod(Method(c))
	if err != nil {
		Fail(c, err)
		return
	}
	day, err := svc.Day(c.Request.Context(), date, loc)
	if err != nil {
		Fail(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Calculation successful", struct {
		panchanga.Day
		Degrees degreesDTO `json:"degrees_at_sunrise"`
	}{day, degrees(day.AtSunrise)}, meta(day.Profile, day.AtSunrise, dto))
}

func (h *Handler) at(c *gin.Context) {
	loc, dto, ok := Location(c)
	if !ok {
		response.Fail(c, http.StatusBadRequest, "INVALID_LOCATION", BadLocation)
		return
	}
	at := time.Now()
	if raw, given := c.GetQuery("at"); given {
		var err error
		if at, err = time.Parse(time.RFC3339, raw); err != nil {
			response.Fail(c, http.StatusBadRequest, "INVALID_INSTANT", "at must be RFC 3339 (encode + as %2B)")
			return
		}
	}
	svc, err := h.svc.WithMethod(Method(c))
	if err != nil {
		Fail(c, err)
		return
	}
	in, err := svc.At(c.Request.Context(), at, loc)
	if err != nil {
		Fail(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Calculation successful", struct {
		Longitudes panchanga.Longitudes `json:"longitudes"`
		Instant    time.Time            `json:"instant"`
		Vara       panchanga.Name       `json:"vara"`
		Elements   panchanga.Elements   `json:"elements"`
		Degrees    degreesDTO           `json:"degrees"`
	}{in.Longitudes, at.In(loc.Zone), in.Vara, in.Elements, degrees(in.Positions)}, meta(in.Profile, in.Positions, dto))
}
