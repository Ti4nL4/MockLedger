-- ClaimIdempotencyKey returns no row when the merchant already used the key. The
-- conflicting insert waits for a concurrent claim of the same key to commit or roll back.
-- name: ClaimIdempotencyKey :one
INSERT INTO pay.idempotency_keys (id, merchant_id, idempotency_key, request_hash, resource_type, resource_id)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (merchant_id, idempotency_key) DO NOTHING
RETURNING id;

-- name: GetIdempotencyKey :one
SELECT *
FROM pay.idempotency_keys
WHERE merchant_id = $1
  AND idempotency_key = $2;

-- name: CreatePayment :one
INSERT INTO pay.payments (id, merchant_id, asset_id, amount, fee_bps, fee, merchant_amount, expires_at, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetPayment :one
SELECT *
FROM pay.payments
WHERE id = $1;

-- name: CreatePayout :one
INSERT INTO pay.payouts (id, merchant_id, asset_id, amount, destination_address, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetPayout :one
SELECT *
FROM pay.payouts
WHERE id = $1;
