package collector

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/kracekumar/pgbt/internal/pgbouncer"
)

const fatalRetryAttempts = 5

var fatalRetryDelay = 1 * time.Second

// ErrNoSnapshot indicates no data has been collected yet.
var ErrNoSnapshot = errors.New("no snapshot")

// Snapshot captures the latest SHOW data and collection errors.
type Snapshot struct {
	CollectedAt time.Time
	Tables      map[string]pgbouncer.Table
	Errors      map[string]error
}

// SnapshotStore stores the latest snapshot safely across goroutines.
type SnapshotStore struct {
	mu       sync.RWMutex
	snapshot Snapshot
	ready    bool
}

// Update replaces the stored snapshot.
func (s *SnapshotStore) Update(snapshot Snapshot) {
	s.mu.Lock()
	s.snapshot = snapshot
	s.ready = true
	s.mu.Unlock()
}

// Snapshot returns the last stored snapshot.
func (s *SnapshotStore) Snapshot() (Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.ready {
		return Snapshot{}, ErrNoSnapshot
	}

	return s.snapshot, nil
}

// Runner periodically collects PgBouncer SHOW data.
type Runner struct {
	Client   pgbouncer.Client
	Commands []string
	Logger   *slog.Logger
	Store    *SnapshotStore
}

// Collect runs all SHOW commands once and returns a snapshot.
func (r *Runner) Collect(ctx context.Context) Snapshot {
	if err := r.pingWithRetry(ctx); err != nil {
		return Snapshot{
			CollectedAt: time.Now().UTC(),
			Tables:      map[string]pgbouncer.Table{},
			Errors:      map[string]error{"CONNECT": err},
		}
	}

	results := make(map[string]pgbouncer.Table, len(r.Commands))
	errorsByCommand := make(map[string]error)

	for _, command := range r.Commands {
		table, err := r.Client.Show(ctx, command)
		if err != nil {
			errorsByCommand[command] = err
			if r.Logger != nil {
				r.Logger.Warn("show command failed", "command", command, "error", err)
			}
			continue
		}
		results[command] = table
	}

	return Snapshot{
		CollectedAt: time.Now().UTC(),
		Tables:      results,
		Errors:      errorsByCommand,
	}
}

// Run continuously collects snapshots at the given refresh interval.
func (r *Runner) Run(ctx context.Context, refresh time.Duration) {
	r.collectAndStore(ctx)

	ticker := time.NewTicker(refresh)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.collectAndStore(ctx)
		}
	}
}

func (r *Runner) collectAndStore(ctx context.Context) {
	snapshot := r.Collect(ctx)
	r.Store.Update(snapshot)
	if r.Logger != nil {
		r.Logger.Info("snapshot collected",
			"tables", len(snapshot.Tables),
			"errors", len(snapshot.Errors),
			"timestamp", snapshot.CollectedAt,
		)
	}
}

type pinger interface {
	Ping(ctx context.Context) error
}

func (r *Runner) pingWithRetry(ctx context.Context) error {
	pingClient, ok := r.Client.(pinger)
	if !ok {
		return nil
	}

	var lastErr error
	for attempt := 1; attempt <= fatalRetryAttempts; attempt++ {
		if err := pingClient.Ping(ctx); err != nil {
			lastErr = err
			if !isFatalNotAllowed(err) {
				return r.logPingFailure(err, attempt, false)
			}
			if attempt < fatalRetryAttempts {
				if r.Logger != nil {
					r.Logger.Warn("pgbouncer connection failed; retrying",
						"error", err,
						"attempt", attempt,
						"max_attempts", fatalRetryAttempts,
						"hint", connectionHint(err),
					)
				}
				if !sleepWithContext(ctx, fatalRetryDelay) {
					return ctx.Err()
				}
				continue
			}
			return r.logPingFailure(err, attempt, true)
		}
		return nil
	}

	return lastErr
}

func connectionHint(err error) string {
	if err == nil {
		return ""
	}
	if strings.Contains(err.Error(), "not allowed") {
		return "ensure the user is listed in PgBouncer admin_users or stats_users and connects to the admin database"
	}
	return ""
}

func isFatalNotAllowed(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "FATAL") && strings.Contains(msg, "not allowed")
}

func (r *Runner) logPingFailure(err error, attempt int, gaveUp bool) error {
	if r.Logger == nil {
		return err
	}
	if gaveUp {
		r.Logger.Error("giving up on pgbouncer connection",
			"error", err,
			"attempts", attempt,
			"reason", err.Error(),
			"hint", connectionHint(err),
		)
		return err
	}
	r.Logger.Warn("pgbouncer connection failed",
		"error", err,
		"attempt", attempt,
		"hint", connectionHint(err),
	)
	return err
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
