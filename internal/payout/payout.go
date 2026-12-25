// Package payout implements the 2-phase payout lifecycle: an atomic hold
// (MERCHANT_AVAILABLE -> MERCHANT_HELD) followed by settle or release once the
// broadcast transaction reaches the canonical finalized checkpoint.
package payout

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/Ti4nL4/MockLedger/internal/db/sqlc"
	"github.com/Ti4nL4/MockLedger/internal/id"
	"github.com/Ti4nL4/MockLedger/internal/idempotency"
	"github.com/Ti4nL4/MockLedger/internal/ledger"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)

var (
	ErrInvalidPayout       = errors.New("payout: invalid payout")
	ErrPayoutFrozen        = errors.New("payout: merchant payouts are frozen")
	ErrAccountsNotOpen     = errors.New("payout: merchant accounts are not open for this asset")
	ErrInsufficientBalance = errors.New("payout: available balance is lower than the amount")
)

// referenceType is the ledger_transactions.reference_type of a hold posting.
const referenceType = "payout"

type Payout struct {
	ID                 uuid.UUID
	MerchantID         uuid.UUID
	AssetID            uuid.UUID
	Amount             decimal.Decimal
	DestinationAddress string
	Status             Status
	CreatedAt          time.Time
}

type HoldParams struct {
	MerchantID         uuid.UUID
	AssetID            uuid.UUID
	Amount             decimal.Decimal // non-negative integer in base units
	DestinationAddress string          // lowercase EVM address

	// IdempotencyKey is optional. When set, RequestHash is required.
	IdempotencyKey string
	RequestHash    []byte
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Hold is phase 1 of a payout. In one DB transaction it checks the merchant is not
// frozen, locks the MERCHANT_AVAILABLE balance, inserts a pending payout and seals
// DEBIT MERCHANT_AVAILABLE / CREDIT MERCHANT_HELD for the amount. Any failure leaves
// nothing written. With an idempotency key, repeating the same request returns the
// payout created the first time.
func (s *Store) Hold(ctx context.Context, p HoldParams) (Payout, error) {
	if err := p.validate(); err != nil {
		return Payout{}, err
	}
	payoutID, err := id.New()
	if err != nil {
		return Payout{}, fmt.Errorf("payout: new id: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Payout{}, fmt.Errorf("payout: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := sqlc.New(tx)

	if p.IdempotencyKey != "" {
		existingID, replayed, err := idempotency.Claim(ctx, q, p.MerchantID, p.IdempotencyKey, p.RequestHash,
			idempotency.ResourcePayout, payoutID)
		if err != nil {
			return Payout{}, err
		}
		if replayed {
			row, err := q.GetPayout(ctx, existingID)
			if err != nil {
				return Payout{}, fmt.Errorf("payout: load %s: %w", existingID, err)
			}
			return fromRow(row), nil
		}
	}

	merchant, err := q.GetMerchantForShare(ctx, p.MerchantID)
	if err != nil {
		return Payout{}, fmt.Errorf("payout: load merchant %s: %w", p.MerchantID, err)
	}
	if merchant.PayoutFrozen {
		return Payout{}, fmt.Errorf("%w: merchant %s", ErrPayoutFrozen, p.MerchantID)
	}

	available, held, err := lockHoldAccounts(ctx, q, p.MerchantID, p.AssetID)
	if err != nil {
		return Payout{}, err
	}
	if available.Balance.LessThan(p.Amount) {
		return Payout{}, fmt.Errorf("%w: available %s, requested %s", ErrInsufficientBalance, available.Balance, p.Amount)
	}

	row, err := q.CreatePayout(ctx, sqlc.CreatePayoutParams{
		ID:                 payoutID,
		MerchantID:         p.MerchantID,
		AssetID:            p.AssetID,
		Amount:             p.Amount,
		DestinationAddress: p.DestinationAddress,
		Status:             string(StatusPending),
	})
	if err != nil {
		return Payout{}, fmt.Errorf("payout: insert: %w", err)
	}

	ref := referenceType
	if _, err := ledger.PostTx(ctx, tx, ledger.Transaction{
		// No payout tx_type exists yet (docs/architecture/ledger-schema.md, open question 1).
		TxType:        ledger.TxTypeAdjustment,
		ReferenceType: &ref,
		ReferenceID:   uuid.NullUUID{UUID: payoutID, Valid: true},
		Lines: []ledger.Line{
			{AccountID: available.LedgerAccountID, Direction: ledger.Debit, Amount: p.Amount},
			{AccountID: held.LedgerAccountID, Direction: ledger.Credit, Amount: p.Amount},
		},
	}); err != nil {
		return Payout{}, fmt.Errorf("payout: hold %s: %w", payoutID, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Payout{}, fmt.Errorf("payout: commit: %w", err)
	}
	return fromRow(row), nil
}

// lockHoldAccounts locks the MERCHANT_AVAILABLE and MERCHANT_HELD balance rows with
// SELECT ... FOR UPDATE in ledger_account_id order, the order posting locks them in.
func lockHoldAccounts(ctx context.Context, q *sqlc.Queries, merchantID, assetID uuid.UUID) (available, held sqlc.LockMerchantBalancesRow, err error) {
	rows, err := q.LockMerchantBalances(ctx, sqlc.LockMerchantBalancesParams{
		MerchantID:   merchantID,
		AssetID:      assetID,
		AccountCodes: []string{string(ledger.MerchantAvailable), string(ledger.MerchantHeld)},
	})
	if err != nil {
		return available, held, fmt.Errorf("payout: lock balances: %w", err)
	}
	var foundAvailable, foundHeld bool
	for _, r := range rows {
		switch ledger.AccountCode(r.AccountCode) {
		case ledger.MerchantAvailable:
			available, foundAvailable = r, true
		case ledger.MerchantHeld:
			held, foundHeld = r, true
		}
	}
	if !foundAvailable || !foundHeld {
		return available, held, fmt.Errorf("%w: merchant %s, asset %s", ErrAccountsNotOpen, merchantID, assetID)
	}
	return available, held, nil
}

func (p HoldParams) validate() error {
	if p.DestinationAddress == "" {
		return fmt.Errorf("%w: destination_address is required", ErrInvalidPayout)
	}
	if p.DestinationAddress != strings.ToLower(p.DestinationAddress) {
		return fmt.Errorf("%w: destination_address %q is not lowercase", ErrInvalidPayout, p.DestinationAddress)
	}
	if p.Amount.IsNegative() || !p.Amount.Equal(p.Amount.Truncate(0)) {
		return fmt.Errorf("%w: amount %s is not a non-negative integer of base units", ErrInvalidPayout, p.Amount)
	}
	return nil
}

func fromRow(row sqlc.PayPayout) Payout {
	return Payout{
		ID:                 row.ID,
		MerchantID:         row.MerchantID,
		AssetID:            row.AssetID,
		Amount:             row.Amount,
		DestinationAddress: row.DestinationAddress,
		Status:             Status(row.Status),
		CreatedAt:          row.CreatedAt.Time,
	}
}
