// Package httpapi exposes the fit days of a BS year over HTTP.
package httpapi

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/panchanga"
	panchangaapi "nepali-panchanga-be/internal/modules/panchanga/httpapi"
	"nepali-panchanga-be/internal/modules/patro"
	"nepali-panchanga-be/internal/modules/sait"
	"nepali-panchanga-be/internal/platform/response"
)

type Month struct {
	Month  int    `json:"month"`
	Name   string `json:"name"`
	NameNE string `json:"name_ne"`
	Days   []int  `json:"days"`
}

type Occasion struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	NameNE string `json:"name_ne"`
	// Calculated is false for a list copied from a published panchanga.
	Calculated bool    `json:"calculated"`
	Months     []Month `json:"months"`
}

type Year struct {
	Year      int        `json:"year"`
	Occasions []Occasion `json:"occasions"`
}

var calculated = []struct {
	id, name, ne string
	fits         func(sait.Sky) bool
}{
	{"agni", "Agni (homa)", "अग्नि जुरेको (होम)", sait.Agni},
	{"rudri", "Rudri", "रुद्री जुरेको", sait.Rudri},
}

var published = []struct{ id, name, ne string }{
	{"vivah", "Marriage", "विवाह"},
	{"bratabandha", "Bratabandha", "व्रतबन्ध"},
	{"pasni", "Rice feeding (Pasni)", "पास्नी"},
	{"griha_pravesh", "House entering", "गृह प्रवेश"},
	{"griharambha", "House foundation", "गृहारम्भ"},
	{"business", "Opening a shop", "पसल खोल्ने"},
}

type Handler struct {
	cal  *calendar.Calendar
	svc  *patro.Service
	mu   sync.Mutex
	done map[int]Year // a year takes a second or more to work out, and never changes
	// Every list is for Kathmandu, as the published ones are.
	kathmandu panchanga.Location
}

func New(cal *calendar.Calendar, svc *patro.Service) *Handler {
	zone, err := time.LoadLocation("Asia/Kathmandu")
	if err != nil {
		panic("sait: " + err.Error())
	}
	return &Handler{cal: cal, svc: svc, done: map[int]Year{}, kathmandu: panchanga.Location{Latitude: 27.7172, Longitude: 85.3240, Zone: zone}}
}

func (h *Handler) Register(router gin.IRouter) { router.GET("/sait", h.read) }

func (h *Handler) read(c *gin.Context) {
	var year int
	if text, given := c.GetQuery("year"); given {
		n, err := strconv.Atoi(text)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, "INVALID_DATE", "year is required and must be a number")
			return
		}
		year = n
	} else {
		today, err := h.cal.FromAD(time.Now().In(h.kathmandu.Zone))
		if err != nil {
			fail(c, err)
			return
		}
		year = today.Year
	}
	out, err := h.year(c.Request.Context(), year)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, http.StatusOK, "Calculation successful", out, map[string]any{"sources": sait.Sources, "verified": false})
}

func fail(c *gin.Context, err error) {
	if errors.Is(err, calendar.ErrOutOfRange) {
		response.Fail(c, http.StatusBadRequest, "DATE_OUT_OF_RANGE", calendar.ErrOutOfRange.Error())
		return
	}
	panchangaapi.Fail(c, err)
}

// year works out one BS year for Kathmandu.
func (h *Handler) year(ctx context.Context, year int) (Year, error) {
	// One at a time: the same year asked twice is worked out once.
	h.mu.Lock()
	defer h.mu.Unlock()
	if out, ok := h.done[year]; ok {
		return out, nil
	}
	if _, err := h.cal.Year(year); err != nil {
		return Year{}, err
	}
	// The year and the month on either side, which the blocked days look into.
	type at struct{ year, month int }
	wanted := []at{{year - 1, 12}}
	for m := 1; m <= 12; m++ {
		wanted = append(wanted, at{year, m})
	}
	wanted = append(wanted, at{year + 1, 1})
	months, errs := make([]patro.Month, len(wanted)), make([]error, len(wanted))
	var wait sync.WaitGroup
	for i, w := range wanted {
		wait.Go(func() { months[i], errs[i] = h.svc.Month(ctx, w.year, w.month, h.kathmandu) })
	}
	wait.Wait()

	var skies []sait.Sky
	var dates []calendar.Date
	for i, month := range months {
		if err := errs[i]; err != nil {
			// Past either end of the calendar there is nothing to look into.
			if wanted[i].year != year && errors.Is(err, calendar.ErrOutOfRange) {
				continue
			}
			return Year{}, err
		}
		days := month.Days
		switch i {
		case 0:
			days = days[len(days)-sait.Margin:]
		case len(months) - 1:
			days = days[:sait.Margin]
		}
		for _, day := range days {
			skies, dates = append(skies, sky(day)), append(dates, day.BS.Date)
		}
	}

	blocked := sait.Blocked(skies)
	out := Year{Year: year}
	add := func(id, name, ne string, isCalculated bool, days map[int][]int) {
		occasion := Occasion{ID: id, Name: name, NameNE: ne, Calculated: isCalculated}
		for m := 1; m <= 12; m++ {
			if len(days[m]) > 0 {
				n := calendar.MonthNames[m-1]
				occasion.Months = append(occasion.Months, Month{m, n[0], n[1], days[m]})
			}
		}
		out.Occasions = append(out.Occasions, occasion)
	}
	for _, rule := range calculated {
		days := map[int][]int{}
		for i, s := range skies {
			if dates[i].Year == year && !blocked[i] && rule.fits(s) {
				days[dates[i].Month] = append(days[dates[i].Month], dates[i].Day)
			}
		}
		add(rule.id, rule.name, rule.ne, true, days)
	}
	for _, list := range published {
		if days := sait.Published(year, list.id); days != nil {
			add(list.id, list.name, list.ne, false, days)
		}
	}
	h.done[year] = out
	return out, nil
}

func sky(day patro.Day) sait.Sky {
	longitude := map[int]float64{}
	retrograde := map[int]bool{}
	for _, g := range day.Panchanga.Grahas {
		longitude[g.ID], retrograde[g.ID] = g.Longitude, g.Retrograde
	}
	const sun, jupiter, venus = 1, 5, 6
	from := func(id int) float64 { return math.Remainder(longitude[id]-longitude[sun], 360) }
	return sait.Sky{
		Tithi: day.Panchanga.Elements.Tithi[0].ID, Vara: day.Panchanga.Vara.ID,
		LunarMonth: day.LunarMonth.ID, Adhik: day.LunarMonth.Adhik,
		Jupiter: from(jupiter), Venus: from(venus), VenusRetrograde: retrograde[venus],
	}
}
