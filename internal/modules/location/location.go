// Package location serves Nepal's provinces, districts and local levels.
package location

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// ErrNotFound means there is no place with that id.
var ErrNotFound = errors.New("place not found")

// Location is a province, district or local level, with a point inside it.
type Location struct {
	ID        int     `json:"id"`
	ParentID  *int    `json:"parent_id"`
	Kind      string  `json:"kind"`
	Name      string  `json:"name"`
	NameNE    string  `json:"name_ne" gorm:"column:name_ne"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Service struct{ database *gorm.DB }

func NewService(database *gorm.DB) *Service { return &Service{database} }

// Children lists the places directly under parent, or the provinces when parent is zero.
func (s *Service) Children(ctx context.Context, parent int) ([]Location, error) {
	// Provinces are known by number; everything else is read by name.
	query := s.database.WithContext(ctx)
	if parent == 0 {
		query = query.Where("parent_id IS NULL").Order("id")
	} else {
		query = query.Where("parent_id = ?", parent).Order("name")
	}
	places := []Location{}
	return places, query.Find(&places).Error
}

// All lists every place, parents before their children, for a client that keeps a copy.
func (s *Service) All(ctx context.Context) ([]Location, error) {
	places := []Location{}
	return places, s.database.WithContext(ctx).Order("parent_id NULLS FIRST, id").Find(&places).Error
}

// Path returns the place and those above it, province first.
func (s *Service) Path(ctx context.Context, id int) ([]Location, error) {
	path := []Location{}
	for next := &id; next != nil; {
		var place Location
		err := s.database.WithContext(ctx).First(&place, "id = ?", *next).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		} else if err != nil {
			return nil, err
		}
		path = append([]Location{place}, path...)
		next = place.ParentID
	}
	return path, nil
}
