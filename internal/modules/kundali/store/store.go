// Package store keeps birth chart requests in PostgreSQL.
package store

import (
	"context"
	"time"

	"gorm.io/gorm"

	"nepali-panchanga-be/internal/modules/kundali"
)

type Store struct{ database *gorm.DB }

func New(database *gorm.DB) *Store { return &Store{database} }

func (store *Store) Record(ctx context.Context, request kundali.Request) error {
	return store.database.WithContext(ctx).Exec(`INSERT INTO kundali_requests
		(full_name, father_name, birth_place, birth_date, birth_time, latitude, longitude, timezone)
		VALUES (?,?,?,?,?,?,?,?)`,
		request.FullName, request.FatherName, request.BirthPlace, request.BirthDate.Format(time.DateOnly),
		request.BirthTime, request.Latitude, request.Longitude, request.Timezone).Error
}
