// Package httpapi exposes the astronomy service over HTTP.
package httpapi

import (
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/parbatsubedi/nepali-panchanga-be/internal/modules/astronomy"
	"github.com/parbatsubedi/nepali-panchanga-be/internal/platform/response"
)

type Handler struct{ svc *astronomy.Service }

func New(svc *astronomy.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(r gin.IRouter) {
	r.GET("/astronomy/positions", h.positions)
}

type bodyDTO struct {
	Tropical float64 `json:"tropical_longitude"`
	Sidereal float64 `json:"sidereal_longitude"`
	Latitude float64 `json:"latitude"`
}

type positionsDTO struct {
	Instant    string  `json:"instant"`
	JulianDay  float64 `json:"julian_day_ut"`
	DeltaT     float64 `json:"delta_t_seconds"`
	Ayanamsa   float64 `json:"ayanamsa"`
	Nutation   float64 `json:"nutation_longitude"`
	Elongation float64 `json:"moon_sun_elongation"`
	Sun        bodyDTO `json:"sun"`
	Moon       bodyDTO `json:"moon"`
}

func round(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// roundAngle keeps a rounded longitude inside [0, 360).
func roundAngle(v float64) float64 { return astronomy.Normalize(round(v)) }

func toBody(b astronomy.Body) bodyDTO {
	return bodyDTO{roundAngle(b.Tropical), roundAngle(b.Sidereal), round(b.Latitude)}
}

func (h *Handler) positions(c *gin.Context) {
	at := time.Now()
	if raw, ok := c.GetQuery("at"); ok {
		var err error
		if at, err = time.Parse(time.RFC3339, raw); err != nil {
			response.Fail(c, http.StatusBadRequest, "INVALID_INSTANT",
				"at must be RFC 3339, for example 2026-04-14T06:00:00+05:45 (encode + as %2B)")
			return
		}
	}
	p, err := h.svc.Positions(at)
	switch {
	case errors.Is(err, astronomy.ErrOutOfRange):
		response.Fail(c, http.StatusBadRequest, "DATE_OUT_OF_RANGE", err.Error())
		return
	case err != nil:
		response.Fail(c, http.StatusInternalServerError, "CALCULATION_FAILED", "Calculation failed")
		return
	}
	response.OK(c, http.StatusOK, "Calculation successful", positionsDTO{
		Instant:    p.Instant.Format(time.RFC3339Nano),
		JulianDay:  p.JulianUT,
		DeltaT:     round(p.DeltaT),
		Ayanamsa:   round(p.Ayanamsa),
		Nutation:   round(p.Nutation),
		Elongation: roundAngle(astronomy.Normalize(p.Moon.Tropical - p.Sun.Tropical)),
		Sun:        toBody(p.Sun),
		Moon:       toBody(p.Moon),
	}, map[string]any{"profile": p.Profile, "engine_version": p.Engine, "ephemeris": p.Ephemeris})
}
