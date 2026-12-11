// Command rebuilder replays POSTED journal_entries into shadow balances and verifies
// zero-diff against account_balances (spendable: full replay; reporting: up to the
// (watermark_xid, watermark_journal_id) read in the same REPEATABLE READ snapshot).
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"

	"github.com/Ti4nL4/MockLedger/internal/platform/config"
	"github.com/Ti4nL4/MockLedger/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("rebuilder", run)
}

func run(_ context.Context, _ config.Config, log *slog.Logger) error {
	scope := flag.String("scope", "all", "projection scope to verify: spendable | reporting | all")
	flag.Parse()

	log.Info("rebuild requested", "scope", *scope)
	// TODO(M1): implement shadow replay and diff report.
	return errors.New("rebuilder: not implemented")
}
