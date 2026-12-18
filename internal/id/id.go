// Package id generates the UUID version 7 values stored as business ids.
// The database does not assign them; every insert supplies the value from New.
package id

import "github.com/google/uuid"

// New returns a UUID version 7.
func New() (uuid.UUID, error) {
	return uuid.NewV7()
}
