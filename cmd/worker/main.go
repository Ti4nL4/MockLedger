// Command worker runs background loops: the xid8-watermarked reporting projection,
// the ordered outbox relay and HMAC webhook delivery.
package main

import (
	"context"
	"log/slog"

	"github.com/Ti4nL4/MockLedger/internal/platform/config"
	"github.com/Ti4nL4/MockLedger/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("worker", run)
}

func run(ctx context.Context, _ config.Config, _ *slog.Logger) error {
	// TODO(M1): reporting projection loop (tx_xid < pg_snapshot_xmin).
	// TODO(M2): ordered outbox relay + webhook dispatcher.
	<-ctx.Done()
	return nil
}
