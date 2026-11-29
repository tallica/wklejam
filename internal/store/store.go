// Package store keeps clipboard items, labels and settings in a SQLite
// database, with an FTS5 index for search and image files beside it.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
	"github.com/ncruces/go-sqlite3/ext/fts5"
)

const (
	dbName    = "wklejam.db"
	imagesDir = "images"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrEmptyName = errors.New("label name is empty")
	ErrNameTaken = errors.New("label name is taken")
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db  *sql.DB
	dir string
	now func() time.Time
}

// Open opens or creates the database in dir and brings its schema up to date.
func Open(ctx context.Context, dir string) (*Store, error) {
	if err := os.MkdirAll(ImagesDir(dir), 0o700); err != nil {
		return nil, err
	}
	// secure_delete zeroes freed pages; temp_store keeps temporary tables and
	// indices off the disk.
	q := url.Values{"_pragma": {
		"busy_timeout(5000)",
		"journal_mode(WAL)",
		"foreign_keys(1)",
		"secure_delete(1)",
		"temp_store(memory)",
	}}
	dsn := (&url.URL{Scheme: "file", Path: filepath.Join(dir, dbName), RawQuery: q.Encode()}).String()
	// FTS5 is an extension in this driver, loaded on each new connection.
	db, err := driver.Open(dsn, fts5.Register)
	if err != nil {
		return nil, err
	}
	// One connection: SQLite has one writer anyway, and the pragmas above are
	// per connection.
	db.SetMaxOpenConns(1)
	s := &Store{db: db, dir: dir, now: time.Now}
	if err := s.migrate(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

// ImagesDir is where a store opened on dir keeps its image files.
func ImagesDir(dir string) string { return filepath.Join(dir, imagesDir) }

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

// Purge removes items and labels deleted more than olderThan ago, for good.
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
	return int(n), err
}
