// Package keystore keeps the database key in the macOS login Keychain.
package keystore

import (
	"context"
	"errors"
)

// The Keychain item: a generic password under this service and account,
// shown in Keychain Access under Label.
const (
	Service = "pl.tallica.wklejam"
	Account = "database"
	Label   = "Wklejam"
)

var (
	ErrNotFound = errors.New("no key in the keychain")
	ErrDenied   = errors.New("keychain access was refused")
)

// Keychain holds one key. Get returns ErrNotFound only when the item is
// absent; a refused prompt is ErrDenied, and any other failure is its own
// error, so that neither is mistaken for a missing key.
type Keychain interface {
	Get(ctx context.Context) ([]byte, error)
	Create(ctx context.Context, key []byte) error
}
