package metrics

import (
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"github.com/kracekumar/pgbt/internal/collector"
	"github.com/kracekumar/pgbt/internal/pgbouncer"
	"github.com/prometheus/client_golang/prometheus"
)

// SnapshotProvider exposes the latest snapshot for metric collection.
type SnapshotProvider interface {
	Snapshot() (collector.Snapshot, error)
}

// Collector turns PgBouncer SHOW snapshots into Prometheus metrics.
type Collector struct {
	Provider SnapshotProvider
	Logger   *slog.Logger
}

func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	prometheus.DescribeByCollect(c, ch)
}

func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	snapshot, err := c.Provider.Snapshot()
	if err != nil {
		if c.Logger != nil {
			c.Logger.Warn("no snapshot available", "error", err)
		}
		return
	}

	for command, table := range snapshot.Tables {
		sendTableMetrics(ch, command, table, c.Logger)
	}
}

func sendTableMetrics(ch chan<- prometheus.Metric, command string, table pgbouncer.Table, logger *slog.Logger) {
	if len(table.Columns) == 0 {
		return
	}

	for idx, row := range table.Rows {
		labels := nonNumericLabels(table.Columns, row)
		if len(labels) == 0 {
			labels = map[string]string{"row": strconv.Itoa(idx)}
		}

		sent := false
		for _, column := range table.Columns {
			value, ok := parseFloat(row[column])
			if !ok {
				continue
			}

			metricName := buildMetricName(command, column)
			help := "PgBouncer SHOW " + strings.ToUpper(command) + " " + column
			desc := prometheus.NewDesc(metricName, help, labelNames(labels), nil)
			metric, err := prometheus.NewConstMetric(desc, prometheus.GaugeValue, value, labelValues(labels)...)
			if err != nil {
				if logger != nil {
					logger.Warn("failed to build metric", "command", command, "column", column, "error", err)
				}
				continue
			}
			sent = true
			ch <- metric
		}

		if !sent {
			infoMetric(ch, command, row, logger)
		}
	}
}

func infoMetric(ch chan<- prometheus.Metric, command string, row pgbouncer.Row, logger *slog.Logger) {
	metricName := buildMetricName(command, "info")
	help := "PgBouncer SHOW " + strings.ToUpper(command) + " info"
	desc := prometheus.NewDesc(metricName, help, labelNames(row), nil)
	metric, err := prometheus.NewConstMetric(desc, prometheus.GaugeValue, 1, labelValues(row)...)
	if err != nil {
		if logger != nil {
			logger.Warn("failed to build info metric", "command", command, "error", err)
		}
		return
	}

	ch <- metric
}

func nonNumericLabels(columns []string, row pgbouncer.Row) map[string]string {
	labels := make(map[string]string)
	for _, column := range columns {
		if _, ok := parseFloat(row[column]); ok {
			continue
		}
		labels[column] = row[column]
	}
	return labels
}

func buildMetricName(command, column string) string {
	return "pgbouncer_" + sanitize(command) + "_" + sanitize(column)
}

func sanitize(value string) string {
	value = strings.ToLower(value)
	var builder strings.Builder
	builder.Grow(len(value))

	underscore := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			underscore = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			underscore = false
		default:
			if !underscore {
				builder.WriteRune('_')
				underscore = true
			}
		}
	}

	return strings.Trim(builder.String(), "_")
}

func parseFloat(value string) (float64, bool) {
	if value == "" {
		return 0, false
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, false
	}

	return parsed, true
}

func labelNames(labels map[string]string) []string {
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func labelValues(labels map[string]string) []string {
	values := make([]string, 0, len(labels))
	for _, key := range labelNames(labels) {
		values = append(values, labels[key])
	}
	return values
}
