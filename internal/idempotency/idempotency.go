// Package idempotency applies the Idempotency-Key rule on pay.idempotency_keys: a key is
// claimed in the same DB transaction as the resource it creates, a repeat of the same
// request returns that resource, and a different request under the same key is rejected.
package idempotency

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Ti4nL4/MockLedger/internal/db/sqlc"
	"github.com/Ti4nL4/MockLedger/internal/id"
)

type ResourceType string

const (
	ResourcePayment ResourceType = "payment"
	ResourcePayout  ResourceType = "payout"
)

var (
	ErrKeyReused          = errors.New("idempotency: key was already used for a different request")
	ErrMissingRequestHash = errors.New("idempotency: request hash is required with an idempotency key")
)

// Claim records key for (resourceType, resourceID) through q, which must be bound to the
// transaction that creates the resource. If the merchant already used key for the same
// request and resource type, Claim writes nothing and returns the existing resource id
// with replayed = true.
func Claim(
	ctx context.Context,
	q *sqlc.Queries,
	merchantID uuid.UUID,
	key string,
	requestHash []byte,
	resourceType ResourceType,
	resourceID uuid.UUID,
) (existingID uuid.UUID, replayed bool, err error) {
	if len(requestHash) == 0 {
		return uuid.Nil, false, ErrMissingRequestHash
	}
	rowID, err := id.New()
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("idempotency: new id: %w", err)
	}

	_, err = q.ClaimIdempotencyKey(ctx, sqlc.ClaimIdempotencyKeyParams{
		ID:             rowID,
		MerchantID:     merchantID,
		IdempotencyKey: key,
		RequestHash:    requestHash,
		ResourceType:   string(resourceType),
		ResourceID:     resourceID,
	})
	if err == nil {
		return uuid.Nil, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, fmt.Errorf("idempotency: claim key: %w", err)
	}

	existing, err := q.GetIdempotencyKey(ctx, sqlc.GetIdempotencyKeyParams{
		MerchantID:     merchantID,
		IdempotencyKey: key,
	})
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("idempotency: load key: %w", err)
	}
	if !bytes.Equal(existing.RequestHash, requestHash) || existing.ResourceType != string(resourceType) {
		return uuid.Nil, false, ErrKeyReused
	}
	return existing.ResourceID, true, nil
}
