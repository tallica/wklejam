package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"uuid"
)

type Kind string

const (
	KindText  Kind = "text"
	KindImage Kind = "image"
	KindFiles Kind = "files" // Text holds the file paths, one per line
)

type Item struct {
	ID           string
	Kind         Kind
	Text         string
	ImageName    string // the image file's name, for ReadImage; empty for text
	Width        int
	Height       int
	SourceApp    string
	SourceBundle string
	Title        string
	Language     string
	Pinned       bool
	Formatted    bool // RTF or HTML is kept with the text, for ReadRich
	LabelIDs     []string
	CreatedAt    time.Time
	UsedAt       time.Time
	UpdatedAt    time.Time
}

// Clip is a new capture: Text for KindText and KindFiles, PNG with its size for
// KindImage. RTF and HTML, the text's formatting, are kept for KindText only.
type Clip struct {
	Kind         Kind
	Text         string
	RTF          []byte
	HTML         []byte
	PNG          []byte
	Width        int
	Height       int
	SourceApp    string
	SourceBundle string
}

const itemColumns = `items.id, kind, items.text, blob_path, width, height, source_app, source_bundle, items.title,
	language, pinned, items.rtf IS NOT NULL OR items.html IS NOT NULL, created_at, used_at, updated_at,
	(SELECT group_concat(label_id) FROM item_labels WHERE item_id = items.id)`

// UpsertItem stores c, or when the same content is already kept, moves that
// item to the top by bumping its used_at.
func (s *Store) UpsertItem(ctx context.Context, c Clip) (Item, error) {
	var content []byte
	switch c.Kind {
	case KindText, KindFiles:
		content = []byte(c.Text)
	case KindImage:
		content = c.PNG
	default:
		return Item{}, fmt.Errorf("unknown item kind %q", c.Kind)
	}
	if len(content) == 0 {
		return Item{}, fmt.Errorf("empty %s item", c.Kind)
	}
	hash := s.hash(c.Kind, content)
	now := s.nowMilli()
	var rtf, html any
	if c.Kind == KindText {
		rtf, html = blobOrNull(c.RTF), blobOrNull(c.HTML)
	}
	formatted := rtf != nil || html != nil

	var id, written string
	err := s.tx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, "SELECT id FROM items WHERE hash = ?", hash).Scan(&id)
		if err == nil {
			// A plain repeat keeps the formatting: lost formatting cannot be got back.
			_, err = tx.ExecContext(ctx, `UPDATE items SET used_at = ?, updated_at = ?,
				source_app = coalesce(nullif(?, ''), source_app),
				source_bundle = coalesce(nullif(?, ''), source_bundle),
				rtf = CASE WHEN ? THEN ? ELSE rtf END,
				html = CASE WHEN ? THEN ? ELSE html END WHERE id = ?`,
				now, now, c.SourceApp, c.SourceBundle, formatted, rtf, formatted, html, id)
			return err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		id = uuid.NewV4().String()
		var blob string
		if c.Kind == KindImage {
			name := id + imageExt
			if err := s.writeImage(name, c.PNG); err != nil {
				return err
			}
			blob = filepath.Join(imagesDir, name)
			written = blob
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO items
			(id, kind, text, rtf, html, blob_path, width, height, hash, source_app, source_bundle,
				created_at, used_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, c.Kind, c.Text, rtf, html, blob, c.Width, c.Height, hash, c.SourceApp, c.SourceBundle,
			now, now, now)
		return err
	})
	if err != nil {
		if written != "" {
			err = errors.Join(err, s.removeBlob(written))
		}
		return Item{}, err
	}
	return s.Get(ctx, id)
}

// blobOrNull makes an empty representation NULL, so Formatted means bytes are kept.
func blobOrNull(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

// ReadRich returns an item's RTF and HTML, each nil when none is kept.
func (s *Store) ReadRich(ctx context.Context, id string) (rtf, html []byte, err error) {
	err = s.db.QueryRowContext(ctx,
		"SELECT rtf, html FROM items WHERE id = ? AND deleted_at IS NULL", id).Scan(&rtf, &html)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, fmt.Errorf("item %s: %w", id, ErrNotFound)
	}
	if err != nil {
		return nil, nil, err
	}
	return rtf, html, nil
}

func (s *Store) Get(ctx context.Context, id string) (Item, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT "+itemColumns+" FROM items WHERE id = ? AND deleted_at IS NULL", id)
	it, err := s.scanItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, fmt.Errorf("item %s: %w", id, ErrNotFound)
	}
	return it, err
}

