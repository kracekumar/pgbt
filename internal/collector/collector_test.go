package collector

import (
	"context"
	"errors"
	"testing"

	"github.com/kracekumar/pgbt/internal/pgbouncer"
)

type mockClient struct {
	results map[string]pgbouncer.Table
	errs    map[string]error
}

func (m mockClient) Show(_ context.Context, command string) (pgbouncer.Table, error) {
	if err, ok := m.errs[command]; ok {
		return pgbouncer.Table{}, err
	}
	if table, ok := m.results[command]; ok {
		return table, nil
	}
	return pgbouncer.Table{}, nil
}

func (m mockClient) Close() error {
	return nil
}

func TestSnapshotStore(t *testing.T) {
	store := &SnapshotStore{}
	if _, err := store.Snapshot(); !errors.Is(err, ErrNoSnapshot) {
		t.Fatalf("expected ErrNoSnapshot, got %v", err)
	}

	snapshot := Snapshot{Tables: map[string]pgbouncer.Table{"STATS": {Columns: []string{"total"}}}}
	store.Update(snapshot)

	got, err := store.Snapshot()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Tables) != 1 {
		t.Fatalf("expected 1 table, got %d", len(got.Tables))
	}
}

func TestRunnerCollectsTables(t *testing.T) {
	client := mockClient{
		results: map[string]pgbouncer.Table{
			"STATS": {Columns: []string{"total"}, Rows: []pgbouncer.Row{{"total": "1"}}},
			"POOLS": {Columns: []string{"database"}, Rows: []pgbouncer.Row{{"database": "db"}}},
		},
		errs: map[string]error{"CLIENTS": errors.New("boom")},
	}

	runner := &Runner{
		Client:   client,
		Commands: []string{"STATS", "POOLS", "CLIENTS"},
	}

	snapshot := runner.Collect(context.Background())
	if len(snapshot.Tables) != 2 {
		t.Fatalf("expected 2 tables, got %d", len(snapshot.Tables))
	}
	if len(snapshot.Errors) != 1 {
		t.Fatalf("expected 1 error, got %d", len(snapshot.Errors))
	}
}

type pingClient struct {
	mockClient
	pingErr error
}

func (p *pingClient) Ping(_ context.Context) error {
	return p.pingErr
}

func TestRunnerPingFailureSkipsCommands(t *testing.T) {
	originalDelay := fatalRetryDelay
	fatalRetryDelay = 0
	t.Cleanup(func() {
		fatalRetryDelay = originalDelay
	})

	client := &pingClient{pingErr: errors.New("FATAL: not allowed")}
	runner := &Runner{
		Client:   client,
		Commands: []string{"STATS"},
	}

	snapshot := runner.Collect(context.Background())
	if len(snapshot.Tables) != 0 {
		t.Fatalf("expected no tables on ping failure")
	}
	if len(snapshot.Errors) != 1 {
		t.Fatalf("expected 1 error on ping failure, got %d", len(snapshot.Errors))
	}
}
