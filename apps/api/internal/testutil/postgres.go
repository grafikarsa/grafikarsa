// Package testutil provides helpers for integration tests that run against a
// real PostgreSQL and RustFS.
//
// The helpers are only meant to be used from _test.go files.
package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/db"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/platform/migrate"
	"github.com/grafikarsa/grafikarsa/apps/api/internal/store"
)

const (
	// TestDatabaseURLEnv points the helpers at an existing PostgreSQL server
	// instead of starting a container.
	TestDatabaseURLEnv = "GK_TEST_DATABASE_URL"

	postgresImage    = "postgres:18.4-alpine"
	templateDatabase = "template_gk"
	postgresUser     = "gk"
	postgresPassword = "gk"

	setupTimeout  = 5 * time.Minute
	dockerTimeout = 15 * time.Second
)

var errDockerUnavailable = errors.New("docker tidak tersedia")

var (
	postgresOnce sync.Once
	postgresEnv  *postgresEnvironment
	postgresErr  error
)

// postgresEnvironment is the shared state of the process-wide PostgreSQL
// server: an admin pool connected to the postgres database and the name of the
// fully migrated template database.
type postgresEnvironment struct {
	adminURL     string
	adminPool    *pgxpool.Pool
	templateName string
}

// NewDB returns a store backed by a fresh database with all goose and River migrations applied.
func NewDB(t testing.TB) (*store.Store, *pgxpool.Pool) {
	t.Helper()

	postgresOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), setupTimeout)
		defer cancel()
		postgresEnv, postgresErr = setupPostgres(ctx)
	})
	if errors.Is(postgresErr, errDockerUnavailable) {
		skipOrFailDocker(t)
	}
	if postgresErr != nil {
		t.Fatalf("siapkan database test: %v", postgresErr)
	}

	env := postgresEnv
	name := randomName("t_")
	if _, err := env.adminPool.Exec(t.Context(), createDatabaseSQL(name, env.templateName)); err != nil {
		t.Fatalf("buat database test %s: %v", name, err)
	}

	databaseURL, err := databaseURL(env.adminURL, name)
	if err != nil {
		env.drop(t, name)
		t.Fatalf("susun URL database test %s: %v", name, err)
	}

	pool, err := db.NewPool(t.Context(), databaseURL)
	if err != nil {
		env.drop(t, name)
		t.Fatalf("buka database test %s: %v", name, err)
	}

	t.Cleanup(func() {
		pool.Close()
		env.drop(t, name)
	})

	return store.NewStore(pool), pool
}

// setupPostgres starts (or reuses) a PostgreSQL server and prepares a template
// database with all migrations applied.
func setupPostgres(ctx context.Context) (*postgresEnvironment, error) {
	if rawURL := os.Getenv(TestDatabaseURLEnv); rawURL != "" {
		adminURL, err := databaseURL(rawURL, "postgres")
		if err != nil {
			return nil, fmt.Errorf("baca %s: %w", TestDatabaseURLEnv, err)
		}
		// A unique template name keeps parallel test binaries from dropping
		// each other's template on a shared server.
		return newPostgresEnvironment(ctx, adminURL, randomName(templateDatabase+"_"))
	}

	if !dockerAvailable(ctx) {
		return nil, errDockerUnavailable
	}

	container, err := tcpostgres.Run(ctx, postgresImage,
		tcpostgres.WithDatabase(templateDatabase),
		tcpostgres.WithUsername(postgresUser),
		tcpostgres.WithPassword(postgresPassword),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, fmt.Errorf("jalankan container PostgreSQL: %w", err)
	}

	connectionString, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("baca connection string PostgreSQL: %w", err)
	}

	adminURL, err := databaseURL(connectionString, "postgres")
	if err != nil {
		return nil, fmt.Errorf("susun URL admin PostgreSQL: %w", err)
	}

	return newPostgresEnvironment(ctx, adminURL, templateDatabase)
}

