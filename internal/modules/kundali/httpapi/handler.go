// Package httpapi exposes the birth chart over HTTP. It takes the birth details
// in the request body so that they stay out of access logs.
// What was typed is kept in the database; the chart is not.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/kundali"
	"nepali-panchanga-be/internal/modules/kundali/reading"
	"nepali-panchanga-be/internal/modules/panchanga"
	panchangaapi "nepali-panchanga-be/internal/modules/panchanga/httpapi"
	"nepali-panchanga-be/internal/modules/patrika"
	"nepali-panchanga-be/internal/modules/patro"
	"nepali-panchanga-be/internal/platform/response"
)

// Recorder keeps who asked for a chart.
type Recorder interface {
	Record(ctx context.Context, request kundali.Request) error
}

type Handler struct {
	cal *calendar.Calendar
	svc *panchanga.Service
	// Records is nil without a database, and then nothing is kept.
	Records Recorder
}

func New(cal *calendar.Calendar, svc *panchanga.Service) *Handler {
	return &Handler{cal: cal, svc: svc}
}

func (h *Handler) Register(r gin.IRouter) {
	r.POST("/kundali", h.cast)
	r.GET("/lagna", h.lagnas)
	r.POST("/kundali/milan", h.milan)
}

// person is who the chart is for, as typed. It is kept with the request.
type person struct {
	FullName   string `json:"full_name" binding:"max=120"`
	FatherName string `json:"father_name" binding:"max=120"`
	BirthPlace string `json:"birth_place" binding:"max=200"`
}

// request gives the birth date as exactly one of ad or bs, and the wall clock
// time at the place.
type request struct {
	person
	AD       string   `json:"ad"`
	BS       string   `json:"bs"`
	Time     string   `json:"time" binding:"required"`
	Lat      *float64 `json:"lat" binding:"required"`
	Lon      *float64 `json:"lon" binding:"required"`
	Timezone string   `json:"tz" binding:"required"`
}

func (h *Handler) date(in request) (time.Time, error) {
	if (in.AD == "") == (in.BS == "") {
		return time.Time{}, calendar.ErrInvalidDate
	}
	if in.AD != "" {
		t, err := time.Parse(time.DateOnly, in.AD)
		if err != nil {
			return time.Time{}, calendar.ErrInvalidDate
		}
		return t, nil
	}
	d, err := calendar.Parse(in.BS)
	if err != nil {
		return time.Time{}, err
	}
	return h.cal.ToAD(d)
}

func (h *Handler) cast(c *gin.Context) {
	// Names in Devanagari are three bytes a letter.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var in request
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_REQUEST", "send time, lat, lon, tz and one of ad or bs")
		return
	}
	date, err := h.date(in)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_DATE", "date does not exist or is out of range; use YYYY-MM-DD")
		return
	}
	clock, err := time.Parse("15:04", in.Time)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_TIME", "time must be HH:MM")
		return
	}
	zone, err := time.LoadLocation(in.Timezone)
	if err != nil || in.Timezone == "Local" {
		response.Fail(c, http.StatusBadRequest, "INVALID_LOCATION", "unknown timezone")
		return
	}
	y, m, d := date.Date()
	birth := time.Date(y, m, d, clock.Hour(), clock.Minute(), 0, 0, zone)
	chart, err := kundali.Cast(c.Request.Context(), h.svc, birth,
		panchanga.Location{Latitude: *in.Lat, Longitude: *in.Lon, Zone: zone})
	if err != nil {
		panchangaapi.Fail(c, err)
		return
	}
	bs, err := h.cal.FromAD(date)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "DATE_OUT_OF_RANGE", calendar.ErrOutOfRange.Error())
		return
	}
	h.record(c.Request.Context(), in, date)
	analysis := chart.Analyse(h.calendar(bs))
	// The transits are those of the moment of asking, seen from the birth place.
	today, err := kundali.Cast(c.Request.Context(), h.svc, time.Now().In(zone),
		panchanga.Location{Latitude: *in.Lat, Longitude: *in.Lon, Zone: zone})
	if err != nil {
		panchangaapi.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	n := calendar.MonthNames[bs.Month-1]
	response.OK(c, http.StatusOK, "Calculation successful", struct {
		kundali.Kundali
		BS       patro.BSDate     `json:"bs"`
		Eras     patro.Eras       `json:"eras"`
		Analysis kundali.Analysis `json:"analysis"`
		Reading  reading.Reading  `json:"reading"`
	}{chart, patro.BSDate{Date: bs, Text: bs.String(), MonthName: n[0], MonthNameNE: n[1]},
		patro.ErasOf(bs.Year, date, chart.LunarMonth), analysis, reading.Of(chart, analysis, today.Grahas)}, map[string]any{
		"profile": astronomy.ProfileID, "engine_version": astronomy.EngineVersion,
	})
}

