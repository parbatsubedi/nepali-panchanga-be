// Package kundali_test needs a PostgreSQL that it may wipe (make test-db).
package kundali_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/meeus"
	"nepali-panchanga-be/internal/modules/calendar"
	"nepali-panchanga-be/internal/modules/kundali/httpapi"
	"nepali-panchanga-be/internal/modules/kundali/store"
	"nepali-panchanga-be/internal/modules/panchanga"
	"nepali-panchanga-be/internal/platform/database"
	"nepali-panchanga-be/migrations"
)

func TestRequestIsKept(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL (make test-db)")
	}
	ctx := context.Background()
	connection, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{"DROP SCHEMA public CASCADE", "CREATE SCHEMA public"} {
		if err := connection.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := database.Migrate(ctx, connection, migrations.Files); err != nil {
		t.Fatal(err)
	}
	ephemeris, err := meeus.New()
	if err != nil {
		t.Fatal(err)
	}
	bs, err := calendar.New()
	if err != nil {
		t.Fatal(err)
	}
	handler := httpapi.New(bs, panchanga.NewService(astronomy.NewService(ephemeris)))
	handler.Records = store.New(connection)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler.Register(router)

	post := func(body string) int {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/kundali", strings.NewReader(body)))
		return recorder.Code
	}
	const birth = `"ad":"2000-01-01","time":"06:30","lat":27.7,"lon":85.3,"tz":"Asia/Kathmandu"`
	if code := post(`{` + birth + `,"full_name":" सीता शर्मा ","father_name":"राम शर्मा","birth_place":"Kathmandu"}`); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	// A request that gets no chart is not kept.
	if code := post(`{"ad":"2000-13-01","time":"06:30","lat":27.7,"lon":85.3,"tz":"Asia/Kathmandu"}`); code != http.StatusBadRequest {
		t.Fatalf("bad date: status %d", code)
	}
	var rows []struct{ FullName, FatherName, BirthPlace, BirthDate, BirthTime string }
	err = connection.Raw(`SELECT full_name, father_name, birth_place, birth_date::text, birth_time FROM kundali_requests`).Scan(&rows).Error
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].FullName != "सीता शर्मा" || rows[0].FatherName != "राम शर्मा" || rows[0].BirthPlace != "Kathmandu" ||
		rows[0].BirthDate != "2000-01-01" || rows[0].BirthTime != "06:30" {
		t.Errorf("kept: %+v", rows)
	}
}
