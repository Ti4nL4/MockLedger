// Package payment implements the pay-in lifecycle: invoice creation, feeBps split,
// EIP-712 invoice signing and status transitions driven by chain finality.
//
// Fee rule (integer base units): fee = floor(amount * feeBps / 10_000),
// merchantAmount = amount - fee.
package payment

type Status string

const (
	StatusPending       Status = "pending"
	StatusConfirming    Status = "confirming"     // seen at latest
	StatusSafeConfirmed Status = "safe_confirmed" // seen at safe
	StatusSucceeded     Status = "succeeded"      // finalized
)

// TODO(M2): InvoiceSigner interface + LocalInvoiceSigner. Its key must never be the
// HotWallet key.