// List returns live items newest first by used_at, only those under labelID
// unless it is empty, and at most limit of them unless limit is 0 or less.
// The slices it returns, LabelIDs too, are empty rather than nil.
func (s *Store) List(ctx context.Context, labelID string, limit int) ([]Item, error) {
	return s.queryItems(ctx, "SELECT "+itemColumns+` FROM items
		WHERE deleted_at IS NULL AND `+labelFilter+`
		ORDER BY used_at DESC LIMIT ?`, labelID, labelID, sqlLimit(limit))
}

// Search matches each word of query as a prefix of a word in an item's text
// or title, best match first, filtered and limited as List is. A query with
// no letters or digits matches everything, as an empty one does.
func (s *Store) Search(ctx context.Context, query, labelID string, limit int) ([]Item, error) {
	match := ftsQuery(query)
	if match == "" {
		return s.List(ctx, labelID, limit)
	}
	return s.queryItems(ctx, "SELECT "+itemColumns+` FROM items_fts
		JOIN items ON items.seq = items_fts.rowid
		WHERE items_fts MATCH ? AND deleted_at IS NULL AND `+labelFilter+`
		ORDER BY bm25(items_fts), used_at DESC LIMIT ?`, match, labelID, labelID, sqlLimit(limit))
}

const labelFilter = `(? = '' OR EXISTS
	(SELECT 1 FROM item_labels WHERE item_id = items.id AND label_id = ?))`

// ftsQuery quotes each term as an FTS5 string, so that no character in it is
// read as query syntax, and makes it a prefix match.
func ftsQuery(query string) string {
	var terms []string
	for f := range strings.FieldsSeq(query) {
		if !strings.ContainsFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) {
			continue
		}
		terms = append(terms, `"`+strings.ReplaceAll(f, `"`, `""`)+`"*`)
	}
	return strings.Join(terms, " ")
}

func sqlLimit(limit int) int {
	if limit <= 0 {
		return -1
	}
	return limit
}

// Touch moves an item to the top by bumping its used_at, as a repeat copy does.
func (s *Store) Touch(ctx context.Context, id string) error {
	return s.updateItem(ctx, id, "used_at = ?", s.nowMilli())
}

func (s *Store) SetPinned(ctx context.Context, id string, pinned bool) error {
	return s.updateItem(ctx, id, "pinned = ?", pinned)
}

// SaveSnippet gives an item its text, a title and a language for highlighting,
// and pins it so pruning keeps it. A changed text is replaced as SetText does.
func (s *Store) SaveSnippet(ctx context.Context, id, text, title, language string) error {
	title, language = strings.TrimSpace(title), strings.TrimSpace(language)
	return s.tx(ctx, func(tx *sql.Tx) error {
		if err := s.replaceText(ctx, tx, id, text); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE items SET updated_at = ?, title = ?, language = ?,
			pinned = 1 WHERE id = ?`, s.nowMilli(), title, language, id)
		return err
	})
}

// SetText replaces a text item's text, keeping its place, pin, title and
// labels. A changed text gets a new hash and drops the RTF and HTML, which no
// longer match it; a text another item holds is ErrDuplicate.
func (s *Store) SetText(ctx context.Context, id, text string) error {
	return s.tx(ctx, func(tx *sql.Tx) error { return s.replaceText(ctx, tx, id, text) })
}

func (s *Store) replaceText(ctx context.Context, tx *sql.Tx, id, text string) error {
	var kind Kind
	var old string
	err := tx.QueryRowContext(ctx,
		"SELECT kind, text FROM items WHERE id = ? AND deleted_at IS NULL", id).Scan(&kind, &old)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("item %s: %w", id, ErrNotFound)
	}
	if err != nil {
		return err
	}
	if kind != KindText {
		return fmt.Errorf("item %s is %s, not text", id, kind)
	}
	if text == old {
		return nil
	}
	hash := s.hash(KindText, []byte(text))
	var other string
	err = tx.QueryRowContext(ctx, "SELECT id FROM items WHERE hash = ? AND id <> ?", hash, id).Scan(&other)
	if err == nil {
		return ErrDuplicate
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE items SET updated_at = ?, text = ?, hash = ?,
		rtf = NULL, html = NULL WHERE id = ?`, s.nowMilli(), text, hash, id)
	return err
}

// CreateSnippet makes a pinned text item with a title and a language. A text
// already in history makes that card the snippet, moved to the top with its
// formatting kept, since two items cannot share a hash; a text a snippet
// already holds is ErrDuplicate.
func (s *Store) CreateSnippet(ctx context.Context, text, title, language string) (Item, error) {
	if text == "" {
		return Item{}, errors.New("empty text item")
	}
	title, language = strings.TrimSpace(title), strings.TrimSpace(language)
	hash := s.hash(KindText, []byte(text))
	now := s.nowMilli()
	var id string
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var snippet bool
		err := tx.QueryRowContext(ctx, "SELECT id, pinned = 1 AND title <> '' FROM items WHERE hash = ?",
			hash).Scan(&id, &snippet)
		switch {
		case err == nil && snippet:
			return ErrDuplicate
		case err == nil:
			_, err = tx.ExecContext(ctx, `UPDATE items SET title = ?, language = ?, pinned = 1,
				used_at = ?, updated_at = ? WHERE id = ?`, title, language, now, now, id)
			return err
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}
		id = uuid.NewV4().String()
		_, err = tx.ExecContext(ctx, `INSERT INTO items
			(id, kind, text, hash, title, language, pinned, created_at, used_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, ?)`,
			id, KindText, text, hash, title, language, now, now, now)
		return err
	})
	if err != nil {
		return Item{}, err
	}
	return s.Get(ctx, id)
}

