// Package controlplane groups the self-service account management layer that wraps the
// financial core: identity and sessions, merchant workspaces, payout destinations,
// API keys, webhook endpoints and the sandbox lab.
//
// Boundary rules:
//   - Control-plane packages may call core packages (ledger, payment, payout, outbox,
//     reconciliation) through their public APIs; core packages never import controlplane.
//   - Control-plane code never writes ledger_transactions, journal_entries or
//     account_balances directly. It only provisions merchant_id and destination
//     addresses that the core consumes.
package controlplane
