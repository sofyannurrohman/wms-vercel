package db

import (
	"strings"
	"testing"
)

func TestAppendConnectTimeout_AddsWhenMissing(t *testing.T) {
	dsn := "postgres://user:pass@ep-example.neon.tech/neondb?sslmode=require"
	got := appendConnectTimeout(dsn, 10)
	if !strings.Contains(got, "connect_timeout=10") {
		t.Fatalf("expected connect_timeout=10 in %q", got)
	}
	if !strings.Contains(got, "sslmode=require") {
		t.Fatalf("expected sslmode=require preserved in %q", got)
	}
}

func TestAppendConnectTimeout_PreservesExisting(t *testing.T) {
	dsn := "postgres://user:pass@ep-example.neon.tech/neondb?connect_timeout=5&sslmode=require"
	got := appendConnectTimeout(dsn, 10)
	if !strings.Contains(got, "connect_timeout=5") {
		t.Fatalf("expected existing connect_timeout=5 preserved in %q", got)
	}
	if strings.Contains(got, "connect_timeout=10") {
		t.Fatalf("did not expect connect_timeout=10 to overwrite existing value in %q", got)
	}
}

func TestResolveDSN_FallbackIncludesConnectTimeout(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("POSTGRES_URL", "")
	t.Setenv("DB_HOST", "")

	dsn, isPooled := resolveDSN()
	if isPooled {
		t.Fatalf("expected non-pooled fallback DSN")
	}
	if !strings.Contains(dsn, "connect_timeout=10") {
		t.Fatalf("expected fallback DSN to include connect_timeout=10, got %q", dsn)
	}
}
