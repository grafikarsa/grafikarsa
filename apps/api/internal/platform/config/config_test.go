package config

import (
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GK_ENV", "")
	t.Setenv("GK_HTTP_ADDR", "")
	t.Setenv("GK_PUBLIC_URL", "")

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
	if cfg.IsProduction() {
		t.Error("IsProduction() = true, want false for development")
	}
}

func TestLoadRejectsUnknownEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GK_ENV", "salah")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want error for invalid GK_ENV")
	}
	if !strings.Contains(err.Error(), "GK_ENV") {
		t.Errorf("Load() error = %q, want mention of GK_ENV", err)
	}
}
