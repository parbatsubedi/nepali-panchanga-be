// Package httpapi serves the rashifal of a day, month or year, as seen from
// Kathmandu at six in the morning.
package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/panchanga"
	panchangaapi "nepali-panchanga-be/internal/modules/panchanga/httpapi"
	"nepali-panchanga-be/internal/modules/rashifal"
	"nepali-panchanga-be/internal/platform/response"
)

type Handler struct {
	cal  *calendar.Calendar
	days *panchanga.Service
	now  func() time.Time
}

func New(cal *calendar.Calendar, days *panchanga.Service) *Handler {
	return &Handler{cal, days, time.Now}
}

func (handler *Handler) Register(router gin.IRouter) { router.GET("/rashifal", handler.read) }

func (handler *Handler) read(c *gin.Context) {
	period := rashifal.Period(c.DefaultQuery("period", string(rashifal.Day)))
	if period != rashifal.Day && period != rashifal.Month && period != rashifal.Year {
		response.Fail(c, http.StatusBadRequest, "INVALID_REQUEST", "period must be day, month or year")
		return
	}
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		panchangaapi.Fail(c, err)
		return
	}
	date, err := handler.date(c.Query("bs"), zone)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_DATE", "date does not exist or is out of range; use YYYY-MM-DD")
		return
	}
	instants, err := handler.instants(period, date, zone)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "DATE_OUT_OF_RANGE", calendar.ErrOutOfRange.Error())
		return
	}
	samples := make([]rashifal.Sky, len(instants))
	for i, instant := range instants {
		if samples[i], err = handler.sky(c.Request.Context(), instant, zone); err != nil {
			panchangaapi.Fail(c, err)
			return
		}
	}
	month := calendar.MonthNames[date.Month-1]
	response.OK(c, http.StatusOK, "Calculation successful", gin.H{
		"period": period, "year": date.Year, "month": date.Month, "day": date.Day,
		"month_name": month[0], "month_name_ne": month[1],
		"signs": rashifal.Read(period, samples),
	}, map[string]any{"profile": astronomy.ProfileID, "engine_version": astronomy.EngineVersion})
}

// date is the BS date asked for, or today in Kathmandu.
func (handler *Handler) date(bs string, zone *time.Location) (calendar.Date, error) {
	if bs == "" {
		year, month, day := handler.now().In(zone).Date()
		return handler.cal.FromAD(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
	}
	date, err := calendar.Parse(bs)
	if err == nil {
		// Parse checks the form; ToAD also that the day exists.
		_, err = handler.cal.ToAD(date)
	}
	return date, err
}

// instants are when the sky is looked at: once for a day, weekly through a
// month, and in the middle of each month of a year.
func (handler *Handler) instants(period rashifal.Period, date calendar.Date, zone *time.Location) ([]time.Time, error) {
	morning := func(day time.Time, later int) time.Time {
		year, month, number := day.AddDate(0, 0, later).Date()
		return time.Date(year, month, number, 6, 0, 0, 0, zone)
	}
	if period == rashifal.Day {
		day, err := handler.cal.ToAD(date)
		return []time.Time{morning(day, 0)}, err
	}
	year, err := handler.cal.Year(date.Year)
	if err != nil {
		return nil, err
	}
	var instants []time.Time
	if period == rashifal.Month {
		for week := range 5 {
			instants = append(instants, morning(year.MonthStart(date.Month), week*7))
		}
		return instants, nil
	}
	for month := 1; month <= 12; month++ {
		instants = append(instants, morning(year.MonthStart(month), 14))
	}
	return instants, nil
}

// sky takes the Moon from the Surya Siddhanta, as the patro does, and the other
// grahas from modern astronomy.
func (handler *Handler) sky(ctx context.Context, at time.Time, zone *time.Location) (rashifal.Sky, error) {
	var sky rashifal.Sky
	places, err := handler.days.Grahas(at, panchanga.Location{Latitude: 27.7172, Longitude: 85.3240, Zone: zone})
	if err != nil {
		return sky, err
	}
	for i, graha := range places.Grahas {
		sky[i] = graha.Rashi.ID - 1
	}
	_, longitudes, err := handler.days.Traditional(ctx, at, zone)
	sky[rashifal.Moon] = int(longitudes.Moon/30) % 12
	return sky, err
}
