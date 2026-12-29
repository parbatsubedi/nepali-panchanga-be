// Package location_test needs a PostgreSQL that it may wipe (make test-db).
package location_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"nepali-panchanga-be/internal/modules/location"
	"nepali-panchanga-be/internal/platform/database"
	"nepali-panchanga-be/migrations"
)

func TestLocations(t *testing.T) {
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
	service := location.NewService(connection)

	all, err := service.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, place := range all {
		counts[place.Kind]++
		if place.Name == "" || place.NameNE == "" || place.Latitude < 26 || place.Latitude > 31 || place.Longitude < 80 || place.Longitude > 89 {
			t.Errorf("bad row: %+v", place)
		}
	}
	for kind, want := range map[string]int{"province": 7, "district": 77, "metropolitan": 6, "sub_metropolitan": 11, "municipality": 276, "rural_municipality": 460} {
		if counts[kind] != want {
			t.Errorf("%s: %d, want %d", kind, counts[kind], want)
		}
	}

	provinces, err := service.Children(ctx, 0)
	if err != nil || len(provinces) != 7 || provinces[0].Name != "Koshi" {
		t.Fatalf("provinces: %v %+v", err, provinces)
	}
	path, err := service.Path(ctx, 30608)
	if err != nil || len(path) != 3 || path[0].Name != "Bagmati" || path[1].Name != "Kathmandu" {
		t.Errorf("path: %v %+v", err, path)
	}
	if _, err := service.Path(ctx, 9); !errors.Is(err, location.ErrNotFound) {
		t.Errorf("unknown place: %v", err)
	}
}
