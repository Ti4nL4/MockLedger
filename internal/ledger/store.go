package ledger

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/Ti4nL4/MockLedger/internal/db/sqlc"
	"github.com/Ti4nL4/MockLedger/internal/id"
)

var (
	ErrUnknownAccountCode = errors.New("ledger: account code is not in ChartOfAccounts")
	ErrMerchantAccount    = errors.New("ledger: merchant account codes are opened with OpenMerchantAccounts")
	ErrInactiveAsset      = errors.New("ledger: asset is not active")
	ErrInvalidLine        = errors.New("ledger: invalid journal line")
	ErrUnknownAccount     = errors.New("ledger: ledger account does not exist")
)

type Account struct {
	ID         uuid.UUID
	AssetID    uuid.UUID
	Code       AccountCode
	Class      AccountClass
	Projection ProjectionClass
	MerchantID uuid.NullUUID
}

// Line is one journal line. The asset is taken from the referenced ledger account.
type Line struct {
	AccountID uuid.UUID
	Direction Direction
	Amount    decimal.Decimal // non-negative integer in base units
}

type Transaction struct {
	TxType               TxType
	ReferenceType        *string
	ReferenceID          uuid.NullUUID
	EffectiveBlockNumber *int64
	Lines                []Line
}

// Store writes the ledger through the sqlc queries. Every write runs in one short
// pgx transaction and never performs RPC or HTTP calls while it is open.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlc.New(pool)}
}

func (s *Store) CreateMerchant(ctx context.Context, defaultFeeBps int32) (uuid.UUID, error) {
	merchantID, err := id.New()
	if err != nil {
		return uuid.Nil, fmt.Errorf("ledger: new merchant id: %w", err)
	}
	m, err := s.q.CreateMerchant(ctx, sqlc.CreateMerchantParams{
		ID:            merchantID,
		DefaultFeeBps: defaultFeeBps,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("ledger: create merchant: %w", err)
	}
	return m.ID, nil
}

// OpenMerchantAccounts opens the MerchantAccountSet for one merchant and one active asset.
func (s *Store) OpenMerchantAccounts(ctx context.Context, merchantID, assetID uuid.UUID) (map[AccountCode]Account, error) {
	accounts := make(map[AccountCode]Account, len(MerchantAccountSet))
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := requireActiveAsset(ctx, q, assetID); err != nil {
			return err
		}
		for _, code := range MerchantAccountSet {
			acc, err := openAccount(ctx, q, code, assetID, uuid.NullUUID{UUID: merchantID, Valid: true})
			if err != nil {
				return err
			}
			accounts[code] = acc
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return accounts, nil
}

// OpenAccount opens a platform account (merchant_id NULL) for code and asset.
func (s *Store) OpenAccount(ctx context.Context, code AccountCode, assetID uuid.UUID) (Account, error) {
	for _, mc := range MerchantAccountSet {
		if code == mc {
			return Account{}, fmt.Errorf("%w: %s", ErrMerchantAccount, code)
		}
	}
	var acc Account
	err := s.inTx(ctx, func(q *sqlc.Queries) error {
		if err := requireActiveAsset(ctx, q, assetID); err != nil {
			return err
		}
		var err error
		acc, err = openAccount(ctx, q, code, assetID, uuid.NullUUID{})
		return err
	})
	return acc, err
}

// Post inserts a DRAFT header and its lines, then seals it with
// ledger.post_ledger_transaction, all in one DB transaction. Any failure, including
// fewer than two lines, unbalanced lines or a negative spendable balance, rolls the
// whole transaction back.
func (s *Store) Post(ctx context.Context, t Transaction) (uuid.UUID, error) {
	if t.TxType == "" {
		return uuid.Nil, fmt.Errorf("%w: tx_type is required", ErrInvalidLine)
	}
	for i, l := range t.Lines {
		if err := l.validate(); err != nil {
			return uuid.Nil, fmt.Errorf("line %d: %w", i, err)
		}
	}

	txID, err := id.New()
	if err != nil {
		return uuid.Nil, fmt.Errorf("ledger: new transaction id: %w", err)
	}
	err = s.inTx(ctx, func(q *sqlc.Queries) error {
		var err error
		txID, err = q.CreateLedgerTransaction(ctx, sqlc.CreateLedgerTransactionParams{
			ID:                   txID,
			TxType:               string(t.TxType),
			ReferenceType:        t.ReferenceType,
			ReferenceID:          t.ReferenceID,
			EffectiveBlockNumber: t.EffectiveBlockNumber,
		})
		if err != nil {
			return fmt.Errorf("ledger: insert draft: %w", err)
		}

		for i, l := range t.Lines {
			_, err := q.InsertJournalEntry(ctx, sqlc.InsertJournalEntryParams{
				LedgerTransactionID: txID,
				LedgerAccountID:     l.AccountID,
				Direction:           string(l.Direction),
				Amount:              l.Amount,
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("line %d: %w: %s", i, ErrUnknownAccount, l.AccountID)
			}
			if err != nil {
				return fmt.Errorf("ledger: insert line %d: %w", i, err)
			}
		}

		if err := q.PostLedgerTransaction(ctx, txID); err != nil {
			return fmt.Errorf("ledger: post %s: %w", txID, err)
		}
		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	return txID, nil
}

func (l Line) validate() error {
	if l.Direction != Debit && l.Direction != Credit {
		return fmt.Errorf("%w: direction %q", ErrInvalidLine, l.Direction)
	}
	if l.Amount.IsNegative() {
		return fmt.Errorf("%w: amount %s is negative", ErrInvalidLine, l.Amount)
	}
	// NUMERIC(78,0) would silently round a fractional amount.
	if !l.Amount.Equal(l.Amount.Truncate(0)) {
		return fmt.Errorf("%w: amount %s is not an integer number of base units", ErrInvalidLine, l.Amount)
	}
	return nil
}

func (s *Store) inTx(ctx context.Context, fn func(q *sqlc.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("ledger: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("ledger: commit: %w", err)
	}
	return nil
}

func requireActiveAsset(ctx context.Context, q *sqlc.Queries, assetID uuid.UUID) error {
	a, err := q.GetAsset(ctx, assetID)
	if err != nil {
		return fmt.Errorf("ledger: get asset %s: %w", assetID, err)
	}
	if !a.IsActive {
		return fmt.Errorf("%w: %s", ErrInactiveAsset, assetID)
	}
	return nil
}

func openAccount(ctx context.Context, q *sqlc.Queries, code AccountCode, assetID uuid.UUID, merchantID uuid.NullUUID) (Account, error) {
	spec, ok := ChartOfAccounts[code]
	if !ok {
		return Account{}, fmt.Errorf("%w: %q", ErrUnknownAccountCode, code)
	}
	accountID, err := id.New()
	if err != nil {
		return Account{}, fmt.Errorf("ledger: new account id: %w", err)
	}
	row, err := q.CreateLedgerAccount(ctx, sqlc.CreateLedgerAccountParams{
		ID:              accountID,
		AssetID:         assetID,
		AccountCode:     string(code),
		AccountClass:    string(spec.Class),
		ProjectionClass: string(spec.Projection),
		MerchantID:      merchantID,
	})
	if err != nil {
		return Account{}, fmt.Errorf("ledger: open account %s: %w", code, err)
	}
	return Account{
		ID:         row.ID,
		AssetID:    row.AssetID,
		Code:       AccountCode(row.AccountCode),
		Class:      AccountClass(row.AccountClass),
		Projection: ProjectionClass(row.ProjectionClass),
		MerchantID: row.MerchantID,
	}, nil
}
