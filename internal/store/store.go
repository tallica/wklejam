// Package store keeps clipboard items, labels and settings in an encrypted
// SQLite database, with an FTS5 index for search and image files beside it.
package store

import (
	"context"
	"crypto/cipher"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
	"github.com/ncruces/go-sqlite3/ext/fts5"
	_ "github.com/ncruces/go-sqlite3/vfs/adiantum"
)

const (
	dbName    = "wklejam.db"
	imagesDir = "images"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrEmptyName = errors.New("label name is empty")
	ErrNameTaken = errors.New("label name is taken")
	ErrDuplicate = errors.New("a card with this text already exists")
	ErrNotText   = errors.New("only a text card can be edited")
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db      *sql.DB
	dir     string
	hashKey []byte
	images  cipher.AEAD
	now     func() time.Time
}

// ErrWrongKey means the database file did not decrypt with the key given.
var ErrWrongKey = errors.New("the database key does not open this history")

// Open opens or creates the database in dir, encrypted with key, and brings
// its schema up to date. A key that does not decrypt the file is ErrWrongKey,
// and leaves the file as it was.
func Open(ctx context.Context, dir string, key []byte) (*Store, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("database key is %d bytes, want %d", len(key), KeySize)
	}
	return open(ctx, dir, key, key)
}

// open opens the database in dir, encrypted when key is set and plaintext when
// it is nil. The hash and image subkeys come from master.
func open(ctx context.Context, dir string, key, master []byte) (*Store, error) {
	hashKey, err := subkey(master, hashInfo)
	if err != nil {
		return nil, err
	}
	imageKey, err := subkey(master, imageInfo)
	if err != nil {
		return nil, err
	}
	images, err := imageCipher(imageKey)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, dbName)
	if key != nil {
		if err := checkKey(ctx, path, key); err != nil {
			return nil, err
		}
	}
	db, err := driver.Open(dsn(path, key), connect(key))
	if err != nil {
		return nil, err
	}
	// One connection: SQLite has one writer anyway, and the pragmas are per
	// connection.
	db.SetMaxOpenConns(1)
	s := &Store{db: db, dir: dir, hashKey: hashKey, images: images, now: time.Now}
	if err := s.setUp(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return s, nil
}

// checkKey opens the file immutable: a read-write connection that cannot
// decrypt the -wal truncates it on close.
func checkKey(ctx context.Context, path string, key []byte) error {
	found, err := hasHistory(path)
	if err != nil || !found {
		return err
	}
	db, err := driver.Open(dsn(path, key, "immutable=1"), func(c *sqlite3.Conn) error {
		return c.Exec(hexkey(key))
	})
	if err != nil {
		return err
	}
	var n int
	err = db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&n)
	if errors.Is(err, sqlite3.NOTADB) {
		err = fmt.Errorf("%w: %w", ErrWrongKey, err)
	}
	return errors.Join(err, db.Close())
}

func (s *Store) setUp(ctx context.Context) error {
	// The first statement opens the file and reads its header, which is where
	// a wrong key fails, before anything is written.
	if err := s.canary(ctx, "PRAGMA user_version"); err != nil {
		return err
	}
	images := filepath.Join(s.dir, imagesDir)
	if err := os.MkdirAll(images, 0o700); err != nil {
		return err
	}
	if err := removeTemps(images); err != nil {
		return err
	}
	if err := s.migrate(ctx); err != nil {
		return err
	}
	return s.canary(ctx, "SELECT count(*) FROM items")
}

func (s *Store) canary(ctx context.Context, query string) error {
	var n int
	err := s.db.QueryRowContext(ctx, query).Scan(&n)
	if errors.Is(err, sqlite3.NOTADB) {
		return fmt.Errorf("%w: %w", ErrWrongKey, err)
	}
	return err
}

// dsn is the driver's URI for the database at path, through the encrypting
// VFS when there is a key.
func dsn(path string, key []byte, params ...string) string {
	q := url.Values{}
	if key != nil {
		q.Set("vfs", "adiantum")
	}
	for _, p := range params {
		name, value, _ := strings.Cut(p, "=")
		q.Set(name, value)
	}
	return (&url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}).String()
}

// connect sets up each new connection. The key is set by PRAGMA, not in the
// DSN, so that it is not part of the filename SQLite and the VFS can read
// back; it comes first because the VFS reads nothing before it. secure_delete
// zeroes freed pages; temp_store keeps temporary tables and indices off the
// disk, where the VFS would encrypt them with random keys.
func connect(key []byte) func(*sqlite3.Conn) error {
	pragmas := []string{
		"PRAGMA busy_timeout = 5000",
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = 1",
		"PRAGMA secure_delete = 1",
		"PRAGMA temp_store = memory",
	}
	if key != nil {
		pragmas = slices.Insert(pragmas, 0, hexkey(key))
	}
	return func(c *sqlite3.Conn) error {
		for _, p := range pragmas {
			if err := c.Exec(p); err != nil {
				return err
			}
		}
		// FTS5 is an extension in this driver, loaded on each new connection.
		return fts5.Register(c)
	}
}

func hexkey(key []byte) string { return "PRAGMA hexkey = '" + hex.EncodeToString(key) + "'" }

func (s *Store) Close() error { return s.db.Close() }

// migrate applies each migrations/NNN_*.sql above PRAGMA user_version, in
// order, each in its own transaction.
func (s *Store) migrate(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	if version > len(names) {
		return fmt.Errorf("database schema %d is newer than this app's %d", version, len(names))
	}
	for i, name := range names {
		n, err := strconv.Atoi(strings.SplitN(filepath.Base(name), "_", 2)[0])
		if err != nil || n != i+1 {
			return fmt.Errorf("migration %s is out of sequence", name)
		}
		if n <= version {
			continue
		}
		body, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		err = s.tx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(body)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", n))
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	return nil
}

func (s *Store) tx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

func (s *Store) nowMilli() int64 { return s.now().UnixMilli() }

// Setting returns a setting's value; the defaults are inserted by the first
// migration, so an unknown key is ErrNotFound.
func (s *Store) Setting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("setting %q: %w", key, ErrNotFound)
	}
	return value, err
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value",
		key, value)
	return err
}

// Purge removes items and labels deleted more than olderThan ago, for good, and
// returns how many. Image files first found without an item as long ago go too.
func (s *Store) Purge(ctx context.Context, olderThan time.Duration) (int, error) {
	cutoff := s.now().Add(-olderThan).UnixMilli()
	var n int64
	err := s.tx(ctx, func(tx *sql.Tx) error {
		for _, table := range []string{"items", "labels"} {
			res, err := tx.ExecContext(ctx,
				"DELETE FROM "+table+" WHERE deleted_at IS NOT NULL AND deleted_at < ?", cutoff)
			if err != nil {
				return err
			}
			rows, err := res.RowsAffected()
			if err != nil {
				return err
			}
			n += rows
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return int(n), s.removeOrphans(ctx, cutoff)
}
