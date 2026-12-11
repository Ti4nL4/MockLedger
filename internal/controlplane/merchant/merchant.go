// Package merchant manages merchant workspaces: creation by an owner user, business
// profile and default feeBps. Creating a workspace provisions the merchant's ledger
// accounts (ledger.MerchantAccountSet) for every active asset in the same DB transaction.
package merchant

// TODO(M3): workspace CRUD, membership checks, provisioning via the ledger package.
