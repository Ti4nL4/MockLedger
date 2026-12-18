package ledger

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Ti4nL4/MockLedger/internal/asset"
	"github.com/Ti4nL4/MockLedger/internal/db/sqlc"
	"github.com/Ti4nL4/MockLedger/internal/id"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:18-alpine",
		tcpostgres.WithDatabase("mockledger"),
		tcpostgres.WithUsername("mockledger"),
		tcpostgres.WithPassword("mockledger"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start postgres container: %v\n", err)
		return 1
	}
	defer func() { _ = testcontainers.TerminateContainer(container) }()

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "connection string: %v\n", err)
		return 1
	}

	// golang-migrate sends each file as one multi-statement Exec, so plpgsql bodies stay intact.
	mig, err := migrate.New("file://../../migrations", "pgx5://"+strings.TrimPrefix(dsn, "postgres://"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "init migrate: %v\n", err)
		return 1
	}
	if err := mig.Migrate(1); err != nil {
		fmt.Fprintf(os.Stderr, "apply 000001: %v\n", err)
		return 1
	}
	_, _ = mig.Close()

	testPool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open pool: %v\n", err)
		return 1
	}
	defer testPool.Close()

	return m.Run()
}

type fixture struct {
	store     *Store
	available Account
	hotWallet Account
}

// newFixture opens a fresh ERC20 asset, a merchant with its MerchantAccountSet, and the
// platform ASSET:HOT_WALLET account, so tests sharing the database never collide.
func newFixture(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	store := NewStore(testPool)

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

	merchantID, err := store.CreateMerchant(ctx, 100)
	if err != nil {
		t.Fatalf("create merchant: %v", err)
	}
	merchantAccounts, err := store.OpenMerchantAccounts(ctx, merchantID, a.ID)
	if err != nil {
		t.Fatalf("open merchant accounts: %v", err)
	}
	if len(merchantAccounts) != 3 {
		t.Fatalf("opened %d merchant accounts, want 3", len(merchantAccounts))
	}
	for code, acc := range merchantAccounts {
		if acc.Projection != ProjectionSpendable || acc.MerchantID.UUID != merchantID {
			t.Fatalf("merchant account %s = %+v, want SPENDABLE for merchant %s", code, acc, merchantID)
		}
	}

	hotWallet, err := store.OpenAccount(ctx, HotWallet, a.ID)
	if err != nil {
		t.Fatalf("open hot wallet: %v", err)
	}
	if hotWallet.Projection != ProjectionReporting || hotWallet.MerchantID.Valid {
		t.Fatalf("hot wallet = %+v, want REPORTING platform account", hotWallet)
	}

	return fixture{store: store, available: merchantAccounts[MerchantAvailable], hotWallet: hotWallet}
}

func (f fixture) post(t *testing.T, debit, credit Account, amount int64) (uuid.UUID, error) {
	t.Helper()
	return f.store.Post(context.Background(), Transaction{
		TxType:      TxTypeAdjustment,
		ReferenceID: uuid.NullUUID{UUID: uuid.Must(id.New()), Valid: true},
		Lines: []Line{
			{AccountID: debit.ID, Direction: Debit, Amount: decimal.NewFromInt(amount)},
			{AccountID: credit.ID, Direction: Credit, Amount: decimal.NewFromInt(amount)},
		},
	})
}

func (f fixture) balance(t *testing.T, acc Account) decimal.Decimal {
	t.Helper()
	b, err := f.store.q.GetAccountBalance(context.Background(), acc.ID)
	if err != nil {
		t.Fatalf("balance of %s: %v", acc.Code, err)
	}
	return b
}

