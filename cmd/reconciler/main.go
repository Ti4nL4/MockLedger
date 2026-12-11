// Command reconciler compares on-chain balances against the ledger at the shared
// canonical finalized checkpoint F, failing closed when historical state is unavailable.
package main

import (
	"context"
	"log/slog"

	"github.com/Ti4nL4/MockLedger/internal/platform/config"
	"github.com/Ti4nL4/MockLedger/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("reconciler", run)
}

func run(ctx context.Context, _ config.Config, _ *slog.Logger) error {
	// TODO(M2): HOT_WALLET token, HOT_WALLET_GAS and GATEWAY_TRAPPED diffing at block F.
	<-ctx.Done()
	return nil
}
