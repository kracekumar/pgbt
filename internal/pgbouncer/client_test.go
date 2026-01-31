package pgbouncer

import "testing"

func TestFormatValue(t *testing.T) {
	if got := formatValue(nil); got != "NULL" {
		t.Fatalf("expected NULL, got %q", got)
	}

	if got := formatValue([]byte("abc")); got != "abc" {
		t.Fatalf("expected abc, got %q", got)
	}

	if got := formatValue(42); got != "42" {
		t.Fatalf("expected 42, got %q", got)
	}
}
