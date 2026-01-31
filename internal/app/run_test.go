package app

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/kracekumar/pgbt/internal/config"
)

func TestEnforceRefresh(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if got := enforceRefresh(1*time.Second, logger); got != config.MinRefresh {
		t.Fatalf("expected min refresh %v, got %v", config.MinRefresh, got)
	}

	if got := enforceRefresh(10*time.Second, logger); got != 10*time.Second {
		t.Fatalf("expected 10s refresh, got %v", got)
	}
}
