package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ncruces/go-sqlite3/driver"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

var testKey = bytes.Repeat([]byte{0x42}, KeySize)

func openTest(t *testing.T, dir string) (*Store, *clock) {
	t.Helper()
	s, err := Open(t.Context(), dir, testKey)
	if err != nil {
		t.Fatal(err)
	}
	return setUpTest(t, s)
}

// openPlainTest opens an unencrypted store, for tests that look for text in
// the file.
func openPlainTest(t *testing.T, dir string) (*Store, *clock) {
	t.Helper()
	s, err := open(t.Context(), dir, nil, testKey)
	if err != nil {
		t.Fatal(err)
	}
	return setUpTest(t, s)
}

func setUpTest(t *testing.T, s *Store) (*Store, *clock) {
	t.Helper()
	t.Cleanup(func() { _ = s.Close() })
	c := &clock{t: time.UnixMilli(1_800_000_000_000)}
	s.now = c.now
	return s, c
}

func addText(t *testing.T, s *Store, text string) Item {
	t.Helper()
	it, err := s.UpsertItem(t.Context(), Clip{Kind: KindText, Text: text, SourceApp: "TextEdit"})
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func texts(items []Item) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Text)
	}
	return out
}

func list(t *testing.T, s *Store, labelID string) []string {
	t.Helper()
	items, err := s.List(t.Context(), labelID, 0)
	if err != nil {
		t.Fatal(err)
	}
	return texts(items)
}

func TestMigrateTwiceIsNoop(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	addText(t, s, "kept")
	if err := s.SetSetting(t.Context(), "history.limit", "5"); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(t.Context()); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s, _ = openTest(t, dir)
	if got := list(t, s, ""); !slices.Equal(got, []string{"kept"}) {
		t.Errorf("items after reopen = %q", got)
	}
	if v, err := s.Setting(t.Context(), "history.limit"); err != nil || v != "5" {
		t.Errorf("history.limit = %q, %v; want 5", v, err)
	}
	var version int
	if err := s.db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&version); err != nil || version != 8 {
		t.Errorf("user_version = %d, %v; want 8", version, err)
	}
}

