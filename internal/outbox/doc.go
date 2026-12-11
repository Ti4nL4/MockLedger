// Package outbox implements the ordered transactional outbox. Sequences are allocated
// per (aggregate_type, aggregate_id) via an atomic INSERT ... ON CONFLICT DO UPDATE
// RETURNING in the business transaction. aggregate_id must be a low-contention entity
// (merchant_account_id, payment_id or payout_id), never a pooled system account.
package outbox
