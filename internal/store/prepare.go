package store

import (
	"bytes"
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
	// OpenExisting: an encrypted database and the Keychain's key for it.
	OpenExisting
	// Convert: a plaintext database, to be encrypted with the key.
	Convert
	// SetAside: an encrypted database whose key is gone; a new key was
	// stored, so move the old file aside and open a fresh one.
	SetAside
)

// Prepared is the database key and what to do with it.
type Prepared struct {
	Key    []byte
	Action Action
}

type dbFile int

const (
	dbNone dbFile = iota
	dbPlain
	dbEncrypted
)

var sqliteHeader = []byte("SQLite format 3\x00")

// The decision table: what each database file calls for when the Keychain had
// its key, and when a new key had to be made.
var (
	withKey    = [...]Action{dbNone: OpenFresh, dbPlain: Convert, dbEncrypted: OpenExisting}
	withNewKey = [...]Action{dbNone: OpenFresh, dbPlain: Convert, dbEncrypted: SetAside}
)

// Prepare reads the database key from kc, or makes and stores one when kc has
// none, and says what to do with the database file in dir. It changes no file:
// on an error, including a refused Keychain prompt, the data is as it was.
func Prepare(ctx context.Context, dir string, kc keystore.Keychain) (Prepared, error) {
	file, err := inspect(filepath.Join(dir, dbName))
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
		return Prepared{Key: key, Action: withKey[file]}, nil
	case errors.Is(err, keystore.ErrNotFound):
		key = make([]byte, KeySize)
		if _, err := rand.Read(key); err != nil {
			return Prepared{}, err
		}
		if err := kc.Create(ctx, key); err != nil {
			return Prepared{}, fmt.Errorf("store a new database key: %w", err)
		}
		return Prepared{Key: key, Action: withNewKey[file]}, nil
	default:
		return Prepared{}, fmt.Errorf("read the database key: %w", err)
	}
}

// inspect tells a plaintext database from an encrypted one by its header. A
// missing or empty file is none; anything else without the SQLite header is
// taken as encrypted.
func inspect(path string) (dbFile, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return dbNone, nil
	}
	if err != nil {
		return 0, err
	}
	defer f.Close()
	header := make([]byte, len(sqliteHeader))
	n, err := io.ReadFull(f, header)
	switch {
	case n == 0 && errors.Is(err, io.EOF):
		return dbNone, nil
	case errors.Is(err, io.ErrUnexpectedEOF):
		return dbEncrypted, nil
	case err != nil:
		return 0, fmt.Errorf("read the database header: %w", err)
	case bytes.Equal(header, sqliteHeader):
		return dbPlain, nil
	default:
		return dbEncrypted, nil
	}
}
