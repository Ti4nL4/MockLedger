// Package reconciliation diffs on-chain balances against ledger snapshots at the
// canonical finalized checkpoint, records discrepancies and runs dual-control repair
// (propose by ops_operator, approve/reject by a different ops_approver).
package reconciliation

type Severity string

const (
	SeverityCritical Severity = "CRITICAL"
	// TODO(M2): finalize remaining severities.
)
