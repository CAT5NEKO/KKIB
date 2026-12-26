package config

import "testing"

func TestLoadFromAppliesDefaults(t *testing.T) {
	env := map[string]string{
		"PUBLIC_ORIGIN": "http://127.0.0.1:5173/",
	}
	cfg, err := LoadFrom(func(key string) string { return env[key] })
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
	if cfg.Addr != "127.0.0.1:8080" {
		t.Fatalf("Addr = %q", cfg.Addr)
	}
	if cfg.AppEnv != "development" {
		t.Fatalf("AppEnv = %q", cfg.AppEnv)
	}
	if cfg.PublicOrigin != "http://127.0.0.1:5173" {
		t.Fatalf("PublicOrigin = %q", cfg.PublicOrigin)
	}
}

func TestLoadFromRejectsInvalidEnv(t *testing.T) {
	env := map[string]string{
		"APP_ENV":       "staging",
		"PUBLIC_ORIGIN": "https://app.example.com",
	}
	if _, err := LoadFrom(func(key string) string { return env[key] }); err == nil {
		t.Fatal("LoadFrom() error = nil, want error")
	}
}

func TestLoadFromRequiresPublicOrigin(t *testing.T) {
	if _, err := LoadFrom(func(string) string { return "" }); err == nil {
		t.Fatal("LoadFrom() error = nil, want error")
	}
}

func TestLoadFromRequiresHTTPSInProduction(t *testing.T) {
	env := map[string]string{
		"APP_ENV":       "production",
		"PUBLIC_ORIGIN": "http://app.example.com",
	}
	if _, err := LoadFrom(func(key string) string { return env[key] }); err == nil {
		t.Fatal("LoadFrom() error = nil, want error")
	}
}
