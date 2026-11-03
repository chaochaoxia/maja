package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsPortAndMySQLDSNFromEnv(t *testing.T) {
	t.Setenv("PORT", ":9090")
	t.Setenv("MAJA_MYSQL_DSN", "root:123456@tcp(127.0.0.1:3306)/maja?charset=utf8mb4&parseTime=True&loc=Local")

	cfg := Load()

	if cfg.Port != ":9090" {
		t.Fatalf("expected port :9090, got %s", cfg.Port)
	}
    if cfg.MySQLDSN == "" {
        t.Fatal("expected non-empty mysql dsn")
    }
}

func TestLoadReadsDotEnvWhenProcessEnvIsEmpty(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("MAJA_MYSQL_DSN", "")
	dir := t.TempDir()
	content := "PORT=:7070\nMAJA_MYSQL_DSN=file-dsn\n# comment\nexport IGNORED\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	cfg := Load()
	if cfg.Port != ":7070" {
		t.Fatalf("expected port from .env, got %s", cfg.Port)
	}
	if cfg.MySQLDSN != "file-dsn" {
		t.Fatalf("expected dsn from .env, got %s", cfg.MySQLDSN)
	}
}
