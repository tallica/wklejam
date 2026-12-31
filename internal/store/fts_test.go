package store

import (
	"bytes"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
)

// indexHolds reports whether the search index still stores word, matched by
// a query or not.
func indexHolds(t *testing.T, db *sql.DB, word string) bool {
	t.Helper()
	rows, err := db.QueryContext(t.Context(), "SELECT block FROM items_fts_data")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		var block []byte
		if err := rows.Scan(&block); err != nil {
			t.Fatal(err)
		}
		found = found || bytes.Contains(block, []byte(word))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return found
}

func TestRemovedWordsLeaveTheIndex(t *testing.T) {
	for _, tc := range []struct {
		name   string
		remove func(s *Store, id string) error
	}{
		{"delete", func(s *Store, id string) error { return s.SoftDelete(t.Context(), id) }},
		{"edit", func(s *Store, id string) error { return s.SetText(t.Context(), id, "replaced") }},
		{"prune", func(s *Store, _ string) error {
			_, err := s.Prune(t.Context(), 1)
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			s, c := openPlainTest(t, dir)
			it := addText(t, s, "xylophone")
			c.advance(time.Second)
			addText(t, s, "other")
			if !indexHolds(t, s.db, "xylophone") || !bytes.Contains(dbBytes(t, s, dir), []byte("xylophone")) {
				t.Fatal("the word is not in the index and the file to begin with")
			}
			if err := tc.remove(s, it.ID); err != nil {
				t.Fatal(err)
			}
			if indexHolds(t, s.db, "xylophone") {
				t.Error("the index still holds the removed word")
			}
			if bytes.Contains(dbBytes(t, s, dir), []byte("xylophone")) {
				t.Error("the removed word is still in the database file")
			}
		})
	}
}

// TestMigrateClearsRemovedWords upgrades a schema 6 history whose index still
// holds a deleted item's word: the word goes, and what is kept stays searchable.
func TestMigrateClearsRemovedWords(t *testing.T) {
	dir := t.TempDir()
	// Plaintext, so that the word can be looked for in the file too.
	db, err := driver.Open(dsn(filepath.Join(dir, dbName), nil), connect(nil))
	if err != nil {
		t.Fatal(err)
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	qs := make([]string, 0, 9)
	for _, name := range names[:6] {
		q, err := migrations.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		qs = append(qs, string(q))
	}
	qs = append(qs, "PRAGMA user_version = 6",
		`INSERT INTO items (id, kind, text, hash, created_at, used_at, updated_at)
			VALUES ('i1', 'text', 'harmonica', 'h1', 1, 1, 1), ('i2', 'text', 'kept words', 'h2', 1, 1, 1)`,
		"UPDATE items SET text = '', hash = NULL, deleted_at = 2 WHERE id = 'i1'")
	for _, q := range qs {
		if _, err := db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	if !indexHolds(t, db, "harmonica") {
		t.Fatal("the old index does not hold the deleted word")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s, _ := openPlainTest(t, dir)
	if indexHolds(t, s.db, "harmonica") {
		t.Error("the index still holds the deleted word")
	}
	if bytes.Contains(dbBytes(t, s, dir), []byte("harmonica")) {
		t.Error("the deleted word is still in the database file")
	}
	found, err := s.Search(t.Context(), "kept", "", 0)
	if err != nil || len(found) != 1 {
		t.Errorf("search = %v, %v; want the kept item", found, err)
	}
	if _, err := s.db.ExecContext(t.Context(),
		"INSERT INTO items_fts (items_fts, rank) VALUES ('integrity-check', 1)"); err != nil {
		t.Errorf("integrity check: %v", err)
	}
}
