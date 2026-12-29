// Package database opens PostgreSQL and applies the migrations.
package database

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// migrationLock keeps two starting instances from migrating at once.
const migrationLock = 726_354_001

// Open connects to PostgreSQL. Queries are never logged: their values hold keys and codes.
func Open(ctx context.Context, url string) (*gorm.DB, error) {
	database, err := gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	pool, err := database.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(20)
	pool.SetMaxIdleConns(5)
	// Connections are retired, so that one broken by a restart or a network drop does not linger.
	pool.SetConnMaxLifetime(30 * time.Minute)
	pool.SetConnMaxIdleTime(5 * time.Minute)
	return database, pool.PingContext(ctx)
}

// Migrate applies every .sql file not yet recorded, in name order, in one transaction.
func Migrate(ctx context.Context, database *gorm.DB, files fs.FS) error {
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	return database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("SELECT pg_advisory_xact_lock(?)", migrationLock).Error; err != nil {
			return err
		}
		if err := transaction.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY)").Error; err != nil {
			return err
		}
		for _, name := range names {
			var done int64
			if err := transaction.Raw("SELECT count(*) FROM schema_migrations WHERE name = ?", name).Scan(&done).Error; err != nil {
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
				if err := transaction.Exec(statement).Error; err != nil {
					return fmt.Errorf("%s: %w", name, err)
				}
			}
			if err := transaction.Exec("INSERT INTO schema_migrations (name) VALUES (?)", name).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
