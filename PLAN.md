# Implementation Plan

1) Define configuration, flags, logging, and daemon behavior.
2) Implement PgBouncer client, SHOW command runner, and parsing into metric-friendly snapshots.
3) Wire the Cobra CLI, refresh loop, Prometheus HTTP server, and shutdown handling.
4) Add unit tests with mocks for parsing, refresh minimum, and collector error handling.
