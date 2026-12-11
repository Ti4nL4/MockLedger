// Package lifecycle provides the shared bootstrap for long-running MockLedger processes.
package lifecycle

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Ti4nL4/MockLedger/internal/platform/config"
	"github.com/Ti4nL4/MockLedger/internal/platform/logging"
)

// RunFunc must return once ctx is cancelled, after in-flight work has been drained.
type RunFunc func(ctx context.Context, cfg config.Config, log *slog.Logger) error

func Main(service string, run RunFunc) {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "service", service, "err", err)
		os.Exit(1)
	}

	log := logging.New(service, cfg.LogLevel)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info("starting", "env", cfg.Env)
	if err := run(ctx, cfg, log); err != nil {
		log.Error("exited with error", "err", err)
		os.Exit(1)
	}
	log.Info("stopped")
}
