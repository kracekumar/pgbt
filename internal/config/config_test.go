package config

import "testing"

func TestBuildDSNUsesOverride(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PgbouncerDSN = "postgres://user:pass@localhost:6432/pgbouncer"

	if got := cfg.BuildDSN(); got != cfg.PgbouncerDSN {
		t.Fatalf("expected DSN override, got %q", got)
	}
}

func TestBuildDSNFromFields(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PgbouncerUser = "user"
	cfg.PgbouncerPassword = "pass"
	cfg.PgbouncerHost = "localhost"
	cfg.PgbouncerPort = 6432
	cfg.PgbouncerDatabase = "pgbouncer"
	cfg.PgbouncerSSLMode = "disable"

	expected := "postgres://user:pass@localhost:6432/pgbouncer?sslmode=disable"
	if got := cfg.BuildDSN(); got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}
