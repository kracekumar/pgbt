# Repository Guidelines

## Project Structure & Module Organization
- This repository currently only contains `AGENTS.md`. Add source under `cmd/pgbt/` for the Cobra-based CLI entry point and `internal/` or `pkg/` for reusable modules.
- Keep Prometheus exporter logic in a dedicated package (for example `internal/exporter/`) and pgbouncer client code in `internal/pgbouncer/`.
- Place documentation in `docs/` and examples in `examples/` as the project grows.

## Build, Test, and Development Commands
- Use default Go tooling:
  - `go build ./...` to compile all packages.
  - `go test ./...` to run all tests.
  - `go vet ./...` for basic static analysis.
- Add any Makefile targets or scripts here when introduced.

## Running the CLI
- CLI framework: Cobra.
- `pgbt` starts the exporter with default options and connects to Prometheus using provided connection details.
- `pgbt -d` runs as a daemon.
- Default log file is `./pgbt.log` (same directory as the binary). Override with `--log /tmp/pgbt.log`.
- Document all flags (pgbouncer DSN, Prometheus endpoint, listen address) once finalized.

## Coding Style & Naming Conventions
- Use Go defaults: `gofmt` formatting and idiomatic naming (CamelCase, no underscores in Go identifiers).
- Keep packages small and focused; avoid cyclic dependencies between `internal/` packages.
- Document exported identifiers and important behaviors with Go doc comments.

## Testing Guidelines
- Use standard Go testing (`go test`) and table-driven tests where appropriate.
- Keep tests close to code (`*_test.go`) and name them by behavior (e.g., `TestExporterScrapeSuccess`).
- Add integration tests for daemon mode and Prometheus scraping behavior when feasible.

## Commit & Pull Request Guidelines
- Use concise, imperative commit messages (e.g., `Add daemon flag`).
- Pull requests should include a short summary, testing notes (`go test ./...`), and any config changes.

## Security & Configuration Tips
- Do not commit credentials; use environment variables or flags for pgbouncer and Prometheus connection details.
- Document required env vars/flags in `docs/config.md` once defined.
