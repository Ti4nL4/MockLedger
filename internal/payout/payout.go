// Package payout implements the 2-phase payout lifecycle: an atomic hold
// (MERCHANT_AVAILABLE -> MERCHANT_HELD) followed by settle or release once the
// broadcast transaction reaches the canonical finalized checkpoint.
package payout

type Status string

const (
	StatusPending   Status = "pending"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)
