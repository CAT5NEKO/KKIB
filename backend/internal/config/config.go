package config

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

var validAppEnvs = []string{"development", "test", "production"}

type Config struct {
	Addr         string
	AppEnv       string
	PublicOrigin string
	DatabaseURL  string
}

func Load() (Config, error) {
	return LoadFrom(os.Getenv)
}

func LoadFrom(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:         valueOrDefault(getenv("API_ADDR"), "127.0.0.1:8080"),
		AppEnv:       valueOrDefault(getenv("APP_ENV"), "development"),
		PublicOrigin: strings.TrimRight(getenv("PUBLIC_ORIGIN"), "/"),
		DatabaseURL:  getenv("DATABASE_URL"),
	}
	if !slices.Contains(validAppEnvs, cfg.AppEnv) {
		return Config{}, fmt.Errorf("invalid APP_ENV: %s", cfg.AppEnv)
	}
	if cfg.PublicOrigin == "" {
		return Config{}, fmt.Errorf("PUBLIC_ORIGIN is required")
	}
	if cfg.AppEnv == "production" && !strings.HasPrefix(cfg.PublicOrigin, "https://") {
		return Config{}, fmt.Errorf("PUBLIC_ORIGIN must use https in production")
	}
	return cfg, nil
}

func valueOrDefault(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
