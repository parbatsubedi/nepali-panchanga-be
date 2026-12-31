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
	// Agreement is how much of a printed panchanga the rules matched, in per
	// cent. 0 means there was nothing to measure them against.
	Agreement int     `json:"agreement"`
	Months    []Month `json:"months"`
}

type Year struct {
	Year      int        `json:"year"`
	Occasions []Occasion `json:"occasions"`
}

var names = map[string][2]string{
	"agni": {"Agni (homa)", "अग्नि जुरेको (होम)"}, "rudri": {"Rudri", "रुद्री जुरेको"},
	"vivah": {"Marriage", "विवाह"}, "bratabandha": {"Bratabandha", "व्रतबन्ध"}, "pasni": {"Rice feeding (Pasni)", "पास्नी"},
	"griha_pravesh": {"House entering", "गृह प्रवेश"}, "griharambha": {"House foundation", "गृहारम्भ"},
	"business": {"Opening a shop", "पसल खोल्ने"}, "gadi_puja": {"Vehicle puja", "गाडी पूजा"},
	"chudakarma": {"First haircut (Chudakarma)", "चूडाकर्म / मुण्डन"}, "vidyarambha": {"Beginning studies", "विद्यारम्भ / व्याकरण आरम्भ"},
	"vastu_puja": {"Vastu puja", "वास्तु पूजन"}, "jirna_griha_pravesh": {"Entering an old house", "जीर्ण गृह प्रवेश"},
	"main_door": {"Fixing the main door", "मूल ढोका राख्ने"}, "cattle_shed": {"Moving cattle to a shed", "पशु गृह प्रवेश (गोठ सार्ने)"},
	"lending": {"Lending and borrowing", "द्रव्य प्रयोग (ऋण लेनदेन)"}, "grain_store": {"Storing grain", "भकारी भर्ने (अन्न भण्डारण)"},
}

type rule struct {
	id        string
	agreement int
	fits      func(sait.Sky) bool
}

func rules() []rule {
	out := []rule{{"agni", 97, sait.Agni}, {"rudri", 95, sait.Rudri}}
	for _, c := range sait.Ceremonies {
		out = append(out, rule{c.ID, c.Agreement, c.Fits})
	}
	return out
}

type Handler struct {
	cal  *calendar.Calendar
	svc  *patro.Service
	mu   sync.Mutex
	done map[int]Year // a year takes a second or more to work out, and never changes
	// Every list is for Kathmandu, as printed panchangas are.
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
	response.OK(c, http.StatusOK, "Calculation successful", out, map[string]any{"verified": false})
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
			s := sky(day)
			s.Sankranti = day.BS.Day == 1 || day.BS.Day == month.Length
			skies, dates = append(skies, s), append(dates, day.BS.Date)
		}
	}

	blocked := sait.Blocked(skies)
	out := Year{Year: year}
	for _, r := range rules() {
		days := map[int][]int{}
		for i, s := range skies {
			if dates[i].Year == year && !blocked[i] && r.fits(s) {
				days[dates[i].Month] = append(days[dates[i].Month], dates[i].Day)
			}
		}
		occasion := Occasion{ID: r.id, Name: names[r.id][0], NameNE: names[r.id][1], Agreement: r.agreement, Months: []Month{}}
		for m := 1; m <= 12; m++ {
			if len(days[m]) > 0 {
				n := calendar.MonthNames[m-1]
				occasion.Months = append(occasion.Months, Month{m, n[0], n[1], days[m]})
			}
		}
		out.Occasions = append(out.Occasions, occasion)
	}
	h.done[year] = out
	return out, nil
}

func sky(day patro.Day) sait.Sky {
	longitude := map[int]float64{}
	retrograde := map[int]bool{}
	var planets [9]int
	for _, g := range day.Panchanga.Grahas {
		longitude[g.ID], retrograde[g.ID] = g.Longitude, g.Retrograde
		planets[g.ID-1] = g.Nakshatra.ID
	}
	const sun, jupiter, venus = 1, 5, 6
	from := func(id int) float64 { return math.Remainder(longitude[id]-longitude[sun], 360) }
	p := day.Panchanga
	var nakshatras []sait.Nakshatra
	for _, n := range p.Elements.Nakshatra {
		until := func(end time.Time) float64 {
			start := n.Start
			if start.Before(p.Sunrise) {
				start = p.Sunrise
			}
			if n.End.Before(end) {
				end = n.End
			}
			return end.Sub(start).Hours()
		}
		nakshatras = append(nakshatras, sait.Nakshatra{ID: n.ID, Hours: until(p.NextSunrise), DayHours: until(p.Sunset)})
	}
	return sait.Sky{
		Tithi: p.Elements.Tithi[0].ID, Vara: p.Vara.ID,
		LunarMonth: day.LunarMonth.ID, Adhik: day.LunarMonth.Adhik,
		Jupiter: from(jupiter), Venus: from(venus), VenusRetrograde: retrograde[venus],
		Month: day.BS.Month, Yoga: p.Elements.Yoga[0].ID, Nakshatras: nakshatras, Planets: planets,
	}
}
