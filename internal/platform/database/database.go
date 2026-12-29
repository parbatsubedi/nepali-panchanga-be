// Package database opens PostgreSQL and applies the migrations.
package database

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// migrationLock keeps two starting instances from migrating at once.
const migrationLock = 726_354_001

// Open connects to PostgreSQL. Queries are never logged: their values hold keys and codes.
func Open(ctx context.Context, url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(20)
	pool.SetMaxIdleConns(5)
	return db, pool.PingContext(ctx)
}

// Migrate applies every .sql file not yet recorded, in name order, in one transaction.
func Migrate(ctx context.Context, db *gorm.DB, files fs.FS) error {
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", migrationLock).Error; err != nil {
			return err
		}
		if err := tx.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY)").Error; err != nil {
			return err
		}
		for _, name := range names {
			var done int64
			if err := tx.Raw("SELECT count(*) FROM schema_migrations WHERE name = ?", name).Scan(&done).Error; err != nil {
				return err
			}
			if done > 0 {
				continue
			}
			body, err := fs.ReadFile(files, name)
			if err != nil {
				return err
			}
			// One statement at a time; migrations hold no functions or quoted semicolons.
			for _, statement := range strings.Split(string(body), ";\n") {
				if strings.TrimSpace(statement) == "" {
					continue
				}
				if err := tx.Exec(statement).Error; err != nil {
					return fmt.Errorf("%s: %w", name, err)
				}
			}
			if err := tx.Exec("INSERT INTO schema_migrations (name) VALUES (?)", name).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
