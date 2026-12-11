// Package asset implements the Asset Registry. Financial tables reference assets by
// asset_id, never by symbol. EVM addresses are stored lowercase; EIP-55 is display-only.
package asset

import "github.com/google/uuid"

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
