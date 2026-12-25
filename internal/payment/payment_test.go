package payment

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/Ti4nL4/MockLedger/internal/asset"
	"github.com/Ti4nL4/MockLedger/internal/idempotency"
	"github.com/Ti4nL4/MockLedger/internal/ledger"
	"github.com/Ti4nL4/MockLedger/internal/testdb"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(testdb.Run(m, &testPool))
}

// newMerchantAndAsset creates a fresh merchant and ERC20 asset so tests sharing the
// database never collide.
func newMerchantAndAsset(t *testing.T) (merchantID, assetID uuid.UUID) {
	t.Helper()
	ctx := context.Background()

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
	merchantID, err = ledger.NewStore(testPool).CreateMerchant(ctx, 100)
	if err != nil {
		t.Fatalf("create merchant: %v", err)
	}
	return merchantID, a.ID
}

func countRows(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := testPool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func TestCreateSplitsFee(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := NewStore(testPool)

	cases := []struct {
		amount, feeBps, fee, merchantAmount int64
	}{
		{amount: 10000, feeBps: 100, fee: 100, merchantAmount: 9900},
		{amount: 9999, feeBps: 1, fee: 0, merchantAmount: 9999},
	}
	for _, c := range cases {
		merchantID, assetID := newMerchantAndAsset(t)
		p, err := store.Create(ctx, CreateParams{
			MerchantID: merchantID,
			AssetID:    assetID,
			Amount:     decimal.NewFromInt(c.amount),
			FeeBps:     int32(c.feeBps),
			ExpiresAt:  time.Now().Add(time.Hour),
		})
		if err != nil {
			t.Fatalf("amount %d fee_bps %d: create: %v", c.amount, c.feeBps, err)
		}
		if !p.Fee.Equal(decimal.NewFromInt(c.fee)) || !p.MerchantAmount.Equal(decimal.NewFromInt(c.merchantAmount)) {
			t.Fatalf("amount %d fee_bps %d: fee=%s merchant_amount=%s, want %d and %d",
				c.amount, c.feeBps, p.Fee, p.MerchantAmount, c.fee, c.merchantAmount)
		}
		if p.Status != StatusPending {
			t.Fatalf("status = %s, want pending", p.Status)
		}
		if n := countRows(t, `SELECT count(*) FROM pay.idempotency_keys WHERE merchant_id = $1`, merchantID); n != 0 {
			t.Fatalf("found %d idempotency keys for a request without a key, want 0", n)
		}
	}
}

func TestCreateIsIdempotentPerKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := NewStore(testPool)
	merchantID, assetID := newMerchantAndAsset(t)

	hash := sha256.Sum256([]byte("request-1"))
	params := CreateParams{
		MerchantID:     merchantID,
		AssetID:        assetID,
		Amount:         decimal.NewFromInt(10000),
		FeeBps:         100,
		ExpiresAt:      time.Now().Add(time.Hour),
		IdempotencyKey: "key-" + uuid.NewString(),
		RequestHash:    hash[:],
	}

	first, err := store.Create(ctx, params)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	second, err := store.Create(ctx, params)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("second create returned payment %s, want %s", second.ID, first.ID)
	}
	if n := countRows(t, `SELECT count(*) FROM pay.payments WHERE merchant_id = $1`, merchantID); n != 1 {
		t.Fatalf("found %d payments, want 1", n)
	}
	if n := countRows(t, `
		SELECT count(*) FROM pay.idempotency_keys
		WHERE merchant_id = $1 AND resource_type = 'payment' AND resource_id = $2`,
		merchantID, first.ID); n != 1 {
		t.Fatalf("found %d idempotency keys pointing at the payment, want 1", n)
	}

	otherHash := sha256.Sum256([]byte("request-2"))
	params.RequestHash = otherHash[:]
	if _, err := store.Create(ctx, params); !errors.Is(err, idempotency.ErrKeyReused) {
		t.Fatalf("third create with another request hash: err = %v, want ErrKeyReused", err)
	}
	if n := countRows(t, `SELECT count(*) FROM pay.payments WHERE merchant_id = $1`, merchantID); n != 1 {
		t.Fatalf("found %d payments after the rejected request, want 1", n)
	}
}
