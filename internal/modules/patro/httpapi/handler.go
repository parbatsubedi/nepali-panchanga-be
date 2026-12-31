// Package httpapi exposes the calendar and patro over HTTP.
package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/engine"
	"nepali-panchanga-be/internal/modules/calendar"
	panchangaapi "nepali-panchanga-be/internal/modules/panchanga/httpapi"
	"nepali-panchanga-be/internal/modules/patro"
	"nepali-panchanga-be/internal/platform/response"
)

type Handler struct {
	cal *calendar.Calendar
	svc *patro.Service
}

func New(cal *calendar.Calendar, svc *patro.Service) *Handler { return &Handler{cal, svc} }

func (h *Handler) Register(r gin.IRouter) {
	r.GET("/calendar/convert", h.convert)
	r.GET("/patro/day", h.day)
	r.GET("/patro/month", h.month)
	r.GET("/patro/year", h.year)
}

func meta(extra map[string]any) map[string]any {
	m := map[string]any{}
	for k, v := range patro.Profile() {
		m[k] = v
	}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, calendar.ErrInvalidDate):
		response.Fail(c, http.StatusBadRequest, "INVALID_DATE", "date does not exist; use YYYY-MM-DD")
	case errors.Is(err, calendar.ErrOutOfRange):
		response.Fail(c, http.StatusBadRequest, "DATE_OUT_OF_RANGE", calendar.ErrOutOfRange.Error())
	default:
		panchangaapi.Fail(c, err)
	}
}

// date reads exactly one of ad or bs; with neither it returns fallback.
func (h *Handler) date(c *gin.Context, fallback time.Time) (time.Time, error) {
	ad, hasAD := c.GetQuery("ad")
	bs, hasBS := c.GetQuery("bs")
	switch {
	case hasAD && hasBS:
		return time.Time{}, calendar.ErrInvalidDate
	case hasBS:
		d, err := calendar.Parse(bs)
		if err != nil {
			return time.Time{}, err
		}
		return h.cal.ToAD(d)
	case hasAD:
		t, err := time.Parse(time.DateOnly, ad)
		if err != nil {
			return time.Time{}, calendar.ErrInvalidDate
		}
		return t, nil
	}
	return fallback, nil
}

func (h *Handler) convert(c *gin.Context) {
	ad, err := h.date(c, time.Time{})
	if err == nil && ad.IsZero() {
		err = calendar.ErrInvalidDate
	}
	if err != nil {
		fail(c, err)
		return
	}
	bs, err := h.cal.FromAD(ad)
	if err != nil {
		fail(c, err)
		return
	}
	year, err := h.cal.Year(bs.Year)
	if err != nil {
		fail(c, err)
		return
	}
	status, source, note := year.Info(bs.Month)
	n := calendar.MonthNames[bs.Month-1]
	response.OK(c, http.StatusOK, "Conversion successful", gin.H{
		"ad":      ad.Format(time.DateOnly),
		"bs":      patro.BSDate{Date: bs, Text: bs.String(), MonthName: n[0], MonthNameNE: n[1]},
		"weekday": int(ad.Weekday()),
	}, map[string]any{
		"calendar_status": status, "source": source, "note": note,
		"calendar_rule_version":   engine.RuleVersion,
		"boundary_margin_minutes": year.Margin[bs.Month-1],
	})
}

func (h *Handler) day(c *gin.Context) {
	loc, dto, ok := panchangaapi.Location(c)
	if !ok {
		response.Fail(c, http.StatusBadRequest, "INVALID_LOCATION", panchangaapi.BadLocation)
		return
	}
	ad, err := h.date(c, time.Now().In(loc.Zone))
	if err != nil {
		fail(c, err)
		return
	}
	svc, err := h.svc.WithMethod(panchangaapi.Method(c))
	if err != nil {
		fail(c, err)
		return
	}
	day, err := svc.Day(c.Request.Context(), ad, loc)
	if err != nil {
		fail(c, err)
		return
	}
	if err := svc.Shown(c.Request.Context(), &day); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Calculation successful", day, meta(map[string]any{"location": dto, "profile": day.Panchanga.Profile}))
}

func query(c *gin.Context, name string) (int, bool) {
	v, err := strconv.Atoi(c.Query(name))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_DATE", name+" is required and must be a number")
	}
	return v, err == nil
}

func (h *Handler) month(c *gin.Context) {
	loc, dto, ok := panchangaapi.Location(c)
	if !ok {
		response.Fail(c, http.StatusBadRequest, "INVALID_LOCATION", panchangaapi.BadLocation)
		return
	}
	y, ok := query(c, "year")
	if !ok {
		return
	}
	m, ok := query(c, "month")
	if !ok {
		return
	}
	svc, err := h.svc.WithMethod(panchangaapi.Method(c))
	if err != nil {
		fail(c, err)
		return
	}
	month, err := svc.Month(c.Request.Context(), y, m, loc)
	if err != nil {
		fail(c, err)
		return
	}
	for i := range month.Days {
		if err := svc.Shown(c.Request.Context(), &month.Days[i]); err != nil {
			fail(c, err)
			return
		}
	}
	response.OK(c, http.StatusOK, "Calculation successful", month,
		meta(map[string]any{"location": dto, "profile": month.Days[0].Panchanga.Profile}))
}

func (h *Handler) year(c *gin.Context) {
	y, ok := query(c, "year")
	if !ok {
		return
	}
	year, err := h.svc.Year(c.Request.Context(), y)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Calendar year", year, meta(nil))
}
