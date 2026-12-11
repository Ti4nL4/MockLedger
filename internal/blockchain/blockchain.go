// Package blockchain holds chain client interfaces, the adaptive RPC log chunker,
// canonical finalized checkpoints (chain_checkpoints), the payout tx state machine,
// TxSigner implementations and generated contract bindings.
package blockchain

type Finality string

const (
	FinalityLatest    Finality = "latest"
	FinalitySafe      Finality = "safe"
	FinalityFinalized Finality = "finalized"
)

type PayoutTxState string

const (
	TxCreated       PayoutTxState = "created"
	TxNonceReserved PayoutTxState = "nonce_reserved"
	TxSigned        PayoutTxState = "signed"
	TxSubmitted     PayoutTxState = "submitted"
	TxPending       PayoutTxState = "pending"
	TxReplaced      PayoutTxState = "replaced"
	TxMined         PayoutTxState = "mined"
	TxFinalized     PayoutTxState = "finalized"
	TxNonceConflict PayoutTxState = "nonce_conflict"
)

// TODO(M2): TxSigner interface with LocalKeySigner and MockKMSSigner, kept separate
// from payment.InvoiceSigner.