// calendar is what the analysis of a chart born on a BS date needs.
func (h *Handler) calendar(born calendar.Date) kundali.Calendar {
	weekday := func(month int) time.Weekday {
		// The birth date is in range, so the first of its month and year are too.
		first, _ := h.cal.ToAD(calendar.Date{Year: born.Year, Month: month, Day: 1})
		return first.Weekday()
	}
	return kundali.Calendar{
		Now: time.Now(),
		BS: func(at time.Time) string {
			year, month, day := at.Date()
			date, err := h.cal.FromAD(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
			if err != nil {
				return ""
			}
			return date.String()
		},
		YearStart: weekday(1), MonthStart: weekday(born.Month),
	}
}

// record keeps the request. A failure is logged and the reader still gets the chart.
func (h *Handler) record(ctx context.Context, in request, date time.Time) {
	if h.Records == nil {
		return
	}
	err := h.Records.Record(ctx, kundali.Request{
		FullName: strings.TrimSpace(in.FullName), FatherName: strings.TrimSpace(in.FatherName),
		BirthPlace: strings.TrimSpace(in.BirthPlace), BirthDate: date, BirthTime: in.Time,
		Latitude: *in.Lat, Longitude: *in.Lon, Timezone: in.Timezone,
	})
	if err != nil {
		slog.ErrorContext(ctx, "keep kundali request", "error", err)
	}
}

// lagnas answers for one BS date at a place: the day's panchanga at sunrise and
// its rising signs, for writing a muhurta.
func (h *Handler) lagnas(c *gin.Context) {
	lat, latErr := strconv.ParseFloat(c.Query("lat"), 64)
	lon, lonErr := strconv.ParseFloat(c.Query("lon"), 64)
	zone, zoneErr := time.LoadLocation(c.Query("tz"))
	if latErr != nil || lonErr != nil || zoneErr != nil || c.Query("tz") == "" || c.Query("tz") == "Local" {
		response.Fail(c, http.StatusBadRequest, "INVALID_LOCATION", "unknown timezone")
		return
	}
	bs, err := calendar.Parse(c.Query("bs"))
	var date time.Time
	if err == nil {
		date, err = h.cal.ToAD(bs)
	}
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_DATE", "date does not exist or is out of range; use YYYY-MM-DD")
		return
	}
	loc := panchanga.Location{Latitude: lat, Longitude: lon, Zone: zone}
	// The chart of the day's noon gives the sunrise, what was in force then, the
	// lunar month and the eras.
	y, m, d := date.Date()
	chart, err := kundali.Cast(c.Request.Context(), h.svc, time.Date(y, m, d, 12, 0, 0, 0, zone), loc)
	if err != nil {
		panchangaapi.Fail(c, err)
		return
	}
	// The next sunrise, to the minute, is that of the following day's noon.
	after, err := kundali.Cast(c.Request.Context(), h.svc, time.Date(y, m, d+1, 12, 0, 0, 0, zone), loc)
	if err != nil {
		panchangaapi.Fail(c, err)
		return
	}
	spans, err := kundali.Lagnas(h.svc, chart.Sunrise, after.Sunrise, loc)
	if err != nil {
		panchangaapi.Fail(c, err)
		return
	}
	month := calendar.MonthNames[bs.Month-1]
	eras := patro.ErasOf(bs.Year, date, chart.LunarMonth)
	paksha := ""
	if p := chart.Udaya.Tithi.Paksha; p != nil {
		paksha = p.NE
	}
	for i, l := range spans {
		spans[i].Muhurta = patrika.Muhurta(l.Ishta.Ghadi, l.Ishta.Pala, l.Start.Format("15:04"), l.Lagna.NE, l.Navamsa.NE)
	}
	written := patrika.Write(patrika.Day{
		Shaka: eras.Shaka, Year: bs.Year, Date: bs.Day, Month: month[1],
		LunarMonth: chart.LunarMonth.NE, Paksha: paksha, Tithi: chart.Udaya.Tithi.NE, Vara: chart.Vara.NE,
		Nakshatra: chart.Udaya.Nakshatra.NE, Yoga: chart.Udaya.Yoga.NE, Karana: chart.Panchanga.Karana[0].NE,
	})
	response.OK(c, http.StatusOK, "Calculation successful", struct {
		BS         patro.BSDate         `json:"bs"`
		Eras       patro.Eras           `json:"eras"`
		LunarMonth panchanga.LunarMonth `json:"lunar_month"`
		Vara       element.Name         `json:"vara"`
		Udaya      kundali.Udaya        `json:"udaya"`
		Karana     element.Name         `json:"karana"`
		Sunrise    time.Time            `json:"sunrise"`
		Lagnas     []kundali.LagnaSpan  `json:"lagnas"`
		Patrika    patrika.Text         `json:"patrika"`
	}{
		patro.BSDate{Date: bs, Text: bs.String(), MonthName: month[0], MonthNameNE: month[1]},
		eras, chart.LunarMonth, chart.Vara, chart.Udaya,
		chart.Panchanga.Karana[0].Name, chart.Sunrise, spans, written,
	}, map[string]any{"profile": astronomy.ProfileID, "engine_version": astronomy.EngineVersion})
}

