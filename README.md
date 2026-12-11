# MockLedger
An open-source double-entry financial ledger &amp; stablecoin settlement sandbox in Go and PostgreSQL — built for learning and testing core banking invariants, on-chain indexing, and reconciliation.

## Repository layout

```text
cmd/            api, indexer, broadcaster, worker, reconciler, rebuilder, seed
internal/       financial core (asset, ledger, accounting, payment, payout, inbox,
                outbox, blockchain, reconciliation, notification, auth),
                controlplane (identity, merchant, destination, apikey, webhook, sandbox)
                and platform
migrations/     golang-migrate SQL (000001 core ledger, 000002 merchant portal)
contracts/      Foundry project (MockLedgerGateway.sol)
web/            Next.js web app (merchant portal, ops, public checkout, sandbox lab)
deployments/    Dockerfile, Prometheus config
loadtest/       k6 scripts
docs/           local-only design docs (git-ignored)
```

## Quick start

```bash
cp .env.example .env
make up            # PostgreSQL, Redis, Anvil, Prometheus, Grafana
make migrate-up
make seed
make run-api
make web-install && make web-dev   # http://localhost:3000
make test          # go test -race -count=1 ./...
```

Run `make help` for all targets.
