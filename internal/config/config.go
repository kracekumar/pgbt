package config

import (
	"fmt"
	"path/filepath"
	"time"
)

const (
	DefaultListenAddr  = ":9127"
	DefaultMetricsPath = "/metrics"
	DefaultRefresh     = 5 * time.Second
	MinRefresh         = 5 * time.Second
	DefaultLogFileName = "pgbt.log"
)

// Config holds CLI and runtime configuration for pgbt.
type Config struct {
	PgbouncerDSN      string
	PgbouncerHost     string
	PgbouncerPort     int
	PgbouncerUser     string
	PgbouncerPassword string
	PgbouncerDatabase string
	PgbouncerSSLMode  string

	ListenAddr  string
	MetricsPath string
	Refresh     time.Duration
	Daemon      bool

	LogPath  string
	LogLevel string
}

// DefaultConfig returns configuration defaults for pgbt.
func DefaultConfig() Config {
	return Config{
		PgbouncerHost:     "localhost",
		PgbouncerPort:     6432,
		PgbouncerUser:     "",
		PgbouncerPassword: "",
		PgbouncerDatabase: "pgbouncer",
		PgbouncerSSLMode:  "disable",
		ListenAddr:        DefaultListenAddr,
		MetricsPath:       DefaultMetricsPath,
		Refresh:           DefaultRefresh,
		Daemon:            false,
		LogPath:           "",
		LogLevel:          "info",
	}
}

// BuildDSN builds the PgBouncer DSN from explicit fields unless a full DSN was provided.
func (c Config) BuildDSN() string {
	if c.PgbouncerDSN != "" {
		return c.PgbouncerDSN
	}

	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.PgbouncerUser,
		c.PgbouncerPassword,
		c.PgbouncerHost,
		c.PgbouncerPort,
		c.PgbouncerDatabase,
		c.PgbouncerSSLMode,
	)
}

// DefaultLogPath returns the default log file path next to the executable.
func DefaultLogPath(execPath string) string {
	dir := filepath.Dir(execPath)
	return filepath.Join(dir, DefaultLogFileName)
}
