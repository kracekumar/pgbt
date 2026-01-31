# pgbt

pgbt is a Go CLI exporter that polls PgBouncer SHOW commands and exposes the results as Prometheus metrics.

## Installation
- `go build -o pgbt ./cmd/pgbt` (or `go run ./cmd/pgbt` for a one-off run)

## Usage
- Start with defaults (refresh every 5s, listen on `:9127`, metrics at `/metrics`):
  - `./pgbt`
- Run as a daemon:
  - `./pgbt -d`
- Override the log file:
  - `./pgbt --log /tmp/pgbt.log`

### Flag options
- `--daemon, -d`: run as a background daemon.
- `--log`: log file path (default: `pgbt.log` next to the binary).
- `--log-level`: `debug`, `info`, `warn`, `error`.
- `--pgbouncer-dsn`: full PgBouncer DSN (overrides individual connection flags).
- `--pgbouncer-host`: PgBouncer host (default `127.0.0.1`).
- `--pgbouncer-port`: PgBouncer port (default `6432`).
- `--pgbouncer-user`: PgBouncer user (default `pgbouncer`).
- `--pgbouncer-password`: PgBouncer password.
- `--pgbouncer-database`: PgBouncer admin database (default `pgbouncer`).
- `--pgbouncer-sslmode`: PgBouncer sslmode (default `disable`).
- `--listen`: metrics listen address (default `:9127`).
- `--metrics-path`: metrics path (default `/metrics`).
- `--refresh`: refresh interval in seconds (minimum 5).
- `--version`: print version and exit.

## Running Sample Metrics
This repo includes a standalone metrics server for testing Prometheus scraping without PgBouncer.

- Start the sample metrics server:
  - `go run ./sample_metrics.go --listen :9001`
- View metrics in a browser:
  - `http://localhost:9001/metrics`

## Local Development
- Run tests:
  - `go test ./...`
- Format code:
  - `gofmt -w $(rg --files -g '*.go')`

## License
MIT. See `LICENSE`.
