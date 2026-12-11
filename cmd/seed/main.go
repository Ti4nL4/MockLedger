// Command seed loads deterministic development data so Milestones 1–2 can run without
// the self-service portal: assets, two sample merchants (with ledger accounts and API
// keys printed once), and two ops users (ops_operator, ops_approver).
package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Ti4nL4/MockLedger/internal/platform/config"
	"github.com/Ti4nL4/MockLedger/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("seed", run)
}

func run(_ context.Context, _ config.Config, _ *slog.Logger) error {
	// TODO(M1): idempotent seed (safe to re-run).
	return errors.New("seed: not implemented")
}
