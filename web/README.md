# web

Next.js (App Router) + TypeScript + Tailwind + wagmi/viem frontend for MockLedger.

```bash
cp .env.example .env.local
npm install
npm run dev        # http://localhost:3000
```

Browser requests to `/api/*` are rewritten to the Go API (`MOCKLEDGER_API_URL`), so the
HttpOnly session cookie stays same-origin.

## Routes

| Area | Path |
| --- | --- |
| Public | `/`, `/pay/[paymentId]` |
| Auth | `/login`, `/signup` |
| Merchant portal | `/dashboard`, `/payment-links`, `/payouts`, `/statements`, `/ledger`, `/settings/{destinations,api-keys,webhooks}`, `/sandbox` |
| Ops | `/ops`, `/ops/{payments,ledger,discrepancies,trial-balance}` |