// born is one person's birth moment. The Moon is the same from every place, so
// no coordinates are asked for.
type born struct {
	AD       string `json:"ad"`
	BS       string `json:"bs"`
	Time     string `json:"time" binding:"required"`
	Timezone string `json:"tz" binding:"required"`
}

// moon answers the request itself when the birth cannot be read.
func (h *Handler) moon(c *gin.Context, in born) (kundali.MoonSign, bool) {
	date, err := h.date(request{AD: in.AD, BS: in.BS})
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_DATE", "date does not exist or is out of range; use YYYY-MM-DD")
		return kundali.MoonSign{}, false
	}
	clock, err := time.Parse("15:04", in.Time)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_TIME", "time must be HH:MM")
		return kundali.MoonSign{}, false
	}
	zone, err := time.LoadLocation(in.Timezone)
	if err != nil || in.Timezone == "Local" {
		response.Fail(c, http.StatusBadRequest, "INVALID_LOCATION", "unknown timezone")
		return kundali.MoonSign{}, false
	}
	y, m, d := date.Date()
	moon, err := kundali.CastMoon(c.Request.Context(), h.svc, time.Date(y, m, d, clock.Hour(), clock.Minute(), 0, 0, zone), zone)
	if err != nil {
		panchangaapi.Fail(c, err)
		return kundali.MoonSign{}, false
	}
	return moon, true
}

func (h *Handler) milan(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
	var in struct {
		Groom born `json:"groom" binding:"required"`
		Bride born `json:"bride" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_REQUEST", "send groom and bride, each with time, tz and one of ad or bs")
		return
	}
	groom, ok := h.moon(c, in.Groom)
	if !ok {
		return
	}
	bride, ok := h.moon(c, in.Bride)
	if !ok {
		return
	}
	c.Header("Cache-Control", "no-store")
	response.OK(c, http.StatusOK, "Calculation successful", kundali.Match(groom, bride), map[string]any{
		"profile": astronomy.ProfileID, "engine_version": astronomy.EngineVersion,
	})
}
