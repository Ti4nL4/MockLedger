package payout

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/Ti4nL4/MockLedger/internal/asset"
	"github.com/Ti4nL4/MockLedger/internal/db/sqlc"
	"github.com/Ti4nL4/MockLedger/internal/id"
	"github.com/Ti4nL4/MockLedger/internal/ledger"
	"github.com/Ti4nL4/MockLedger/internal/testdb"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(testdb.Run(m, &testPool))
}

const destination = "0x00000000000000000000000000000000000000aa"

type fixture struct {
	store      *Store
	merchantID uuid.UUID
	assetID    uuid.UUID
	available  ledger.Account
	held       ledger.Account
}

// newFundedFixture opens a fresh asset and merchant, and funds MERCHANT_AVAILABLE with
// 100 through a ledger posting: DEBIT ASSET:HOT_WALLET (REPORTING) / CREDIT AVAILABLE.
func newFundedFixture(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	ledgerStore := ledger.NewStore(testPool)

	addr := make([]byte, 20)
	if _, err := rand.Read(addr); err != nil {
		t.Fatal(err)
	}
	chainID := int64(31337)
	contract := "0x" + hex.EncodeToString(addr)
	a, err := asset.Create(ctx, testPool, asset.NewAsset{
		Type:            asset.TypeERC20,
		ChainID:         &chainID,
		ContractAddress: &contract,
		Symbol:          "USDC",
		Decimals:        6,
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}
	merchantID, err := ledgerStore.CreateMerchant(ctx, 100)
	if err != nil {
		t.Fatalf("create merchant: %v", err)
	}
	accounts, err := ledgerStore.OpenMerchantAccounts(ctx, merchantID, a.ID)
	if err != nil {
		t.Fatalf("open merchant accounts: %v", err)
	}
	hotWallet, err := ledgerStore.OpenAccount(ctx, ledger.HotWallet, a.ID)
	if err != nil {
		t.Fatalf("open hot wallet: %v", err)
	}

	available := accounts[ledger.MerchantAvailable]
	if _, err := ledgerStore.Post(ctx, ledger.Transaction{
		TxType: ledger.TxTypeAdjustment,
		Lines: []ledger.Line{
			{AccountID: hotWallet.ID, Direction: ledger.Debit, Amount: decimal.NewFromInt(100)},
			{AccountID: available.ID, Direction: ledger.Credit, Amount: decimal.NewFromInt(100)},
		},
	}); err != nil {
		t.Fatalf("fund MERCHANT_AVAILABLE: %v", err)
	}

	return fixture{
		store:      NewStore(testPool),
		merchantID: merchantID,
		assetID:    a.ID,
		available:  available,
		held:       accounts[ledger.MerchantHeld],
	}
}

func (f fixture) hold(amount int64, key string, requestHash []byte) (Payout, error) {
	return f.store.Hold(context.Background(), HoldParams{
		MerchantID:         f.merchantID,
		AssetID:            f.assetID,
		Amount:             decimal.NewFromInt(amount),
		DestinationAddress: destination,
		IdempotencyKey:     key,
		RequestHash:        requestHash,
	})
}

func (f fixture) balance(t *testing.T, acc ledger.Account) decimal.Decimal {
	t.Helper()
	b, err := sqlc.New(testPool).GetAccountBalance(context.Background(), acc.ID)
	if err != nil {
		t.Fatalf("balance of %s: %v", acc.Code, err)
	}
	return b
}

func (f fixture) requireBalances(t *testing.T, available, held int64) {
	t.Helper()
	if got := f.balance(t, f.available); !got.Equal(decimal.NewFromInt(available)) {
		t.Fatalf("MERCHANT_AVAILABLE balance = %s, want %d", got, available)
	}
	if got := f.balance(t, f.held); !got.Equal(decimal.NewFromInt(held)) {
		t.Fatalf("MERCHANT_HELD balance = %s, want %d", got, held)
	}
}

func countRows(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := testPool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func TestHoldMovesAvailableToHeld(t *testing.T) {
	t.Parallel()
	f := newFundedFixture(t)

	hash := sha256.Sum256([]byte("payout-40"))
	key := "key-" + uuid.NewString()
	p, err := f.hold(40, key, hash[:])
	if err != nil {
		t.Fatalf("hold: %v", err)
	}
	if p.Status != StatusPending || p.DestinationAddress != destination {
		t.Fatalf("payout = %+v, want pending to %s", p, destination)
	}
	f.requireBalances(t, 60, 40)

	if n := countRows(t, `
		SELECT count(*) FROM ledger.ledger_transactions
		WHERE reference_type = 'payout' AND reference_id = $1 AND status = 'POSTED' AND tx_type = 'ADJUSTMENT'`,
		p.ID); n != 1 {
		t.Fatalf("found %d POSTED hold transactions for the payout, want 1", n)
	}

	replay, err := f.hold(40, key, hash[:])
	if err != nil {
		t.Fatalf("replayed hold: %v", err)
	}
	if replay.ID != p.ID {
		t.Fatalf("replayed hold returned payout %s, want %s", replay.ID, p.ID)
	}
	f.requireBalances(t, 60, 40)
	if n := countRows(t, `SELECT count(*) FROM pay.payouts WHERE merchant_id = $1`, f.merchantID); n != 1 {
		t.Fatalf("found %d payouts after the replay, want 1", n)
	}
}

func TestHoldRejectsInsufficientBalance(t *testing.T) {
	t.Parallel()
	f := newFundedFixture(t)

	if _, err := f.hold(40, "", nil); err != nil {
		t.Fatalf("hold 40: %v", err)
	}
	if _, err := f.hold(70, "", nil); !errors.Is(err, ErrInsufficientBalance) {
		t.Fatalf("hold 70: err = %v, want ErrInsufficientBalance", err)
	}

	if n := countRows(t, `SELECT count(*) FROM pay.payouts WHERE merchant_id = $1`, f.merchantID); n != 1 {
		t.Fatalf("found %d payouts, want 1", n)
	}
	f.requireBalances(t, 60, 40)
}

func TestHoldRejectsFrozenMerchant(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFundedFixture(t)

	if _, err := testPool.Exec(ctx, `UPDATE ledger.merchants SET payout_frozen = true WHERE id = $1`, f.merchantID); err != nil {
		t.Fatalf("freeze merchant: %v", err)
	}

	hash := sha256.Sum256([]byte("payout-frozen"))
	if _, err := f.hold(40, "key-"+uuid.NewString(), hash[:]); !errors.Is(err, ErrPayoutFrozen) {
		t.Fatalf("hold: err = %v, want ErrPayoutFrozen", err)
	}

	if n := countRows(t, `SELECT count(*) FROM pay.payouts WHERE merchant_id = $1`, f.merchantID); n != 0 {
		t.Fatalf("found %d payouts, want 0", n)
	}
	if n := countRows(t, `SELECT count(*) FROM pay.idempotency_keys WHERE merchant_id = $1`, f.merchantID); n != 0 {
		t.Fatalf("found %d idempotency keys, want 0", n)
	}
	f.requireBalances(t, 100, 0)
}

func TestHoldRejectsUppercaseDestination(t *testing.T) {
	t.Parallel()
	_, err := NewStore(testPool).Hold(context.Background(), HoldParams{
		MerchantID:         uuid.Must(id.New()),
		AssetID:            uuid.Must(id.New()),
		Amount:             decimal.NewFromInt(1),
		DestinationAddress: "0x00000000000000000000000000000000000000AA",
	})
	if !errors.Is(err, ErrInvalidPayout) {
		t.Fatalf("hold: err = %v, want ErrInvalidPayout", err)
	}
}
