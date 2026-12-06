// Package config loads the API runtime configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config holds the API configuration for the current process.
type Config struct {
	Env         string `env:"GK_ENV" envDefault:"development"`
	HTTPAddr    string `env:"GK_HTTP_ADDR" envDefault:":8091"`
	PublicURL   string `env:"GK_PUBLIC_URL" envDefault:"http://localhost:3020"`
	DatabaseURL string `env:"GK_DATABASE_URL,required"`
}

// Load reads .env files when present and parses the environment into a Config.
// Variables that are already set in the environment always take precedence.
func Load() (Config, error) {
	if err := loadDotEnv(); err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// IsProduction reports whether the API runs with production settings.
func (c Config) IsProduction() bool {
	return c.Env == "production"
}

func (c Config) validate() error {
	switch c.Env {
	case "development", "test", "production":
		return nil
	default:
		return fmt.Errorf("invalid GK_ENV %q: must be development, test, or production", c.Env)
	}
}

// loadDotEnv loads .env from the working directory and from the repository
// root (../../.env when the process runs from apps/api). godotenv.Load never
// overrides variables that are already set.
func loadDotEnv() error {
	for _, path := range []string{".env", filepath.Join("..", "..", ".env")} {
		err := godotenv.Load(path)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			continue
		}
		return fmt.Errorf("load %s: %w", path, err)
	}

	return nil
}