// TestMigrateFilesKindKeepsItems upgrades a schema 1 history: items keep their
// labels and stay searchable, and the files kind can be stored.
func TestMigrateFilesKindKeepsItems(t *testing.T) {
	dir := t.TempDir()
	db, err := driver.Open(dsn(filepath.Join(dir, dbName), testKey), connect(testKey))
	if err != nil {
		t.Fatal(err)
	}
	v1, err := migrations.ReadFile("migrations/001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		string(v1),
		"PRAGMA user_version = 1",
		`INSERT INTO items (id, kind, text, hash, created_at, used_at, updated_at)
			VALUES ('i1', 'text', 'labelled words', 'h1', 1, 1, 1)`,
		"INSERT INTO labels (id, name, updated_at) VALUES ('l1', 'work', 1)",
		"INSERT INTO item_labels (item_id, label_id) VALUES ('i1', 'l1')",
	} {
		if _, err := db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s, _ := openTest(t, dir)
	if got := list(t, s, "l1"); !slices.Equal(got, []string{"labelled words"}) {
		t.Errorf("items under the label = %q", got)
	}
	found, err := s.Search(t.Context(), "labelled", "", 0)
	if err != nil || len(found) != 1 {
		t.Errorf("search = %v, %v; want the item", found, err)
	}
	if _, err := s.UpsertItem(t.Context(), Clip{Kind: KindFiles, Text: "/path/to/a.txt"}); err != nil {
		t.Errorf("store a files item: %v", err)
	}
	if got := list(t, s, ""); !slices.Equal(got, []string{"/path/to/a.txt", "labelled words"}) {
		t.Errorf("items = %q", got)
	}
}

// TestMigrateRichTextKeepsItems upgrades a schema 4 history: its items have no
// formatting and can still be read.
func TestMigrateRichTextKeepsItems(t *testing.T) {
	dir := t.TempDir()
	db, err := driver.Open(dsn(filepath.Join(dir, dbName), testKey), connect(testKey))
	if err != nil {
		t.Fatal(err)
	}
	qs := make([]string, 0, 6)
	for _, name := range []string{"001_init", "002_files_kind", "003_source_bundle", "004_site_icons"} {
		q, err := migrations.ReadFile("migrations/" + name + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		qs = append(qs, string(q))
	}
	qs = append(qs, "PRAGMA user_version = 4",
		`INSERT INTO items (id, kind, text, hash, created_at, used_at, updated_at)
			VALUES ('i1', 'text', 'old words', 'h1', 1, 1, 1)`)
	for _, q := range qs {
		if _, err := db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s, _ := openTest(t, dir)
	it, err := s.Get(t.Context(), "i1")
	if err != nil || it.Text != "old words" || it.Formatted {
		t.Errorf("Get = %+v, %v; want the item, not formatted", it, err)
	}
	if rtf, html, err := s.ReadRich(t.Context(), "i1"); err != nil || rtf != nil || html != nil {
		t.Errorf("ReadRich = %q, %q, %v; want nils", rtf, html, err)
	}
}

func TestRichText(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	ctx := t.Context()
	rtf, html := []byte(`{\rtf1 {\b bold}}`), []byte("<b>bold</b>")
	for _, tc := range []struct {
		name      string
		rtf, html []byte
	}{
		{"both", rtf, html},
		{"rtf only", rtf, nil},
		{"html only", nil, html},
		{"none", nil, nil},
		{"empty", []byte{}, []byte{}},
	} {
		it, err := s.UpsertItem(ctx, Clip{Kind: KindText, Text: "bold " + tc.name, RTF: tc.rtf, HTML: tc.html})
		if err != nil {
			t.Fatal(err)
		}
		gotRTF, gotHTML, err := s.ReadRich(ctx, it.ID)
		if err != nil {
			t.Fatal(err)
		}
		want := len(tc.rtf) > 0 || len(tc.html) > 0
		if it.Formatted != want || !bytes.Equal(gotRTF, tc.rtf) || !bytes.Equal(gotHTML, tc.html) {
			t.Errorf("%s: Formatted %v, ReadRich %q, %q", tc.name, it.Formatted, gotRTF, gotHTML)
		}
		if len(tc.rtf) == 0 && gotRTF != nil || len(tc.html) == 0 && gotHTML != nil {
			t.Errorf("%s: an empty representation read back as %q, %q; want nil", tc.name, gotRTF, gotHTML)
		}
	}

	it, err := s.UpsertItem(ctx, Clip{Kind: KindText, Text: "again", RTF: rtf})
	if err != nil {
		t.Fatal(err)
	}
	newer := []byte(`{\rtf1 {\i italic}}`)
	if again, err := s.UpsertItem(
		ctx,
		Clip{Kind: KindText, Text: "again", RTF: newer, HTML: html},
	); err != nil ||
		again.ID != it.ID {
		t.Fatalf("repeat: %+v, %v", again, err)
	}
	if gotRTF, gotHTML, _ := s.ReadRich(ctx, it.ID); !bytes.Equal(gotRTF, newer) || !bytes.Equal(gotHTML, html) {
		t.Errorf("after a formatted repeat: %q, %q; want the newest", gotRTF, gotHTML)
	}
	if again, _ := s.UpsertItem(ctx, Clip{Kind: KindText, Text: "again"}); !again.Formatted {
		t.Error("a plain repeat dropped the formatting")
	}
	if gotRTF, gotHTML, _ := s.ReadRich(ctx, it.ID); !bytes.Equal(gotRTF, newer) || !bytes.Equal(gotHTML, html) {
		t.Errorf("after a plain repeat: %q, %q; want both kept", gotRTF, gotHTML)
	}
	if _, err := s.UpsertItem(ctx, Clip{Kind: KindText, Text: "again", HTML: []byte("<i>x</i>")}); err != nil {
		t.Fatal(err)
	}
	if gotRTF, gotHTML, _ := s.ReadRich(ctx, it.ID); gotRTF != nil || string(gotHTML) != "<i>x</i>" {
		t.Errorf("after an HTML-only repeat: %q, %q; want the old RTF gone", gotRTF, gotHTML)
	}

	files, err := s.UpsertItem(ctx, Clip{Kind: KindFiles, Text: "/path/to/a.txt", RTF: rtf})
	if err != nil || files.Formatted {
		t.Errorf("files item: Formatted %v, %v; want formatting ignored", files.Formatted, err)
	}

	gone, _ := s.UpsertItem(ctx, Clip{Kind: KindText, Text: "gone", RTF: rtf, HTML: html})
	if err := s.SoftDelete(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	err = s.db.QueryRowContext(ctx,
		"SELECT count(*) FROM items WHERE id = ? AND rtf IS NULL AND html IS NULL", gone.ID).Scan(&n)
	if err != nil || n != 1 {
		t.Errorf("tombstone keeps formatting: %d, %v", n, err)
	}
	if _, _, err := s.ReadRich(ctx, gone.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("ReadRich after delete: err = %v, want ErrNotFound", err)
	}
}

func TestOpenRefusesNewerSchema(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	if _, err := s.db.ExecContext(t.Context(), "PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(t.Context(), dir, testKey); err == nil {
		_ = s.Close()
		t.Fatal("Open of a newer schema succeeded")
	}
}

func TestSettings(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	for key, want := range map[string]string{
		"history.limit": "1000", "history.paused": "false", "links.siteIcons": "false", "menubar.icon": "true",
	} {
		if got, err := s.Setting(t.Context(), key); err != nil || got != want {
			t.Errorf("Setting(%q) = %q, %v; want %q", key, got, err, want)
		}
	}
	if _, err := s.Setting(t.Context(), "no.such"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown setting: err = %v, want ErrNotFound", err)
	}
	if err := s.SetSetting(t.Context(), "history.paused", "true"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Setting(t.Context(), "history.paused"); got != "true" {
		t.Errorf("history.paused = %q after set", got)
	}
}

func TestUpsertDuplicateBumpsUsedAt(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	first := addText(t, s, "a")
	c.advance(time.Second)
	addText(t, s, "b")
	c.advance(time.Second)
	again, err := s.UpsertItem(t.Context(), Clip{Kind: KindText, Text: "a", SourceApp: "Notes"})
	if err != nil {
		t.Fatal(err)
	}

	if again.ID != first.ID {
		t.Errorf("duplicate got a new id %s, want %s", again.ID, first.ID)
	}
	if !again.UsedAt.Equal(c.t) || !again.CreatedAt.Equal(first.CreatedAt) {
		t.Errorf("used_at %v, created_at %v; want %v and %v", again.UsedAt, again.CreatedAt, c.t, first.CreatedAt)
	}
	if again.SourceApp != "Notes" {
		t.Errorf("source app = %q, want the latest", again.SourceApp)
	}
	if got := list(t, s, ""); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("List = %q, want [a b]", got)
	}
	if again, _ := s.UpsertItem(t.Context(), Clip{Kind: KindText, Text: "a"}); again.SourceApp != "Notes" {
		t.Errorf("source app = %q after a repeat from an unknown app, want Notes kept", again.SourceApp)
	}
}

func TestTouchMovesToTop(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	first := addText(t, s, "a")
	c.advance(time.Second)
	addText(t, s, "b")
	c.advance(time.Second)
	if err := s.Touch(t.Context(), first.ID); err != nil {
		t.Fatal(err)
	}

	got, err := s.Get(t.Context(), first.ID)
	if err != nil || !got.UsedAt.Equal(c.t) || !got.UpdatedAt.Equal(c.t) {
		t.Errorf("after Touch: used_at %v, updated_at %v, %v; want %v", got.UsedAt, got.UpdatedAt, err, c.t)
	}
	if order := list(t, s, ""); !slices.Equal(order, []string{"a", "b"}) {
		t.Errorf("List = %q, want [a b]", order)
	}
	if err := s.Touch(t.Context(), "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Touch(missing): err = %v, want ErrNotFound", err)
	}
}

func TestUpsertRejectsEmptyAndUnknown(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	for _, c := range []Clip{{Kind: KindText}, {Kind: KindImage}, {Kind: "file", Text: "x"}} {
		if _, err := s.UpsertItem(t.Context(), c); err == nil {
			t.Errorf("UpsertItem(%+v) succeeded", c)
		}
	}
}

func TestImageFile(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	png := []byte("\x89PNG fake")
	it, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: png, Width: 2, Height: 3})
	if err != nil {
		t.Fatal(err)
	}
	if it.ImageName != it.ID+".bin" {
		t.Errorf("ImageName = %q, want %s.bin", it.ImageName, it.ID)
	}
	if got, err := s.ReadImage(t.Context(), it.ImageName); err != nil || !bytes.Equal(got, png) {
		t.Fatalf("ReadImage = %q, %v", got, err)
	}
	path := filepath.Join(dir, imagesDir, it.ImageName)
	if raw, err := os.ReadFile(path); err != nil || bytes.Contains(raw, png) {
		t.Errorf("image file holds the PNG in the clear, or is missing: %v", err)
	}
	if names := imageFiles(t, dir); !slices.Equal(names, []string{it.ImageName}) {
		t.Errorf("images folder = %q, want only %s", names, it.ImageName)
	}
	if it.Width != 2 || it.Height != 3 || it.Kind != KindImage {
		t.Errorf("item = %+v", it)
	}
	if again, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: png}); err != nil || again.ID != it.ID {
		t.Errorf("duplicate image: id %s, %v; want %s", again.ID, err, it.ID)
	}

	if err := s.SoftDelete(t.Context(), it.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("image file after delete: %v", err)
	}
	if _, err := s.ReadImage(t.Context(), it.ImageName); !errors.Is(err, ErrNotFound) {
		t.Errorf("ReadImage after delete: err = %v, want ErrNotFound", err)
	}
	if _, err := s.Get(t.Context(), it.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after delete: err = %v, want ErrNotFound", err)
	}
	if err := s.SoftDelete(t.Context(), it.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete: err = %v, want ErrNotFound", err)
	}
}

