// Command api serves the MockLedger REST API: merchant API keys, SIWE, EIP-712 invoices,
// pay-in, 2-phase payout, dual-control repair and trial balance.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Ti4nL4/MockLedger/internal/platform/config"
	"github.com/Ti4nL4/MockLedger/internal/platform/lifecycle"
)

func main() {
	lifecycle.Main("api", run)
}

func run(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           newRouter(cfg),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func newRouter(cfg config.Config) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	// Financial core – merchant server-to-server API (API key).
	r.Route("/v1", func(r chi.Router) {
		// TODO(M1): invoices, payouts (Idempotency-Key), balances.
	})

	// Financial core – ops (session or ops credential + RBAC).
	r.Route("/admin", func(r chi.Router) {
		// TODO(M2): discrepancies, repair proposals (propose/approve/reject), trial balance.
	})

	// Control plane – browser auth (HttpOnly session cookie).
	r.Route("/auth", func(r chi.Router) {
		// TODO(M3): signup, login, logout, me, siwe/nonce, siwe/verify, wallets/link.
	})

	// Control plane – merchant self-service portal (session cookie, role user).
	r.Route("/portal", func(r chi.Router) {
		// TODO(M3): workspaces, destinations, api-keys, webhooks (+ deliveries, retry),
		// payment-links, payouts (withdraw), statements (+ CSV), ledger explorer.
	})

	// Public checkout data for /pay/{payment_id}.
	r.Route("/public", func(r chi.Router) {
		// TODO(M3): GET /payments/{paymentID} (amount, fee, expiry, EIP-712 invoice, status).
	})

	if cfg.SandboxEnabled {
		r.Route("/sandbox", func(r chi.Router) {
			// TODO(M3): POST /faucet, POST /scenarios/{scenario}.
		})
	}

	return r
}
