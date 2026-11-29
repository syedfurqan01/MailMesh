package config

import (
	"os"
	"testing"
)

func TestValidateRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("APP_ENV", "development")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error when DATABASE_URL missing")
	}
}

func TestLoadSuccess(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/mailmesh?sslmode=disable")
	t.Setenv("APP_ENV", "development")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("DEV_API_TOKEN", "dev-token")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HTTPAddr != ":9090" {
		t.Fatalf("addr=%s", cfg.HTTPAddr)
	}
	if cfg.DevAPIToken != "dev-token" {
		t.Fatalf("token mismatch")
	}
}

func TestProductionRequiresEncryptionKey(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("APP_ENV", "production")
	t.Setenv("DEV_API_TOKEN", "")
	t.Setenv("TOKEN_ENCRYPTION_KEY", "")
	_, err := Load()
	if err == nil {
		t.Fatal("expected missing encryption key error")
	}
}

func TestProductionRejectsDevToken(t *testing.T) {
	t.Setenv("TOKEN_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=") // 32 bytes b64

	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("APP_ENV", "production")
	t.Setenv("DEV_API_TOKEN", "should-fail")
	_, err := Load()
	if err == nil {
		t.Fatal("expected production + DEV_API_TOKEN to fail")
	}
}

func TestIsDevelopment(t *testing.T) {
	cfg := &Config{AppEnv: "development"}
	if !cfg.IsDevelopment() {
		t.Fatal("expected development")
	}
	cfg.AppEnv = "production"
	if cfg.IsDevelopment() {
		t.Fatal("expected not development")
	}
}

// Ensure tests do not leak env from parent process into other packages unexpectedly.
func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
