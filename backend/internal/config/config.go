package config

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

const defaultSMTPTimeout = 10 * time.Second

var validAppEnvs = []string{"development", "test", "production"}

type Config struct {
	Addr         string
	AppEnv       string
	PublicOrigin string
	DatabaseURL  string
	AuthPepper   string
	SMTPAddr     string
	SMTPFrom     string
	SMTPUsername string
	SMTPPassword string
	SMTPTimeout  time.Duration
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
		AuthPepper:   getenv("AUTH_PEPPER"),
		SMTPAddr:     getenv("SMTP_ADDR"),
		SMTPFrom:     getenv("SMTP_FROM"),
		SMTPUsername: getenv("SMTP_USERNAME"),
		SMTPPassword: getenv("SMTP_PASSWORD"),
		SMTPTimeout:  defaultSMTPTimeout,
	}
	if rawTimeout := getenv("SMTP_TIMEOUT"); rawTimeout != "" {
		timeout, err := time.ParseDuration(rawTimeout)
		if err != nil || timeout <= 0 {
			return Config{}, fmt.Errorf("invalid SMTP_TIMEOUT: %s", rawTimeout)
		}
		cfg.SMTPTimeout = timeout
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
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if len(cfg.AuthPepper) < 32 {
		return Config{}, fmt.Errorf("AUTH_PEPPER must be at least 32 characters")
	}
	if cfg.AppEnv == "production" && (cfg.SMTPAddr == "" || cfg.SMTPFrom == "") {
		return Config{}, fmt.Errorf("SMTP_ADDR and SMTP_FROM are required in production")
	}
	return cfg, nil
}

func valueOrDefault(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
