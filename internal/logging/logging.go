package logging

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// Setup configures a JSON logger and returns it with an optional closer.
func Setup(path string, level string) (*slog.Logger, io.Closer, error) {
	writer, closer, err := openWriter(path)
	if err != nil {
		return nil, nil, err
	}

	lvl, err := parseLevel(level)
	if err != nil {
		if closer != nil {
			_ = closer.Close()
		}
		return nil, nil, err
	}

	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{Level: lvl})
	logger := slog.New(handler)
	return logger, closer, nil
}

func openWriter(path string) (io.Writer, io.Closer, error) {
	if path == "-" || path == "" {
		return os.Stdout, nil, nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, nil, err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, err
	}

	return file, file, nil
}

func parseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug, nil
	case "info", "":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, errors.New("unknown log level")
	}
}
