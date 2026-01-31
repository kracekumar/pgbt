package metrics

import (
	"testing"

	"github.com/kracekumar/pgbt/internal/collector"
	"github.com/kracekumar/pgbt/internal/pgbouncer"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

type snapshotProvider struct {
	snapshot collector.Snapshot
	err      error
}

func (s snapshotProvider) Snapshot() (collector.Snapshot, error) {
	return s.snapshot, s.err
}

func TestCollectsNumericMetrics(t *testing.T) {
	snapshot := collector.Snapshot{
		Tables: map[string]pgbouncer.Table{
			"POOLS": {
				Columns: []string{"database", "cl_active", "cl_waiting"},
				Rows: []pgbouncer.Row{{
					"database":   "db1",
					"cl_active":  "3",
					"cl_waiting": "1",
				}},
			},
		},
	}

	collector := &Collector{Provider: snapshotProvider{snapshot: snapshot}}
	registry := prometheus.NewRegistry()
	registry.MustRegister(collector)

	metrics, err := registry.Gather()
	if err != nil {
		t.Fatalf("gather failed: %v", err)
	}

	if !metricExists(metrics, "pgbouncer_pools_cl_active") {
		t.Fatalf("expected metric pgbouncer_pools_cl_active")
	}
	if !metricExists(metrics, "pgbouncer_pools_cl_waiting") {
		t.Fatalf("expected metric pgbouncer_pools_cl_waiting")
	}
}

func TestCollectsInfoMetric(t *testing.T) {
	snapshot := collector.Snapshot{
		Tables: map[string]pgbouncer.Table{
			"VERSION": {
				Columns: []string{"version"},
				Rows:    []pgbouncer.Row{{"version": "1.22.0"}},
			},
		},
	}

	collector := &Collector{Provider: snapshotProvider{snapshot: snapshot}}
	registry := prometheus.NewRegistry()
	registry.MustRegister(collector)

	metrics, err := registry.Gather()
	if err != nil {
		t.Fatalf("gather failed: %v", err)
	}

	if !metricExists(metrics, "pgbouncer_version_info") {
		t.Fatalf("expected metric pgbouncer_version_info")
	}
}

func TestSanitize(t *testing.T) {
	cases := map[string]string{
		"STATS_TOTALS":   "stats_totals",
		"Active Sockets": "active_sockets",
		"clients":        "clients",
	}

	for input, expected := range cases {
		if got := sanitize(input); got != expected {
			t.Fatalf("sanitize(%q)=%q, want %q", input, got, expected)
		}
	}
}

func TestParseFloat(t *testing.T) {
	if _, ok := parseFloat("abc"); ok {
		t.Fatalf("expected parseFloat to fail on non-numeric input")
	}

	if value, ok := parseFloat("3.14"); !ok || value != 3.14 {
		t.Fatalf("expected parseFloat to parse 3.14, got %v", value)
	}
}

func metricExists(metrics []*dto.MetricFamily, name string) bool {
	for _, metric := range metrics {
		if metric.GetName() == name {
			return true
		}
	}
	return false
}
