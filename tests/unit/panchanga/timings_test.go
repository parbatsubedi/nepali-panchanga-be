package panchanga_test

import (
	"testing"
	"time"

	"nepali-panchanga-be/internal/modules/panchanga"
)

// A day of exactly twelve hours makes each eighth ninety minutes.
func TestTimings(t *testing.T) {
	sunrise := time.Date(2026, 1, 4, 6, 0, 0, 0, time.UTC) // a Sunday
	sunset, next := sunrise.Add(12*time.Hour), sunrise.Add(24*time.Hour)
	clock := func(at time.Time) string { return at.Format("15:04") }
	// Weekday by weekday: Rahu Kaal, first of the day, first of the night.
	for weekday, want := range [][3]string{
		{"16:30", "Udveg", "Shubha"}, {"07:30", "Amrit", "Chara"}, {"15:00", "Roga", "Kaal"},
		{"12:00", "Labha", "Udveg"}, {"13:30", "Shubha", "Amrit"}, {"10:30", "Chara", "Roga"},
		{"09:00", "Kaal", "Labha"},
	} {
		got := panchanga.TimingsOf(time.Weekday(weekday), sunrise, sunset, next)
		day, night := got.Choghadiya.Day, got.Choghadiya.Night
		if clock(got.RahuKaal.Start) != want[0] || day[0].EN != want[1] || night[0].EN != want[2] {
			t.Errorf("%v: %s %s %s", time.Weekday(weekday), clock(got.RahuKaal.Start), day[0].EN, night[0].EN)
		}
		if len(day) != 8 || day[7].EN != day[0].EN || !day[7].End.Equal(sunset) || !night[7].End.Equal(next) {
			t.Errorf("%v: the parts do not fill the day and night", time.Weekday(weekday))
		}
		if got.Abhijit.Avoided != (time.Weekday(weekday) == time.Wednesday) {
			t.Errorf("%v: avoided %v", time.Weekday(weekday), got.Abhijit.Avoided)
		}
	}
	noon := panchanga.TimingsOf(time.Sunday, sunrise, sunset, next).Abhijit
	if clock(noon.Start) != "11:36" || clock(noon.End) != "12:24" {
		t.Errorf("abhijit %s to %s", clock(noon.Start), clock(noon.End))
	}
}
