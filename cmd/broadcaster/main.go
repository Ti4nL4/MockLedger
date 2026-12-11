// Command broadcaster drives outbound payout transactions through the payout_txs
// state machine (nonce reservation, signing, submission, replacement, finalization).
package main

import (
	"context"
	"log/slog"

	"github.com/Ti4nL4/MockLedger/internal/platform/config"
	"github.com/Ti4nL4/MockLedger/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("broadcaster", run)
}

func run(ctx context.Context, _ config.Config, _ *slog.Logger) error {
	// TODO(M2): crash recovery on startup, sequential nonce lock, EIP-1559 fee policy,
	// nonce_conflict guard, gas expense accounting at finalized checkpoint.
	<-ctx.Done()
	return nil
}
