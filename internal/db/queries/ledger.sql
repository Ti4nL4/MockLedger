-- name: CreateMerchant :one
INSERT INTO ledger.merchants (id, default_fee_bps)
VALUES ($1, $2)
RETURNING *;

-- name: CreateLedgerAccount :one
INSERT INTO ledger.ledger_accounts (id, asset_id, account_code, account_class, projection_class, merchant_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: CreateLedgerTransaction :one
INSERT INTO ledger.ledger_transactions (id, tx_type, reference_type, reference_id, effective_block_number)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: GetLedgerTransaction :one
SELECT *
FROM ledger.ledger_transactions
WHERE id = $1;

-- InsertJournalEntry takes asset_id from the referenced ledger account. It returns
-- no row when the account does not exist.
-- name: InsertJournalEntry :one
INSERT INTO ledger.journal_entries (ledger_transaction_id, ledger_account_id, asset_id, direction, amount)
SELECT sqlc.arg(ledger_transaction_id)::uuid, la.id, la.asset_id, sqlc.arg(direction)::text, sqlc.arg(amount)::numeric
FROM ledger.ledger_accounts la
WHERE la.id = sqlc.arg(ledger_account_id)::uuid
RETURNING id;

-- name: PostLedgerTransaction :exec
SELECT ledger.post_ledger_transaction(sqlc.arg(ledger_transaction_id)::uuid);

-- name: GetAccountBalance :one
SELECT balance
FROM ledger.account_balances
WHERE ledger_account_id = $1;