func TestDeletedContentComesBackAsNewItem(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	old := addText(t, s, "secret")
	if err := s.SoftDelete(t.Context(), old.ID); err != nil {
		t.Fatal(err)
	}
	var text string
	var hash *string
	err := s.db.QueryRowContext(t.Context(), "SELECT text, hash FROM items WHERE id = ?", old.ID).Scan(&text, &hash)
	if err != nil || text != "" || hash != nil {
		t.Errorf("tombstone text %q, hash %v, %v; want both cleared", text, hash, err)
	}
	if again := addText(t, s, "secret"); again.ID == old.ID {
		t.Error("copying deleted content again revived the tombstone")
	}
}

func TestPinAndSnippet(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	it := addText(t, s, "SELECT 1")
	if err := s.SaveSnippet(t.Context(), it.ID, "SELECT 1", " one ", " sql "); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(t.Context(), it.ID)
	if err != nil || got.Title != "one" || got.Language != "sql" || !got.Pinned {
		t.Errorf("after SaveSnippet: %+v, %v", got, err)
	}
	if err := s.SetPinned(t.Context(), it.ID, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(t.Context(), it.ID); got.Pinned {
		t.Error("still pinned after SetPinned(false)")
	}
	if err := s.SetPinned(t.Context(), "missing", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("SetPinned(missing): err = %v, want ErrNotFound", err)
	}
}

func hashOf(t *testing.T, s *Store, id string) *string {
	t.Helper()
	var h *string
	if err := s.db.QueryRowContext(t.Context(), "SELECT hash FROM items WHERE id = ?", id).Scan(&h); err != nil {
		t.Fatal(err)
	}
	return h
}

func TestSaveSnippetText(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	ctx := t.Context()
	rtf, html := []byte(`{\rtf1 {\b walrus}}`), []byte("<b>walrus</b>")
	it, err := s.UpsertItem(ctx, Clip{Kind: KindText, Text: "walrus tusk", RTF: rtf, HTML: html})
	if err != nil {
		t.Fatal(err)
	}
	before := hashOf(t, s, it.ID)

	if err := s.SaveSnippet(ctx, it.ID, "walrus tusk", "same", ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(ctx, it.ID); !got.Formatted || *hashOf(t, s, it.ID) != *before {
		t.Errorf("same text: Formatted %v, hash changed %v; want both kept", got.Formatted,
			*hashOf(t, s, it.ID) != *before)
	}

	if err := s.SaveSnippet(ctx, it.ID, "  heron beak\n", "edited", "sh"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, it.ID)
	if err != nil || got.Text != "  heron beak\n" || got.Title != "edited" || !got.Pinned || got.Formatted {
		t.Errorf("after an edit: %+v, %v; want the new text, pinned, unformatted", got, err)
	}
	if r, h, _ := s.ReadRich(ctx, it.ID); r != nil || h != nil {
		t.Errorf("after an edit ReadRich = %q, %q; want both nil", r, h)
	}
	if *hashOf(t, s, it.ID) == *before {
		t.Error("an edited text kept its old hash")
	}
	if found := search(t, s, "heron", ""); !slices.Equal(found, []string{"  heron beak\n"}) {
		t.Errorf("search for the new words = %q", found)
	}
	if found := search(t, s, "walrus", ""); len(found) != 0 {
		t.Errorf("search for the old words = %q, want none", found)
	}

	c.advance(time.Second)
	if old := addText(t, s, "walrus tusk"); old.ID == it.ID {
		t.Error("a copy of the old text bumped the snippet, want a new item")
	}
	c.advance(time.Second)
	if again := addText(t, s, "  heron beak\n"); again.ID != it.ID {
		t.Error("a copy of the new text made a new item, want the snippet bumped")
	}
	if first := list(t, s, ""); first[0] != "  heron beak\n" {
		t.Errorf("list = %q, want the snippet first", first)
	}
}

func TestSaveSnippetRefusesDuplicate(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	ctx := t.Context()
	it := addText(t, s, "one")
	other := addText(t, s, "two")
	if err := s.SaveSnippet(ctx, it.ID, "two", "dup", ""); !errors.Is(err, ErrDuplicate) {
		t.Errorf("text of another item: err = %v, want ErrDuplicate", err)
	}
	if got, _ := s.Get(ctx, it.ID); got.Text != "one" || got.Pinned || got.Title != "" {
		t.Errorf("after a refused save: %+v, want it untouched", got)
	}

	if err := s.SoftDelete(ctx, other.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveSnippet(ctx, it.ID, "two", "taken back", ""); err != nil {
		t.Errorf("text of a deleted item: %v, want it accepted", err)
	}
	if err := s.SaveSnippet(ctx, "missing", "x", "t", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("SaveSnippet(missing): err = %v, want ErrNotFound", err)
	}

	files, err := s.UpsertItem(ctx, Clip{Kind: KindFiles, Text: "/path/to/a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	err = s.SaveSnippet(ctx, files.ID, "/path/to/b.txt", "files", "")
	if !errors.Is(err, ErrNotText) || err.Error() != "only a text card can be edited" {
		t.Errorf("SaveSnippet on a files item: err = %v, want ErrNotText", err)
	}
	if got, _ := s.Get(ctx, files.ID); got.Text != "/path/to/a.txt" || got.Pinned {
		t.Errorf("files item after a refused save: %+v, want it untouched", got)
	}
}

func TestSetText(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	ctx := t.Context()
	it, err := s.UpsertItem(ctx, Clip{Kind: KindText, Text: "git pull", HTML: []byte("<b>git pull</b>")})
	if err != nil {
		t.Fatal(err)
	}
	c.advance(time.Second)
	newer := addText(t, s, "newer")
	if err := s.SetPinned(ctx, it.ID, true); err != nil {
		t.Fatal(err)
	}

	c.advance(time.Second)
	if err := s.SetText(ctx, it.ID, "git pull --rebase"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, it.ID)
	if err != nil || got.Text != "git pull --rebase" || !got.Pinned || got.Formatted || got.Title != "" {
		t.Errorf("after SetText: %+v, %v; want the new text, still pinned, unformatted", got, err)
	}
	if order := list(t, s, ""); !slices.Equal(order, []string{"newer", "git pull --rebase"}) {
		t.Errorf("list = %q, want the edited card kept in its place", order)
	}
	if found := search(t, s, "rebase", ""); len(found) != 1 {
		t.Errorf("search for the new words = %q", found)
	}

	if err := s.SetText(ctx, it.ID, "newer"); !errors.Is(err, ErrDuplicate) {
		t.Errorf("text of another item: err = %v, want ErrDuplicate", err)
	}
	if err := s.SetText(ctx, newer.ID, "newer"); err != nil {
		t.Errorf("unchanged text: %v, want nil", err)
	}
	if err := s.SetText(ctx, "missing", "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("SetText(missing): err = %v, want ErrNotFound", err)
	}

	files, err := s.UpsertItem(ctx, Clip{Kind: KindFiles, Text: "/path/to/a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	err = s.SetText(ctx, files.ID, "/path/to/b.txt")
	if !errors.Is(err, ErrNotText) || err.Error() != "only a text card can be edited" {
		t.Errorf("SetText on a files item: err = %v, want ErrNotText", err)
	}
	if got, _ := s.Get(ctx, files.ID); got.Text != "/path/to/a.txt" {
		t.Errorf("files item after a refused edit: %+v, want it untouched", got)
	}
}

func TestCreateSnippet(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	ctx := t.Context()
	addText(t, s, "older card")
	c.advance(time.Second)

	it, err := s.CreateSnippet(ctx, "  make lint\n", " lint ", " sh ")
	if err != nil {
		t.Fatal(err)
	}
	if it.Kind != KindText || it.Text != "  make lint\n" || it.Title != "lint" || it.Language != "sh" ||
		!it.Pinned || it.SourceApp != "" || it.Formatted {
		t.Errorf("created = %+v, want a pinned text item with its title and language, no source", it)
	}
	if hashOf(t, s, it.ID) == nil {
		t.Error("created snippet has no hash")
	}
	if first := list(t, s, ""); first[0] != "  make lint\n" {
		t.Errorf("list = %q, want the new snippet first", first)
	}

	c.advance(time.Second)
	addText(t, s, "newer card")
	c.advance(time.Second)
	if again := addText(t, s, "  make lint\n"); again.ID != it.ID {
		t.Error("a copy of the snippet's text made a new item, want the snippet bumped")
	}
	if got := list(t, s, ""); len(got) != 3 || got[0] != "  make lint\n" {
		t.Errorf("list = %q, want three items with the snippet first", got)
	}
}

func TestCreateSnippetAdoptsCard(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	ctx := t.Context()
	rtf, html := []byte(`{\rtf1 {\b otter}}`), []byte("<b>otter</b>")
	card, err := s.UpsertItem(ctx, Clip{Kind: KindText, Text: "otter", RTF: rtf, HTML: html, SourceApp: "TextEdit"})
	if err != nil {
		t.Fatal(err)
	}
	c.advance(time.Second)
	addText(t, s, "newer card")
	c.advance(time.Second)

	it, err := s.CreateSnippet(ctx, "otter", "animal", "")
	if err != nil {
		t.Fatal(err)
	}
	if it.ID != card.ID || !it.Pinned || it.Title != "animal" || !it.Formatted || it.SourceApp != "TextEdit" {
		t.Errorf("adopted = %+v, want the card itself, pinned and titled, formatting and source kept", it)
	}
	if r, h, err := s.ReadRich(ctx, it.ID); err != nil || !bytes.Equal(r, rtf) || !bytes.Equal(h, html) {
		t.Errorf("adopted ReadRich = %q, %q, %v; want both kept", r, h, err)
	}
	if !it.UsedAt.After(card.UsedAt) {
		t.Errorf("used_at = %v, want it bumped past %v", it.UsedAt, card.UsedAt)
	}
	if got := list(t, s, ""); len(got) != 2 || got[0] != "otter" {
		t.Errorf("list = %q, want two items with the adopted card first", got)
	}

	if _, err := s.CreateSnippet(ctx, "otter", "again", ""); !errors.Is(err, ErrDuplicate) {
		t.Errorf("text of a snippet: err = %v, want ErrDuplicate", err)
	}
	if got, _ := s.Get(ctx, card.ID); got.Title != "animal" {
		t.Errorf("snippet after a refused create: %+v, want its title kept", got)
	}

	pinned := addText(t, s, "pinned only")
	if err := s.SetPinned(ctx, pinned.ID, true); err != nil {
		t.Fatal(err)
	}
	if got, err := s.CreateSnippet(ctx, "pinned only", "titled", ""); err != nil || got.ID != pinned.ID ||
		got.Title != "titled" {
		t.Errorf("text of a pinned card without a title: %+v, %v; want that card titled", got, err)
	}
}

func search(t *testing.T, s *Store, query, labelID string) []string {
	t.Helper()
	items, err := s.Search(t.Context(), query, labelID, 0)
	if err != nil {
		t.Fatalf("Search(%q): %v", query, err)
	}
	return texts(items)
}

func TestSearch(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	addText(t, s, "hello world")
	c.advance(time.Second)
	addText(t, s, "golang generics")
	c.advance(time.Second)
	snippet := addText(t, s, "make release")
	if err := s.SaveSnippet(t.Context(), snippet.ID, "make release", "deploy script", "sh"); err != nil {
		t.Fatal(err)
	}
	c.advance(time.Second)
	gone := addText(t, s, "hello gone")
	if err := s.SoftDelete(t.Context(), gone.ID); err != nil {
		t.Fatal(err)
	}

	for query, want := range map[string][]string{
		"hel":         {"hello world"},
		"go gen":      {"golang generics"},
		"dep":         {"make release"},
		"Żółw zzz":    nil,
		"":            {"make release", "golang generics", "hello world"},
		`"`:           {"make release", "golang generics", "hello world"},
		`*`:           {"make release", "golang generics", "hello world"},
		`-`:           {"make release", "golang generics", "hello world"},
		`"hel`:        {"hello world"},
		`hel*`:        {"hello world"},
		`-hel`:        {"hello world"},
		`wor"ld`:      nil,
		`gen AND NOT`: nil,
		`(gen) col:x`: nil,
	} {
		if got := search(t, s, query, ""); !slices.Equal(got, want) {
			t.Errorf("Search(%q) = %q, want %q", query, got, want)
		}
	}
}

func TestSearchAndListByLabel(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	addText(t, s, "hello world")
	work := addText(t, s, "hello work")
	l, err := s.CreateLabel(t.Context(), "work", "blue")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Assign(t.Context(), work.ID, []string{l.ID}); err != nil {
		t.Fatal(err)
	}
	if got := search(t, s, "hello", l.ID); !slices.Equal(got, []string{"hello work"}) {
		t.Errorf("Search under label = %q", got)
	}
	if got := list(t, s, l.ID); !slices.Equal(got, []string{"hello work"}) {
		t.Errorf("List under label = %q", got)
	}
}

func TestPrune(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	pinned := addText(t, s, "pinned")
	if err := s.SetPinned(t.Context(), pinned.ID, true); err != nil {
		t.Fatal(err)
	}
	c.advance(time.Second)
	labelled := addText(t, s, "labelled")
	l, err := s.CreateLabel(t.Context(), "keep", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Assign(t.Context(), labelled.ID, []string{l.ID}); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"1", "2", "3", "4", "5"} {
		c.advance(time.Second)
		addText(t, s, text)
	}

	n, err := s.Prune(t.Context(), 2)
	if err != nil || n != 3 {
		t.Fatalf("Prune = %d, %v; want 3", n, err)
	}
	if got := list(t, s, ""); !slices.Equal(got, []string{"5", "4", "labelled", "pinned"}) {
		t.Errorf("after prune: %q", got)
	}
	if n, err := s.Prune(t.Context(), 2); err != nil || n != 0 {
		t.Errorf("second Prune = %d, %v; want 0", n, err)
	}
	for _, limit := range []int{0, -1} {
		if _, err := s.Prune(t.Context(), limit); err == nil {
			t.Errorf("Prune(%d) succeeded", limit)
		}
	}
	if got := list(t, s, ""); len(got) != 4 {
		t.Errorf("a refused prune left %q", got)
	}
}

func imageFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, imagesDir))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// lockImages makes the images directory refuse removals until cleanup.
func lockImages(t *testing.T, dir string) {
	t.Helper()
	images := filepath.Join(dir, imagesDir)
	if err := os.Chmod(images, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(images, 0o700) })
}

func TestSoftDeleteKeepsItemWhenImageStays(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	it, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: []byte("png")})
	if err != nil {
		t.Fatal(err)
	}
	lockImages(t, dir)
	if err := s.SoftDelete(t.Context(), it.ID); err == nil {
		t.Fatal("SoftDelete succeeded with an unremovable image")
	}
	if got, err := s.Get(t.Context(), it.ID); err != nil || got.ImageName != it.ImageName {
		t.Fatalf("after failed delete: %+v, %v; want the item whole", got, err)
	}
	if err := os.Chmod(filepath.Join(dir, imagesDir), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := s.SoftDelete(t.Context(), it.ID); err != nil {
		t.Errorf("retried delete: %v", err)
	}
}

func TestPruneKeepsItemWhenImageStays(t *testing.T) {
	dir := t.TempDir()
	s, c := openTest(t, dir)
	img, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: []byte("png")})
	if err != nil {
		t.Fatal(err)
	}
	c.advance(time.Second)
	addText(t, s, "old")
	c.advance(time.Second)
	addText(t, s, "new")
	lockImages(t, dir)

	n, err := s.Prune(t.Context(), 1)
	if err == nil || n != 1 {
		t.Fatalf("Prune = %d, %v; want 1 and the image's error", n, err)
	}
	if _, err := s.Get(t.Context(), img.ID); err != nil {
		t.Errorf("image item pruned without its file removed: %v", err)
	}
}

func TestEmptyResultsAreNotNil(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	if items, err := s.List(t.Context(), "", 0); err != nil || items == nil {
		t.Errorf("List = %#v, %v; want an empty slice", items, err)
	}
	if items, err := s.Search(t.Context(), "nothing", "", 0); err != nil || items == nil {
		t.Errorf("Search = %#v, %v; want an empty slice", items, err)
	}
	if labels, err := s.Labels(t.Context()); err != nil || labels == nil {
		t.Errorf("Labels = %#v, %v; want an empty slice", labels, err)
	}
	if it := addText(t, s, "x"); it.LabelIDs == nil {
		t.Error("LabelIDs is nil, want an empty slice")
	}
}

func count(t *testing.T, s *Store, query string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPurge(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	old := addText(t, s, "old")
	if err := s.SoftDelete(t.Context(), old.ID); err != nil {
		t.Fatal(err)
	}
	c.advance(20 * 24 * time.Hour)
	recent := addText(t, s, "recent")
	if err := s.SoftDelete(t.Context(), recent.ID); err != nil {
		t.Fatal(err)
	}
	addText(t, s, "live")
	c.advance(11 * 24 * time.Hour)

	n, err := s.Purge(t.Context(), 30*24*time.Hour)
	if err != nil || n != 1 {
		t.Fatalf("Purge = %d, %v; want 1", n, err)
	}
	if got := count(t, s, "SELECT count(*) FROM items WHERE id = ?", old.ID); got != 0 {
		t.Error("old tombstone not purged")
	}
	if got := count(t, s, "SELECT count(*) FROM items"); got != 2 {
		t.Errorf("%d rows left, want the recent tombstone and the live item", got)
	}
}

func TestPurgeRemovesOrphanImagesAfterAWait(t *testing.T) {
	const day = 24 * time.Hour
	dir := t.TempDir()
	s, c := openTest(t, dir)
	it, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: []byte("png"), Width: 1, Height: 1})
	if err != nil {
		t.Fatal(err)
	}
	const orphan = "orphan" + ImageExt
	if err := s.writeImage(orphan, []byte("png")); err != nil {
		t.Fatal(err)
	}
	// Written long ago, as an image is when an older database is put back.
	long := c.now().Add(-400 * day)
	for _, name := range []string{it.ImageName, orphan} {
		if err := os.Chtimes(filepath.Join(dir, imagesDir, name), long, long); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []struct {
		after time.Duration
		want  bool
	}{{0, true}, {29 * day, true}, {2 * day, false}} {
		c.advance(step.after)
		if _, err := s.Purge(t.Context(), 30*day); err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]bool{it.ImageName: true, orphan: step.want} {
			if got, err := exists(filepath.Join(dir, imagesDir, name)); err != nil || got != want {
				t.Errorf("%v later, %s: exists %v, %v; want %v", step.after, name, got, err, want)
			}
		}
	}
	if got := count(t, s, "SELECT count(*) FROM orphan_images"); got != 0 {
		t.Errorf("%d orphans still noted after the removal", got)
	}
}

