// Command indexer tracks the canonical finalized checkpoint and ingests inbound
// on-chain events (PaymentReceived, direct transfers) into inbox_events.
package main

import (
	"context"
	"log/slog"

	"github.com/Ti4nL4/MockLedger/internal/platform/config"
	"github.com/Ti4nL4/MockLedger/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("indexer", run)
}

func run(ctx context.Context, _ config.Config, _ *slog.Logger) error {
	// TODO(M2): latest/safe/finalized polling, adaptive log chunking, backfill,
	// parent-hash reorg detection, chain_checkpoints maintenance, deep-reorg alerts.
	<-ctx.Done()
	return nil
}
