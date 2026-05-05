package config

import "testing"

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
