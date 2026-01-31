package app

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kracekumar/pgbt/internal/collector"
	"github.com/kracekumar/pgbt/internal/config"
	"github.com/kracekumar/pgbt/internal/metrics"
	"github.com/kracekumar/pgbt/internal/pgbouncer"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Run starts the PgBouncer collector, metrics endpoint, and shutdown handlers.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	refresh := enforceRefresh(cfg.Refresh, logger)

	client, err := pgbouncer.NewPgxClient(ctx, pgbouncer.Config{DSN: cfg.BuildDSN()})
	if err != nil {
		return err
	}
	defer func() {
		_ = client.Close()
	}()

	store := &collector.SnapshotStore{}
	runner := &collector.Runner{
		Client:   client,
		Commands: pgbouncer.ShowCommands,
		Logger:   logger,
		Store:    store,
	}

	metricCollector := &metrics.Collector{Provider: store, Logger: logger}
	registry := prometheus.NewRegistry()
	registry.MustRegister(metricCollector)

	ctx, stop := signalContext(ctx, logger)
	defer stop()

	go runner.Run(ctx, refresh)
	watchStdin(ctx, logger, stop)

	mux := http.NewServeMux()
	mux.Handle(cfg.MetricsPath, promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

	srv := http.Server{
		Addr:    cfg.ListenAddr,
		Handler: mux,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	logger.Info("pgbt started",
		"listen", cfg.ListenAddr,
		"metrics_path", cfg.MetricsPath,
		"refresh_seconds", refresh.Seconds(),
	)

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	logger.Info("pgbt stopped")
	return nil
}

func enforceRefresh(refresh time.Duration, logger *slog.Logger) time.Duration {
	if refresh < config.MinRefresh {
		if logger != nil {
			logger.Warn("refresh below minimum", "requested", refresh.Seconds(), "minimum", config.MinRefresh.Seconds())
		}
		return config.MinRefresh
	}
	return refresh
}

func signalContext(ctx context.Context, logger *slog.Logger) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	go func() {
		select {
		case <-ctx.Done():
			return
		case sig := <-signals:
			if logger != nil {
				logger.Info("received signal", "signal", sig.String())
			}
			cancel()
		}
	}()

	return ctx, func() {
		signal.Stop(signals)
		cancel()
	}
}

func watchStdin(ctx context.Context, logger *slog.Logger, cancel func()) {
	if os.Stdin == nil {
		return
	}

	go func() {
		reader := bufio.NewReader(os.Stdin)
		for {
			_, err := reader.ReadByte()
			if err != nil {
				if logger != nil {
					logger.Info("stdin closed", "error", err)
				}
				cancel()
				return
			}

			select {
			case <-ctx.Done():
				return
			default:
			}
		}
	}()
}
