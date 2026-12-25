// Package payment implements the pay-in lifecycle: invoice creation, feeBps split,
// EIP-712 invoice signing and status transitions driven by chain finality.
//
// Fee rule (integer base units): fee = floor(amount * feeBps / 10_000),
// merchantAmount = amount - fee.
package payment

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/Ti4nL4/MockLedger/internal/db/sqlc"
	"github.com/Ti4nL4/MockLedger/internal/id"
	"github.com/Ti4nL4/MockLedger/internal/idempotency"
)

type Status string

const (
	StatusPending       Status = "pending"
	StatusConfirming    Status = "confirming"     // seen at latest
	StatusSafeConfirmed Status = "safe_confirmed" // seen at safe
	StatusSucceeded     Status = "succeeded"      // finalized
)

// TODO(M2): InvoiceSigner interface + LocalInvoiceSigner. Its key must never be the
// HotWallet key.

const bpsDenominator = 10_000

var ErrInvalidPayment = errors.New("payment: invalid payment")

type Payment struct {
	ID             uuid.UUID
	MerchantID     uuid.UUID
	AssetID        uuid.UUID
	Amount         decimal.Decimal
	FeeBps         int32
	Fee            decimal.Decimal
	MerchantAmount decimal.Decimal
	ExpiresAt      time.Time
	Status         Status
	CreatedAt      time.Time
}

type CreateParams struct {
	MerchantID uuid.UUID
	AssetID    uuid.UUID
	Amount     decimal.Decimal // non-negative integer in base units
	FeeBps     int32
	ExpiresAt  time.Time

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

// Create inserts a pending payment with its fee split. With an idempotency key, the key
// is claimed in the same transaction; repeating the same request returns the payment
// created the first time, and a different request under the same key fails with
// idempotency.ErrKeyReused.
func (s *Store) Create(ctx context.Context, p CreateParams) (Payment, error) {
	if err := p.validate(); err != nil {
		return Payment{}, err
	}
	fee, merchantAmount := splitFee(p.Amount, p.FeeBps)

	paymentID, err := id.New()
	if err != nil {
		return Payment{}, fmt.Errorf("payment: new id: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Payment{}, fmt.Errorf("payment: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := sqlc.New(tx)

	if p.IdempotencyKey != "" {
		existingID, replayed, err := idempotency.Claim(ctx, q, p.MerchantID, p.IdempotencyKey, p.RequestHash,
			idempotency.ResourcePayment, paymentID)
		if err != nil {
			return Payment{}, err
		}
		if replayed {
			row, err := q.GetPayment(ctx, existingID)
			if err != nil {
				return Payment{}, fmt.Errorf("payment: load %s: %w", existingID, err)
			}
			return fromRow(row), nil
		}
	}

	row, err := q.CreatePayment(ctx, sqlc.CreatePaymentParams{
		ID:             paymentID,
		MerchantID:     p.MerchantID,
		AssetID:        p.AssetID,
		Amount:         p.Amount,
		FeeBps:         p.FeeBps,
		Fee:            fee,
		MerchantAmount: merchantAmount,
		ExpiresAt:      pgtype.Timestamptz{Time: p.ExpiresAt, Valid: true},
		Status:         string(StatusPending),
	})
	if err != nil {
		return Payment{}, fmt.Errorf("payment: insert: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Payment{}, fmt.Errorf("payment: commit: %w", err)
	}
	return fromRow(row), nil
}

func (p CreateParams) validate() error {
	if p.Amount.IsNegative() || !p.Amount.Equal(p.Amount.Truncate(0)) {
		return fmt.Errorf("%w: amount %s is not a non-negative integer of base units", ErrInvalidPayment, p.Amount)
	}
	if p.FeeBps < 0 || p.FeeBps > bpsDenominator {
		return fmt.Errorf("%w: fee_bps %d is outside 0..%d", ErrInvalidPayment, p.FeeBps, bpsDenominator)
	}
	if p.ExpiresAt.IsZero() {
		return fmt.Errorf("%w: expires_at is required", ErrInvalidPayment)
	}
	return nil
}

// splitFee returns fee = floor(amount * feeBps / 10000) and amount - fee, computed on
// integers. amount and feeBps are non-negative, so truncating division is floor.
func splitFee(amount decimal.Decimal, feeBps int32) (fee, merchantAmount decimal.Decimal) {
	product := new(big.Int).Mul(amount.BigInt(), big.NewInt(int64(feeBps)))
	feeInt := new(big.Int).Quo(product, big.NewInt(bpsDenominator))
	fee = decimal.NewFromBigInt(feeInt, 0)
	return fee, amount.Sub(fee)
}

func fromRow(row sqlc.PayPayment) Payment {
	return Payment{
		ID:             row.ID,
		MerchantID:     row.MerchantID,
		AssetID:        row.AssetID,
		Amount:         row.Amount,
		FeeBps:         row.FeeBps,
		Fee:            row.Fee,
		MerchantAmount: row.MerchantAmount,
		ExpiresAt:      row.ExpiresAt.Time,
		Status:         Status(row.Status),
		CreatedAt:      row.CreatedAt.Time,
	}
}
