package config

import "testing"

const (
	testDatabaseURL = "postgres://user:pass@localhost:5432/test"
	testPepper      = "0123456789abcdef0123456789abcdef"
)

func baseEnv() map[string]string {
	return map[string]string{
		"PUBLIC_ORIGIN": "http://127.0.0.1:5173/",
		"DATABASE_URL":  testDatabaseURL,
		"AUTH_PEPPER":   testPepper,
	}
}

func TestLoadFromAppliesDefaults(t *testing.T) {
	env := baseEnv()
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
	if cfg.SMTPTimeout != defaultSMTPTimeout {
		t.Fatalf("SMTPTimeout = %v", cfg.SMTPTimeout)
	}
}

func TestLoadFromRejectsInvalidSMTPTimeout(t *testing.T) {
	env := baseEnv()
	env["SMTP_TIMEOUT"] = "not-a-duration"
	if _, err := LoadFrom(func(key string) string { return env[key] }); err == nil {
		t.Fatal("LoadFrom() error = nil, want error")
	}
	env["SMTP_TIMEOUT"] = "0s"
	if _, err := LoadFrom(func(key string) string { return env[key] }); err == nil {
		t.Fatal("LoadFrom() zero timeout error = nil")
	}
	env["SMTP_TIMEOUT"] = "3s"
	cfg, err := LoadFrom(func(key string) string { return env[key] })
	if err != nil || cfg.SMTPTimeout.String() != "3s" {
		t.Fatalf("SMTPTimeout = %v, err = %v", cfg.SMTPTimeout, err)
	}
}

func TestLoadFromRejectsInvalidEnv(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "staging"
	if _, err := LoadFrom(func(key string) string { return env[key] }); err == nil {
		t.Fatal("LoadFrom() error = nil, want error")
	}
}

func TestLoadFromRequiresPublicOrigin(t *testing.T) {
	env := baseEnv()
	delete(env, "PUBLIC_ORIGIN")
	if _, err := LoadFrom(func(key string) string { return env[key] }); err == nil {
		t.Fatal("LoadFrom() error = nil, want error")
	}
}

func TestLoadFromRequiresDatabaseAndPepper(t *testing.T) {
	for _, key := range []string{"DATABASE_URL", "AUTH_PEPPER"} {
		env := baseEnv()
		delete(env, key)
		if _, err := LoadFrom(func(name string) string { return env[name] }); err == nil {
			t.Fatalf("missing %s error = nil", key)
		}
	}
	env := baseEnv()
	env["AUTH_PEPPER"] = "short"
	if _, err := LoadFrom(func(name string) string { return env[name] }); err == nil {
		t.Fatal("short pepper error = nil")
	}
}

func TestLoadFromRequiresHTTPSInProduction(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "production"
	env["SMTP_ADDR"] = "smtp.example.com:587"
	env["SMTP_FROM"] = "no-reply@example.com"
	if _, err := LoadFrom(func(key string) string { return env[key] }); err == nil {
		t.Fatal("LoadFrom() error = nil, want error")
	}
	env["PUBLIC_ORIGIN"] = "https://app.example.com"
	if _, err := LoadFrom(func(key string) string { return env[key] }); err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
}
