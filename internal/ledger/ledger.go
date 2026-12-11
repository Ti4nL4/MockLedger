// Package ledger implements the sealed, append-only double-entry ledger.
//
// A ledger transaction is created as DRAFT, receives its journal entries and is sealed
// to POSTED via the post_ledger_transaction DB function, all inside one short DB
// transaction. Balances are maintained in two projection classes: critical spendable
// accounts are updated atomically with posting; reporting accounts are projected
// asynchronously using (tx_xid, id) watermarks bounded by pg_snapshot_xmin.
package ledger

type Status string

const (
	StatusDraft  Status = "DRAFT"
	StatusPosted Status = "POSTED"
)

type Direction string

const (
	Debit  Direction = "DEBIT"
	Credit Direction = "CREDIT"
)

type TxType string

const (
	TxTypeReversal   TxType = "REVERSAL"
	TxTypeAdjustment TxType = "ADJUSTMENT"
	// TODO(M1): finalize the remaining tx types in docs/architecture/ledger-schema.md.
)
