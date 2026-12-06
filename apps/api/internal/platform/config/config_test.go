package config

import (
	"os"
	"strings"
	"testing"
)

const testDatabaseURL = "postgres://user:pass@localhost:5432/db?sslmode=disable" //nolint:gosec // fictional test DSN, not a real credential

func TestLoadDefaults(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GK_ENV", "")
	t.Setenv("GK_HTTP_ADDR", "")
	t.Setenv("GK_PUBLIC_URL", "")
	t.Setenv("GK_DATABASE_URL", testDatabaseURL)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Env != "development" {
		t.Errorf("Env = %q, want development", cfg.Env)
	}
	if cfg.HTTPAddr != ":8091" {
		t.Errorf("HTTPAddr = %q, want :8091", cfg.HTTPAddr)
	}
	if cfg.PublicURL != "http://localhost:3020" {
		t.Errorf("PublicURL = %q, want http://localhost:3020", cfg.PublicURL)
	}
	if cfg.DatabaseURL != testDatabaseURL {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, testDatabaseURL)
	}
	if cfg.IsProduction() {
		t.Error("IsProduction() = true, want false for development")
	}
}

func TestLoadRejectsUnknownEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GK_ENV", "salah")
	t.Setenv("GK_DATABASE_URL", testDatabaseURL)

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want error for invalid GK_ENV")
	}
	if !strings.Contains(err.Error(), "GK_ENV") {
		t.Errorf("Load() error = %q, want mention of GK_ENV", err)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GK_ENV", "development")
	t.Setenv("GK_DATABASE_URL", "")
	if err := os.Unsetenv("GK_DATABASE_URL"); err != nil {
		t.Fatalf("Unsetenv() error = %v", err)
	}

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want error for missing GK_DATABASE_URL")
	}
	if !strings.Contains(err.Error(), "GK_DATABASE_URL") {
		t.Errorf("Load() error = %q, want mention of GK_DATABASE_URL", err)
	}
}
