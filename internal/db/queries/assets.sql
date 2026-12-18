-- name: CreateAsset :one
INSERT INTO ledger.assets (asset_id, asset_type, chain_id, contract_address, currency_code, symbol, decimals)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetAsset :one
SELECT *
FROM ledger.assets
WHERE asset_id = $1;