func TestPostUpdatesSpendableOnly(t *testing.T) {
	t.Parallel()
	f := newFixture(t)

	txID, err := f.post(t, f.hotWallet, f.available, 100)
	if err != nil {
		t.Fatalf("post: %v", err)
	}

	header, err := f.store.q.GetLedgerTransaction(context.Background(), txID)
	if err != nil {
		t.Fatalf("get header: %v", err)
	}
	if header.Status != string(StatusPosted) || !header.PostedAt.Valid {
		t.Fatalf("header status=%s posted_at valid=%v, want POSTED with posted_at", header.Status, header.PostedAt.Valid)
	}

	if got := f.balance(t, f.available); !got.Equal(decimal.NewFromInt(100)) {
		t.Fatalf("MERCHANT_AVAILABLE balance = %s, want 100", got)
	}
	if got := f.balance(t, f.hotWallet); !got.IsZero() {
		t.Fatalf("HOT_WALLET balance = %s, want 0 (REPORTING is not updated by posting)", got)
	}
}

func TestPostRejectsNegativeSpendableBalance(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)

	if _, err := f.post(t, f.hotWallet, f.available, 100); err != nil {
		t.Fatalf("fund: %v", err)
	}

	referenceID := uuid.Must(id.New())
	_, err := f.store.Post(ctx, Transaction{
		TxType:      TxTypeAdjustment,
		ReferenceID: uuid.NullUUID{UUID: referenceID, Valid: true},
		Lines: []Line{
			{AccountID: f.available.ID, Direction: Debit, Amount: decimal.NewFromInt(150)},
			{AccountID: f.hotWallet.ID, Direction: Credit, Amount: decimal.NewFromInt(150)},
		},
	})
	if err == nil {
		t.Fatal("post driving MERCHANT_AVAILABLE negative succeeded, want error")
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("post error = %v, want check_violation (23514)", err)
	}

	var headers int
	if err := testPool.QueryRow(ctx,
		`SELECT count(*) FROM ledger.ledger_transactions WHERE reference_id = $1`, referenceID,
	).Scan(&headers); err != nil {
		t.Fatalf("count headers: %v", err)
	}
	if headers != 0 {
		t.Fatalf("found %d headers for the rejected post, want 0", headers)
	}

	if got := f.balance(t, f.available); !got.Equal(decimal.NewFromInt(100)) {
		t.Fatalf("MERCHANT_AVAILABLE balance = %s, want 100", got)
	}
}

func TestInsertIntoPostedTransactionFails(t *testing.T) {
	t.Parallel()
	f := newFixture(t)

	txID, err := f.post(t, f.hotWallet, f.available, 100)
	if err != nil {
		t.Fatalf("post: %v", err)
	}

	_, err = sqlc.New(testPool).InsertJournalEntry(context.Background(), sqlc.InsertJournalEntryParams{
		LedgerTransactionID: txID,
		LedgerAccountID:     f.available.ID,
		Direction:           string(Credit),
		Amount:              decimal.NewFromInt(1),
	})
	if err == nil {
		t.Fatal("inserting a journal line into a POSTED transaction succeeded, want error")
	}
	if !strings.Contains(err.Error(), "is not DRAFT") {
		t.Fatalf("insert error = %v, want the DRAFT guard to reject it", err)
	}

	if got := f.balance(t, f.available); !got.Equal(decimal.NewFromInt(100)) {
		t.Fatalf("MERCHANT_AVAILABLE balance = %s, want 100", got)
	}
}

func TestInsertPostedHeaderFails(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	headerID := uuid.Must(id.New())
	_, err := testPool.Exec(ctx, `
		INSERT INTO ledger.ledger_transactions (id, tx_type, status, posted_at)
		VALUES ($1, 'ADJUSTMENT', 'POSTED', now())`, headerID)
	if err == nil {
		t.Fatal("inserting a POSTED header succeeded, want error")
	}
	if !strings.Contains(err.Error(), "must be inserted as DRAFT") {
		t.Fatalf("insert error = %v, want the DRAFT insert guard", err)
	}
}

func TestPostRejectsLinesFromAnotherTransaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	q := sqlc.New(testPool)

	txID := uuid.Must(id.New())
	if _, err := q.CreateLedgerTransaction(ctx, sqlc.CreateLedgerTransactionParams{
		ID:     txID,
		TxType: string(TxTypeAdjustment),
	}); err != nil {
		t.Fatalf("insert draft: %v", err)
	}
	for _, line := range []Line{
		{AccountID: f.hotWallet.ID, Direction: Debit, Amount: decimal.NewFromInt(10)},
		{AccountID: f.available.ID, Direction: Credit, Amount: decimal.NewFromInt(10)},
	} {
		if _, err := q.InsertJournalEntry(ctx, sqlc.InsertJournalEntryParams{
			LedgerTransactionID: txID,
			LedgerAccountID:     line.AccountID,
			Direction:           string(line.Direction),
			Amount:              line.Amount,
		}); err != nil {
			t.Fatalf("insert line: %v", err)
		}
	}

	err := q.PostLedgerTransaction(ctx, txID)
	if err == nil {
		t.Fatal("sealing lines inserted by another transaction succeeded, want error")
	}
	if !strings.Contains(err.Error(), "another transaction") {
		t.Fatalf("post error = %v, want the same-transaction guard", err)
	}

	header, err := q.GetLedgerTransaction(ctx, txID)
	if err != nil {
		t.Fatalf("get header: %v", err)
	}
	if header.Status != string(StatusDraft) {
		t.Fatalf("header status = %s, want DRAFT", header.Status)
	}
	if got := f.balance(t, f.available); !got.IsZero() {
		t.Fatalf("MERCHANT_AVAILABLE balance = %s, want 0", got)
	}
}

func TestJournalEntryAssetMustMatchAccount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)

	addr := make([]byte, 20)
	if _, err := rand.Read(addr); err != nil {
		t.Fatal(err)
	}
	chainID := int64(31337)
	contract := "0x" + hex.EncodeToString(addr)
	other, err := asset.Create(ctx, testPool, asset.NewAsset{
		Type:            asset.TypeERC20,
		ChainID:         &chainID,
		ContractAddress: &contract,
		Symbol:          "USDT",
		Decimals:        6,
	})
	if err != nil {
		t.Fatalf("create other asset: %v", err)
	}

	headerID := uuid.Must(id.New())
	if _, err := sqlc.New(testPool).CreateLedgerTransaction(ctx, sqlc.CreateLedgerTransactionParams{
		ID:     headerID,
		TxType: string(TxTypeAdjustment),
	}); err != nil {
		t.Fatalf("insert draft: %v", err)
	}

	_, err = testPool.Exec(ctx, `
		INSERT INTO ledger.journal_entries (ledger_transaction_id, ledger_account_id, asset_id, direction, amount)
		VALUES ($1, $2, $3, 'DEBIT', 1)`, headerID, f.available.ID, other.ID)
	if err == nil {
		t.Fatal("journal line with another asset succeeded, want error")
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("insert error = %v, want foreign_key_violation (23503)", err)
	}
}

func TestJournalEntryTxXidFollowsInsertingTransaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)

	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	headerID := uuid.Must(id.New())
	if _, err := tx.Exec(ctx, `
		INSERT INTO ledger.ledger_transactions (id, tx_type)
		VALUES ($1, 'ADJUSTMENT')`, headerID); err != nil {
		t.Fatalf("insert draft: %v", err)
	}

	var got, current string
	if err := tx.QueryRow(ctx, `
		INSERT INTO ledger.journal_entries (
			ledger_transaction_id, ledger_account_id, asset_id, direction, amount, tx_xid)
		SELECT $1, la.id, la.asset_id, 'DEBIT', 1, '1'::xid8
		FROM ledger.ledger_accounts la
		WHERE la.id = $2
		RETURNING tx_xid::text, pg_current_xact_id()::text
	`, headerID, f.available.ID).Scan(&got, &current); err != nil {
		t.Fatalf("insert line: %v", err)
	}
	if got != current {
		t.Fatalf("tx_xid = %s, want the inserting transaction %s", got, current)
	}
}