// SoftDelete leaves a tombstone of the item: its content, labels and image
// file are removed. The file goes first, so a failed removal leaves the item
// whole and the delete can be retried.
func (s *Store) SoftDelete(ctx context.Context, id string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var blob string
		err := tx.QueryRowContext(ctx,
			"SELECT blob_path FROM items WHERE id = ? AND deleted_at IS NULL", id).Scan(&blob)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("item %s: %w", id, ErrNotFound)
		}
		if err != nil {
			return err
		}
		if err := s.removeBlob(blob); err != nil {
			return err
		}
		return s.tombstone(ctx, tx, id)
	})
}

// Prune soft-deletes the unpinned, unlabelled items beyond the newest limit of
// them, and returns how many it deleted. An item whose image file cannot be
// removed is left whole for the next prune, and its error is returned.
func (s *Store) Prune(ctx context.Context, limit int) (int, error) {
	if limit < 1 {
		return 0, fmt.Errorf("prune limit %d is below 1", limit)
	}
	var n int
	var errs []error
	err := s.tx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT id, blob_path FROM items
			WHERE deleted_at IS NULL AND pinned = 0
				AND NOT EXISTS (SELECT 1 FROM item_labels WHERE item_id = items.id)
			ORDER BY used_at DESC LIMIT -1 OFFSET ?`, limit)
		if err != nil {
			return err
		}
		var ids, blobs []string
		for rows.Next() {
			var id, blob string
			if err := rows.Scan(&id, &blob); err != nil {
				return errors.Join(err, rows.Close())
			}
			ids, blobs = append(ids, id), append(blobs, blob)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		for i, id := range ids {
			if err := s.removeBlob(blobs[i]); err != nil {
				errs = append(errs, err)
				continue
			}
			if err := s.tombstone(ctx, tx, id); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return n, errors.Join(errs...)
}

func (s *Store) tombstone(ctx context.Context, tx *sql.Tx, id string) error {
	now := s.nowMilli()
	if _, err := tx.ExecContext(ctx, "DELETE FROM item_labels WHERE item_id = ?", id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE items SET text = '', rtf = NULL, html = NULL,
		blob_path = '', width = 0, height = 0,
		hash = NULL, source_app = '', source_bundle = '', title = '', language = '', pinned = 0,
		updated_at = ?, deleted_at = ? WHERE id = ?`, now, now, id)
	return err
}

func (s *Store) removeBlob(blob string) error {
	if blob == "" {
		return nil
	}
	if err := os.Remove(filepath.Join(s.dir, blob)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (s *Store) updateItem(ctx context.Context, id, set string, args ...any) error {
	args = append([]any{s.nowMilli()}, append(args, id)...)
	res, err := s.db.ExecContext(ctx,
		"UPDATE items SET updated_at = ?, "+set+" WHERE id = ? AND deleted_at IS NULL", args...)
	if err != nil {
		return err
	}
	return requireRow(res, "item", id)
}

func requireRow(res sql.Result, what, id string) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%s %s: %w", what, id, ErrNotFound)
	}
	return nil
}

func (s *Store) queryItems(ctx context.Context, query string, args ...any) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		it, err := s.scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) scanItem(row interface{ Scan(...any) error }) (Item, error) {
	var it Item
	var blob string
	var labels sql.NullString
	var created, used, updated int64
	err := row.Scan(&it.ID, &it.Kind, &it.Text, &blob, &it.Width, &it.Height, &it.SourceApp,
		&it.SourceBundle, &it.Title, &it.Language, &it.Pinned, &it.Formatted, &created, &used, &updated, &labels)
	if err != nil {
		return Item{}, err
	}
	if blob != "" {
		it.ImageName = filepath.Base(blob)
	}
	it.LabelIDs = []string{}
	if labels.Valid {
		it.LabelIDs = strings.Split(labels.String, ",")
		slices.Sort(it.LabelIDs)
	}
	it.CreatedAt = time.UnixMilli(created)
	it.UsedAt = time.UnixMilli(used)
	it.UpdatedAt = time.UnixMilli(updated)
	return it, nil
}
