// Package migrate applies the Grafikarsa database migrations.
package migrate

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/grafikarsa/grafikarsa/apps/api/db/migrations"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/db"
)

// Up applies all pending goose migrations, then all pending River migrations.
func Up(ctx context.Context, databaseURL string) error {
	pool, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("buka database: %w", err)
	}
	defer pool.Close()

	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = sqlDB.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		return fmt.Errorf("siapkan migrasi goose: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("terapkan migrasi goose: %w", err)
	}

	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("siapkan migrasi River: %w", err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("terapkan migrasi River: %w", err)
	}

	return nil
}