// newPostgresEnvironment creates a fresh template database, applies every
// migration to it, and returns a connection to the server's admin database.
func newPostgresEnvironment(ctx context.Context, adminURL, templateName string) (*postgresEnvironment, error) {
	adminPool, err := db.NewPool(ctx, adminURL)
	if err != nil {
		return nil, fmt.Errorf("buka database admin: %w", err)
	}

	env := &postgresEnvironment{
		adminURL:     adminURL,
		adminPool:    adminPool,
		templateName: templateName,
	}

	if err := env.resetTemplate(ctx); err != nil {
		adminPool.Close()
		return nil, err
	}

	return env, nil
}

// resetTemplate drops any leftover template database, recreates it, and runs
// all migrations against it.
func (e *postgresEnvironment) resetTemplate(ctx context.Context) error {
	if _, err := e.adminPool.Exec(ctx, dropDatabaseSQL(e.templateName)); err != nil {
		return fmt.Errorf("hapus template database %s: %w", e.templateName, err)
	}
	if _, err := e.adminPool.Exec(ctx, createDatabaseSQL(e.templateName, "")); err != nil {
		return fmt.Errorf("buat template database %s: %w", e.templateName, err)
	}

	templateURL, err := databaseURL(e.adminURL, e.templateName)
	if err != nil {
		return fmt.Errorf("susun URL template database: %w", err)
	}
	if err := migrate.Up(ctx, templateURL); err != nil {
		return fmt.Errorf("terapkan migrasi pada template database: %w", err)
	}

	return nil
}

// drop removes a per-test database. Tests already finished, so failures are
// only reported without stopping the cleanup of other tests.
func (e *postgresEnvironment) drop(t testing.TB, name string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 30*time.Second)
	defer cancel()

	if _, err := e.adminPool.Exec(ctx, dropDatabaseSQL(name)); err != nil {
		t.Errorf("hapus database test %s: %v", name, err)
	}
}

// dockerAvailable reports whether a container runtime is reachable.
func dockerAvailable(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, dockerTimeout)
	defer cancel()

	provider, err := testcontainers.NewDockerProvider()
	if err != nil {
		return false
	}
	// Health closes the provider, also when the check fails.
	return provider.Health(ctx) == nil
}

// skipOrFailDocker skips integration tests locally when no container runtime
// is available, but fails in CI where integration tests must not be skipped.
func skipOrFailDocker(t testing.TB) {
	t.Helper()

	if os.Getenv("CI") == "true" {
		t.Fatal("docker tidak tersedia: test integrasi wajib berjalan di CI")
	}
	t.Skip("docker tidak tersedia: test integrasi dilewati")
}

func createDatabaseSQL(name, template string) string {
	statement := "CREATE DATABASE " + pgx.Identifier{name}.Sanitize()
	if template != "" {
		statement += " TEMPLATE " + pgx.Identifier{template}.Sanitize()
	}
	return statement
}

func dropDatabaseSQL(name string) string {
	return "DROP DATABASE IF EXISTS " + pgx.Identifier{name}.Sanitize() + " WITH (FORCE)"
}

// databaseURL returns rawURL with its database name replaced by database.
func databaseURL(rawURL, database string) (string, error) {
	if parsed, err := url.Parse(rawURL); err == nil && parsed.Scheme != "" {
		parsed.Path = "/" + database
		parsed.RawPath = ""
		return parsed.String(), nil
	}

	cfg, err := pgxpool.ParseConfig(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse database URL: %w", err)
	}

	parsed := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.ConnConfig.User, cfg.ConnConfig.Password),
		Host:   net.JoinHostPort(cfg.ConnConfig.Host, strconv.Itoa(int(cfg.ConnConfig.Port))),
		Path:   "/" + database,
	}
	if cfg.ConnConfig.TLSConfig == nil {
		parsed.RawQuery = url.Values{"sslmode": {"disable"}}.Encode()
	}
	return parsed.String(), nil
}

// randomName returns prefix followed by a random hex suffix, suitable for an
// unquoted PostgreSQL identifier.
func randomName(prefix string) string {
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		panic("testutil: baca angka acak: " + err.Error())
	}
	return prefix + hex.EncodeToString(suffix[:])
}
