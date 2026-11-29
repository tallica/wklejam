package store

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/tallica/wklejam/internal/keystore"
)

// KeySize is the length of the database key in bytes.
const KeySize = 32

// Action is what the caller of Prepare does next with the database file.
type Action int

const (
	// OpenFresh: there is no database yet; create one with the key.
	OpenFresh Action = iota + 1
	// OpenExisting: a database and its key.
	OpenExisting
	// SetAside: a database whose key is gone; a new key was stored.
	SetAside
)

// Prepared is the database key and what to do with it.
type Prepared struct {
	Key    []byte
	Action Action
}

// Prepare reads the database key from kc, or makes and stores one when kc has
// none, and says what to do with the database file in dir. It changes no file:
// on an error, including a refused Keychain prompt, the data is as it was.
func Prepare(ctx context.Context, dir string, kc keystore.Keychain) (Prepared, error) {
	found, err := hasHistory(filepath.Join(dir, dbName))
	if err != nil {
		return Prepared{}, err
	}
	key, err := kc.Get(ctx)
	switch {
	case err == nil:
		// Never replaced: the item may be recoverable, and a Create would
		// fail as a duplicate anyway.
		if len(key) != KeySize {
			return Prepared{}, fmt.Errorf(
				"the Keychain item %q (account %q) holds %d bytes, not a %d-byte key: "+
					"restore the right item, or delete it in Keychain Access to start a new history",
				keystore.Service, keystore.Account, len(key), KeySize)
		}
		if found {
			return Prepared{Key: key, Action: OpenExisting}, nil
		}
		return Prepared{Key: key, Action: OpenFresh}, nil
	case errors.Is(err, keystore.ErrNotFound):
		key = make([]byte, KeySize)
		if _, err := rand.Read(key); err != nil {
			return Prepared{}, err
		}
		if err := kc.Create(ctx, key); err != nil {
			return Prepared{}, fmt.Errorf("store a new database key: %w", err)
		}
		if found {
			return Prepared{Key: key, Action: SetAside}, nil
		}
		return Prepared{Key: key, Action: OpenFresh}, nil
	default:
		return Prepared{}, fmt.Errorf("read the database key: %w", err)
	}
}

// hasHistory is false for a missing or empty file.
func hasHistory(path string) (bool, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer f.Close()
	n, err := f.Read(make([]byte, 1))
	if errors.Is(err, io.EOF) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read the database: %w", err)
	}
	return n > 0, nil
}
