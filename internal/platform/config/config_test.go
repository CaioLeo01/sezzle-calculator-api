package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFromUsesProfileAndProcessOverrides(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(".env", "APP_PROFILE=develop\nAPP_PORT=\nDATABASE_URL=\nCORS_ALLOWED_ORIGINS=\nAUTO_MIGRATE=\n")
	write(".env.develop", "APP_PORT=7080\nDATABASE_URL=postgres://dev:dev@localhost:5432/dev?sslmode=disable\nCORS_ALLOWED_ORIGINS=http://localhost:5173, http://localhost:4173\nAUTO_MIGRATE=true\n")
	process := map[string]string{"APP_PORT": "7090"}
	cfg, err := LoadFrom(dir, func(key string) (string, bool) { value, ok := process[key]; return value, ok })
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
	if cfg.Port != 7090 || cfg.Profile != "develop" || cfg.DatabaseURL == "" || !cfg.AutoMigrate {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if len(cfg.CORSAllowedOrigins) != 2 || cfg.CORSAllowedOrigins[1] != "http://localhost:4173" {
		t.Fatalf("CORS origins = %#v", cfg.CORSAllowedOrigins)
	}
}

func TestLoadFromRejectsUnknownOrMissingProfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_PROFILE=unknown\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadFrom(dir, func(string) (string, bool) { return "", false })
	if err == nil || !strings.Contains(err.Error(), "unsupported APP_PROFILE") {
		t.Fatalf("LoadFrom() error = %v, want unsupported profile", err)
	}
}

func TestLoadFromValidatesRequiredValues(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_PROFILE=develop\nAPP_PORT=7070\nDATABASE_URL=postgres://localhost/db?sslmode=disable\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFrom(dir, func(string) (string, bool) { return "", false }); err == nil || !strings.Contains(err.Error(), "profile file") {
		t.Fatalf("missing profile file error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env.develop"), []byte("APP_PORT=0\nDATABASE_URL=not-a-url\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFrom(dir, func(string) (string, bool) { return "", false }); err == nil || !strings.Contains(err.Error(), "APP_PORT") {
		t.Fatalf("invalid port error = %v", err)
	}
}

func TestLoadFromRejectsInvalidDatabaseAndCORS(t *testing.T) {
	dir := t.TempDir()
	base := "APP_PROFILE=develop\nAPP_PORT=7070\n"
	profile := filepath.Join(dir, ".env.develop")
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(base), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(profile, []byte("DATABASE_URL=http://localhost/database\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	lookup := func(string) (string, bool) { return "", false }
	if _, err := LoadFrom(dir, lookup); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("invalid database URL error = %v", err)
	}
	if err := os.WriteFile(profile, []byte("DATABASE_URL=postgres://localhost/db\nCORS_ALLOWED_ORIGINS=http://localhost:5173/app\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFrom(dir, lookup); err == nil || !strings.Contains(err.Error(), "CORS_ALLOWED_ORIGINS") {
		t.Fatalf("invalid CORS origin error = %v", err)
	}
}

func TestLoadFromAllowsProcessToSelectProfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_PROFILE=develop\nDATABASE_URL=postgres://localhost/dev\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env.homol"), []byte("DATABASE_URL=postgres://localhost/homol\nAPP_PORT=8080\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFrom(dir, func(key string) (string, bool) {
		if key == "APP_PROFILE" {
			return "homol", true
		}
		return "", false
	})
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
	if cfg.Profile != "homol" || cfg.Port != 8080 || cfg.DatabaseURL != "postgres://localhost/homol" {
		t.Fatalf("unexpected profile config: %+v", cfg)
	}
}
