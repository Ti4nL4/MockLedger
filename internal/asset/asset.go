// Package asset implements the Asset Registry. Financial tables reference assets by
// asset_id, never by symbol. EVM addresses are stored lowercase; EIP-55 is display-only.
package asset

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/Ti4nL4/MockLedger/internal/db/sqlc"
	"github.com/Ti4nL4/MockLedger/internal/id"
)

type Type string

const (
	TypeERC20   Type = "ERC20"
	TypeNative  Type = "NATIVE"
	TypeFiatSim Type = "FIAT_SIM"
)

type Asset struct {
	ID              uuid.UUID
	Type            Type
	ChainID         *int64  // required for ERC20 / NATIVE
	ContractAddress *string // required for ERC20, lowercase
	CurrencyCode    *string // required for FIAT_SIM (ISO 4217)
	Symbol          string
	Decimals        int16
	IsActive        bool
}

// NewAsset is the input to Create. Exactly the fields required by Type must be set,
// mirroring chk_asset_type_fields.
type NewAsset struct {
	Type            Type
	ChainID         *int64
	ContractAddress *string
	CurrencyCode    *string
	Symbol          string
	Decimals        int16
}

var ErrInvalidAsset = errors.New("asset: invalid asset")

// Create validates in against chk_asset_type_fields, lowercases the contract address
// and inserts the asset.
func Create(ctx context.Context, db sqlc.DBTX, in NewAsset) (Asset, error) {
	if err := in.validate(); err != nil {
		return Asset{}, err
	}

	var contract *string
	if in.ContractAddress != nil {
		lower := strings.ToLower(*in.ContractAddress)
		contract = &lower
	}

	assetID, err := id.New()
	if err != nil {
		return Asset{}, fmt.Errorf("asset: new id: %w", err)
	}

	row, err := sqlc.New(db).CreateAsset(ctx, sqlc.CreateAssetParams{
		AssetID:         assetID,
		AssetType:       string(in.Type),
		ChainID:         in.ChainID,
		ContractAddress: contract,
		CurrencyCode:    in.CurrencyCode,
		Symbol:          in.Symbol,
		Decimals:        in.Decimals,
	})
	if err != nil {
		return Asset{}, fmt.Errorf("asset: create: %w", err)
	}
	return fromRow(row), nil
}

func (in NewAsset) validate() error {
	if in.Symbol == "" {
		return fmt.Errorf("%w: symbol is required", ErrInvalidAsset)
	}
	if in.Decimals < 0 {
		return fmt.Errorf("%w: decimals must be >= 0", ErrInvalidAsset)
	}

	hasChain := in.ChainID != nil
	hasContract := in.ContractAddress != nil && *in.ContractAddress != ""
	hasCurrency := in.CurrencyCode != nil && *in.CurrencyCode != ""

	switch in.Type {
	case TypeERC20:
		if !hasChain || !hasContract || in.CurrencyCode != nil {
			return fmt.Errorf("%w: ERC20 requires chain_id and contract_address, and no currency_code", ErrInvalidAsset)
		}
	case TypeNative:
		if !hasChain || in.ContractAddress != nil || in.CurrencyCode != nil {
			return fmt.Errorf("%w: NATIVE requires chain_id, and no contract_address or currency_code", ErrInvalidAsset)
		}
	case TypeFiatSim:
		if hasChain || in.ContractAddress != nil || !hasCurrency {
			return fmt.Errorf("%w: FIAT_SIM requires currency_code, and no chain_id or contract_address", ErrInvalidAsset)
		}
	default:
		return fmt.Errorf("%w: unknown asset type %q", ErrInvalidAsset, in.Type)
	}
	return nil
}

func fromRow(row sqlc.LedgerAsset) Asset {
	return Asset{
		ID:              row.AssetID,
		Type:            Type(row.AssetType),
		ChainID:         row.ChainID,
		ContractAddress: row.ContractAddress,
		CurrencyCode:    row.CurrencyCode,
		Symbol:          row.Symbol,
		Decimals:        row.Decimals,
		IsActive:        row.IsActive,
	}
}
