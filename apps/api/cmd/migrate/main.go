// Command migrate manages the Grafikarsa database schema.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/grafikarsa/grafikarsa/apps/api/db/migrations"
	"github.com/grafikarsa/grafikarsa/apps/api/db/seeds"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/config"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/db"
)

const usage = `Pakai: migrate <perintah>

Perintah:
  up            Terapkan semua migrasi goose, lalu migrasi River
  down          Batalkan satu migrasi goose terakhir
  status        Tampilkan status migrasi goose
  seed          Isi data awal (idempoten)
  create <nama> Buat file migrasi goose baru (nama snake_case)`

const migrationsDir = "db/migrations"

var (
	migrationNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
	migrationFilePattern = regexp.MustCompile(`^(\d{5})_.*\.sql$`)
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		//nolint:staticcheck // usage text is a multi-line help block, not an error message
		return errors.New(usage)
	}

	switch args[0] {
	case "create":
		if len(args) != 2 {
			return fmt.Errorf("perintah create butuh satu nama migrasi\n\n%s", usage)
		}
		return create(args[1])
	case "up":
		if len(args) != 1 {
			//nolint:staticcheck // usage text is a multi-line help block, not an error message
			return errors.New(usage)
		}
		return up(ctx)
	case "down":
		if len(args) != 1 {
			//nolint:staticcheck // usage text is a multi-line help block, not an error message
			return errors.New(usage)
		}
		return down(ctx)
	case "status":
		if len(args) != 1 {
			//nolint:staticcheck // usage text is a multi-line help block, not an error message
			return errors.New(usage)
		}
		return status(ctx)
	case "seed":
		if len(args) != 1 {
			//nolint:staticcheck // usage text is a multi-line help block, not an error message
			return errors.New(usage)
		}
		return seed(ctx)
	default:
		return fmt.Errorf("perintah %q tidak dikenal\n\n%s", args[0], usage)
	}
}

func up(ctx context.Context) error {
	pool, provider, err := open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	defer func() { _ = provider.Close() }()

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("terapkan migrasi goose: %w", err)
	}
	if len(results) == 0 {
		fmt.Println("Tidak ada migrasi goose yang perlu diterapkan.")
	} else {
		for _, result := range results {
			fmt.Printf("  goose %s\n", result.Source.Path)
		}
		fmt.Printf("Migrasi goose selesai: %d diterapkan.\n", len(results))
	}

	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("siapkan migrasi River: %w", err)
	}
	riverResult, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("terapkan migrasi River: %w", err)
	}
	if len(riverResult.Versions) == 0 {
		fmt.Println("Tidak ada migrasi River yang perlu diterapkan.")
	} else {
		for _, version := range riverResult.Versions {
			fmt.Printf("  river %d %s\n", version.Version, version.Name)
		}
		fmt.Printf("Migrasi River selesai: %d diterapkan.\n", len(riverResult.Versions))
	}

	return nil
}

func down(ctx context.Context) error {
	pool, provider, err := open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	defer func() { _ = provider.Close() }()

	result, err := provider.Down(ctx)
	if err != nil {
		if errors.Is(err, goose.ErrNoNextVersion) || errors.Is(err, goose.ErrNoCurrentVersion) {
			fmt.Println("Tidak ada migrasi goose untuk dibatalkan.")
			return nil
		}
		return fmt.Errorf("batalkan migrasi goose: %w", err)
	}

	fmt.Printf("Migrasi goose dibatalkan: %s\n", result.Source.Path)
	return nil
}

func status(ctx context.Context) error {
	pool, provider, err := open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	defer func() { _ = provider.Close() }()

	statuses, err := provider.Status(ctx)
	if err != nil {
		return fmt.Errorf("baca status migrasi goose: %w", err)
	}

	applied := 0
	fmt.Println("Status migrasi:")
	for _, s := range statuses {
		if s.State == goose.StateApplied {
			applied++
			fmt.Printf("  [diterapkan] %s (%s)\n", s.Source.Path, s.AppliedAt.Format("2006-01-02 15:04:05"))
			continue
		}
		fmt.Printf("  [menunggu]   %s\n", s.Source.Path)
	}
	fmt.Printf("%d dari %d migrasi diterapkan.\n", applied, len(statuses))

	return nil
}

// seed applies every embedded seed file in file name order. Each file runs in
// its own transaction, so a failing file leaves earlier files applied.
func seed(ctx context.Context) error {
	pool, provider, err := open(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	defer func() { _ = provider.Close() }()

	names, err := fs.Glob(seeds.FS, "*.sql")
	if err != nil {
		return fmt.Errorf("baca file seed: %w", err)
	}
	if len(names) == 0 {
		fmt.Println("Tidak ada file seed.")
		return nil
	}

	for _, name := range names {
		body, err := seeds.FS.ReadFile(name)
		if err != nil {
			return fmt.Errorf("baca file seed %s: %w", name, err)
		}
		if err := applySeedFile(ctx, pool, string(body)); err != nil {
			return fmt.Errorf("seed %s: %w", name, err)
		}
		fmt.Printf("seed %s selesai\n", name)
	}

	fmt.Printf("Seed selesai: %d file.\n", len(names))
	return nil
}

// applySeedFile executes one seed file in a single transaction. pgx uses the
// simple query protocol when no arguments are passed, so a file may contain
// multiple statements.
func applySeedFile(ctx context.Context, pool *pgxpool.Pool, body string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	if _, err := tx.Exec(ctx, body); err != nil {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// open loads the configuration and prepares the pgx pool plus the goose
// provider. The caller owns both returned values.
func open(ctx context.Context) (*pgxpool.Pool, *goose.Provider, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("muat konfigurasi: %w", err)
	}

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("buka database: %w", err)
	}

	sqlDB := stdlib.OpenDBFromPool(pool)
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		_ = sqlDB.Close()
		pool.Close()
		return nil, nil, fmt.Errorf("siapkan migrasi goose: %w", err)
	}

	return pool, provider, nil
}

// create writes a new empty goose migration file with the next version
// number. It does not need a database connection.
func create(name string) error {
	if !migrationNamePattern.MatchString(name) {
		return fmt.Errorf("nama migrasi %q harus snake_case, mis. tambah_kolom_judul", name)
	}

	dir, err := findMigrationsDir()
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("baca direktori migrasi: %w", err)
	}

	var next int64 = 1
	for _, entry := range entries {
		matches := migrationFilePattern.FindStringSubmatch(entry.Name())
		if matches == nil {
			continue
		}
		version, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil {
			return fmt.Errorf("nomor migrasi tidak valid pada %s: %w", entry.Name(), err)
		}
		if version >= next {
			next = version + 1
		}
	}

	filename := fmt.Sprintf("%05d_%s.sql", next, name)
	path := filepath.Join(dir, filename)
	if _, err := os.Stat(path); err == nil { //nolint:gosec // path is built from a validated migration name
		return fmt.Errorf("file migrasi %s sudah ada", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("periksa file migrasi: %w", err)
	}

	content := "-- +goose Up\n\n-- +goose Down\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil { //nolint:gosec // path is built from a validated migration name
		return fmt.Errorf("tulis file migrasi: %w", err)
	}

	fmt.Printf("Dibuat: %s\n", filepath.ToSlash(path))
	return nil
}

// findMigrationsDir supports running the CLI from apps/api (as the Makefile
// does) or from the repository root.
func findMigrationsDir() (string, error) {
	candidates := []string{migrationsDir, filepath.Join("apps", "api", migrationsDir)}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("direktori migrasi %s tidak ditemukan; jalankan dari apps/api atau root repositori", migrationsDir)
}