func TestLabels(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	work, err := s.CreateLabel(t.Context(), " work ", "blue")
	if err != nil || work.Name != "work" {
		t.Fatalf("CreateLabel = %+v, %v", work, err)
	}
	if _, err := s.CreateLabel(t.Context(), "  ", ""); !errors.Is(err, ErrEmptyName) {
		t.Errorf("blank name: err = %v, want ErrEmptyName", err)
	}
	if _, err := s.CreateLabel(t.Context(), "work", ""); !errors.Is(err, ErrNameTaken) {
		t.Errorf("duplicate name: err = %v, want ErrNameTaken", err)
	}
	home, err := s.CreateLabel(t.Context(), "home", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RenameLabel(t.Context(), home.ID, "work"); !errors.Is(err, ErrNameTaken) {
		t.Errorf("rename onto another: err = %v, want ErrNameTaken", err)
	}
	if err := s.RenameLabel(t.Context(), home.ID, "home"); err != nil {
		t.Errorf("rename to own name: %v", err)
	}
	if err := s.RenameLabel(t.Context(), "missing", "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("rename missing: err = %v, want ErrNotFound", err)
	}
	labels, err := s.Labels(t.Context())
	if err != nil || len(labels) != 2 || labels[0].Name != "home" || labels[1].Name != "work" {
		t.Errorf("Labels = %+v, %v", labels, err)
	}
}

func TestSetLabelColor(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	work, err := s.CreateLabel(t.Context(), "work", "blue")
	if err != nil {
		t.Fatal(err)
	}
	home, err := s.CreateLabel(t.Context(), "home", "green")
	if err != nil {
		t.Fatal(err)
	}
	c.advance(time.Minute)
	if err := s.SetLabelColor(t.Context(), work.ID, "red"); err != nil {
		t.Fatal(err)
	}
	labels, err := s.Labels(t.Context())
	if err != nil || len(labels) != 2 {
		t.Fatalf("Labels = %+v, %v", labels, err)
	}
	if got := labels[0]; got != home {
		t.Errorf("other label = %+v, want it unchanged: %+v", got, home)
	}
	want := Label{ID: work.ID, Name: "work", Color: "red", UpdatedAt: work.UpdatedAt.Add(time.Minute)}
	if got := labels[1]; got != want {
		t.Errorf("label = %+v, want %+v", got, want)
	}

	if err := s.SetLabelColor(t.Context(), "missing", "red"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing label: err = %v, want ErrNotFound", err)
	}
	if err := s.DeleteLabel(t.Context(), work.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.SetLabelColor(t.Context(), work.ID, "blue"); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleted label: err = %v, want ErrNotFound", err)
	}
}

func TestAssign(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	it := addText(t, s, "x")
	a, _ := s.CreateLabel(t.Context(), "a", "")
	b, _ := s.CreateLabel(t.Context(), "b", "")

	if err := s.Assign(t.Context(), it.ID, []string{b.ID, a.ID, b.ID}); err != nil {
		t.Fatal(err)
	}
	want := []string{a.ID, b.ID}
	slices.Sort(want)
	if got, _ := s.Get(t.Context(), it.ID); !slices.Equal(got.LabelIDs, want) {
		t.Errorf("labels = %q, want %q", got.LabelIDs, want)
	}
	if err := s.Assign(t.Context(), it.ID, []string{a.ID, "missing"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown label: err = %v, want ErrNotFound", err)
	}
	if got, _ := s.Get(t.Context(), it.ID); !slices.Equal(got.LabelIDs, want) {
		t.Errorf("failed Assign changed labels to %q", got.LabelIDs)
	}
	if err := s.Assign(t.Context(), it.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(t.Context(), it.ID); got.LabelIDs == nil || len(got.LabelIDs) != 0 {
		t.Errorf("labels after clearing = %#v, want empty", got.LabelIDs)
	}
	if err := s.Assign(t.Context(), "missing", nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown item: err = %v, want ErrNotFound", err)
	}
}

func TestLabelDeleteCascades(t *testing.T) {
	s, c := openTest(t, t.TempDir())
	it := addText(t, s, "x")
	work, _ := s.CreateLabel(t.Context(), "work", "")
	if err := s.Assign(t.Context(), it.ID, []string{work.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteLabel(t.Context(), work.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(t.Context(), it.ID); len(got.LabelIDs) != 0 {
		t.Errorf("item keeps deleted label: %q", got.LabelIDs)
	}
	if got := list(t, s, work.ID); len(got) != 0 {
		t.Errorf("List under deleted label = %q", got)
	}
	if _, err := s.CreateLabel(t.Context(), "work", ""); err != nil {
		t.Errorf("name of a deleted label not reusable: %v", err)
	}
	if err := s.DeleteLabel(t.Context(), work.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete: err = %v, want ErrNotFound", err)
	}
	c.advance(31 * 24 * time.Hour)
	if n, err := s.Purge(t.Context(), 30*24*time.Hour); err != nil || n != 1 {
		t.Errorf("Purge = %d, %v; want the label", n, err)
	}
}

func TestForeignKeysCascade(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	it := addText(t, s, "x")
	l, _ := s.CreateLabel(t.Context(), "l", "")
	if err := s.Assign(t.Context(), it.ID, []string{l.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(t.Context(), "DELETE FROM labels WHERE id = ?", l.ID); err != nil {
		t.Fatal(err)
	}
	if got := count(t, s, "SELECT count(*) FROM item_labels"); got != 0 {
		t.Errorf("%d item_labels rows survive their label", got)
	}
}

// dbBytes checkpoints s and returns the bytes of every database file in dir:
// the main file, and the WAL and shared memory before the checkpoint.
func dbBytes(t *testing.T, s *Store, dir string) []byte {
	t.Helper()
	var all []byte
	read := func(name string) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		all = append(all, b...)
	}
	read(dbName + "-wal")
	if len(all) == 0 {
		t.Fatal("no WAL to search before the checkpoint")
	}
	read(dbName + "-shm")
	if _, err := s.db.ExecContext(t.Context(), "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		t.Fatal(err)
	}
	read(dbName)
	return all
}

func TestDeletedTextLeavesNoBytesInFile(t *testing.T) {
	dir := t.TempDir()
	// Plaintext, so that secure_delete is what the search below tests.
	s, _ := openPlainTest(t, dir)
	const secret = "zebra-quartz-8841-secret"
	it := addText(t, s, secret)
	// Guards the check below: the text does reach the file while the item lives.
	if !bytes.Contains(dbBytes(t, s, dir), []byte(secret)) {
		t.Fatal("text not found in the database file before the delete")
	}
	if err := s.SoftDelete(t.Context(), it.ID); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(dbBytes(t, s, dir), []byte(secret)) {
		t.Error("deleted text is still in the database file")
	}
}

func TestNoItemTextInEncryptedFiles(t *testing.T) {
	const text, title = "walrus-umber-5530-text", "heron-cobalt-2207-title"
	for _, tc := range []struct {
		name  string
		open  func(*testing.T, string) (*Store, *clock)
		found bool
	}{
		// Guards the encrypted case: the same writes do reach a plaintext file.
		{"plaintext", openPlainTest, true},
		{"encrypted", openTest, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			s, _ := tc.open(t, dir)
			it := addText(t, s, text)
			if err := s.SaveSnippet(t.Context(), it.ID, text, title, ""); err != nil {
				t.Fatal(err)
			}
			b := dbBytes(t, s, dir)
			for _, word := range []string{text, title, "walrus", "heron"} {
				if got := bytes.Contains(b, []byte(word)); got != tc.found {
					t.Errorf("%q in the database files: %v, want %v", word, got, tc.found)
				}
			}
		})
	}
}

func TestOpenWithTheRightKey(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	addText(t, s, "kept")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, _ = openTest(t, dir)
	if got := list(t, s, ""); !slices.Equal(got, []string{"kept"}) {
		t.Errorf("items after reopen = %q", got)
	}
	if got := search(t, s, "kept", ""); !slices.Equal(got, []string{"kept"}) {
		t.Errorf("search after reopen = %q", got)
	}
}

func TestOpenWithWrongKey(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	addText(t, s, "kept")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dir)
	other := bytes.Repeat([]byte{0x24}, KeySize)
	if s, err := Open(t.Context(), dir, other); !errors.Is(err, ErrWrongKey) {
		if err == nil {
			_ = s.Close()
		}
		t.Fatalf("Open with another key: %v, want ErrWrongKey", err)
	}
	if after := snapshot(t, dir); !maps.Equal(before, after) {
		t.Errorf("files changed: before %d, after %d", len(before), len(after))
	}
	s, _ = openTest(t, dir)
	if got := list(t, s, ""); !slices.Equal(got, []string{"kept"}) {
		t.Errorf("items after the wrong key = %q", got)
	}
}

func TestOpenWithWrongKeyKeepsTheWAL(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	addText(t, s, "only in the WAL")
	// Read while open, so the last write is in the -wal, as after a crash.
	before := snapshot(t, dir)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	writeSnapshot(t, before)
	if len(before[filepath.Join(dir, dbName+"-wal")]) == 0 {
		t.Fatal("no WAL to keep")
	}
	if _, err := Open(t.Context(), dir, bytes.Repeat([]byte{0x24}, KeySize)); !errors.Is(err, ErrWrongKey) {
		t.Fatalf("Open with another key: %v, want ErrWrongKey", err)
	}
	if after := snapshot(t, dir); !maps.Equal(before, after) {
		t.Error("files changed")
	}
}

func TestOpenFailureOtherThanTheKeyIsNotWrongKey(t *testing.T) {
	dir := t.TempDir()
	// A directory in place of the database fails to open, for a reason that
	// must never read as a wrong key and lead to the file being set aside.
	if err := os.Mkdir(filepath.Join(dir, dbName), 0o700); err != nil {
		t.Fatal(err)
	}
	s, err := Open(t.Context(), dir, testKey)
	if err == nil {
		_ = s.Close()
		t.Fatal("Open of a directory succeeded")
	}
	if errors.Is(err, ErrWrongKey) {
		t.Errorf("got %v, want an error other than ErrWrongKey", err)
	}
}

func TestKeyStaysOutOfTheDSN(t *testing.T) {
	if got := dsn(filepath.Join(t.TempDir(), dbName), testKey); strings.Contains(got, hex.EncodeToString(testKey)) {
		t.Errorf("DSN %q holds the key", got)
	}
}

func TestOpenRejectsKeyOfWrongLength(t *testing.T) {
	for _, key := range [][]byte{nil, {}, testKey[:16], append(slices.Clone(testKey), 0)} {
		dir := t.TempDir()
		if s, err := Open(t.Context(), dir, key); err == nil {
			_ = s.Close()
			t.Errorf("Open with a %d-byte key succeeded", len(key))
		}
		if _, err := os.Stat(filepath.Join(dir, dbName)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%d-byte key: database file created (%v)", len(key), err)
		}
	}
}

func TestHashIsKeyed(t *testing.T) {
	const text = "the same text"
	hashOf := func(t *testing.T, key []byte) string {
		t.Helper()
		s, err := Open(t.Context(), t.TempDir(), key)
		if err != nil {
			t.Fatal(err)
		}
		s, _ = setUpTest(t, s)
		first, second := addText(t, s, text), addText(t, s, text)
		if first.ID != second.ID || count(t, s, "SELECT count(*) FROM items") != 1 {
			t.Errorf("the same text twice: ids %s and %s, want one item", first.ID, second.ID)
		}
		var hash string
		if err := s.db.QueryRowContext(t.Context(), "SELECT hash FROM items").Scan(&hash); err != nil {
			t.Fatal(err)
		}
		return hash
	}
	hash := hashOf(t, testKey)
	plain := sha256.Sum256([]byte(string(KindText) + "\x00" + text))
	if hash == hex.EncodeToString(plain[:]) {
		t.Error("hash is the plain SHA-256 of the content")
	}
	if other := hashOf(t, bytes.Repeat([]byte{0x24}, KeySize)); other == hash {
		t.Error("two keys give the same hash")
	}
}

func TestSourceBundleKept(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	for _, tt := range []struct {
		bundle, want string
	}{
		{"com.apple.Notes", "com.apple.Notes"},
		{"", "com.apple.Notes"}, // a repeat that brings none keeps the first
		{"com.example.b", "com.example.b"},
	} {
		it, err := s.UpsertItem(t.Context(), Clip{Kind: KindText, Text: "x", SourceBundle: tt.bundle})
		if err != nil || it.SourceBundle != tt.want {
			t.Errorf("copy from %q: bundle = %q, %v; want %q", tt.bundle, it.SourceBundle, err, tt.want)
		}
	}
}
