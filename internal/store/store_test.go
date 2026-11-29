package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func openTest(t *testing.T, dir string) (*Store, *clock) {
	t.Helper()
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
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
	if err := s.db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&version); err != nil || version != 1 {
		t.Errorf("user_version = %d, %v; want 1", version, err)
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
	if s, err := Open(t.Context(), dir); err == nil {
		_ = s.Close()
		t.Fatal("Open of a newer schema succeeded")
	}
}

func TestSettings(t *testing.T) {
	s, _ := openTest(t, t.TempDir())
	for key, want := range map[string]string{"history.limit": "1000", "history.paused": "false"} {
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
	s, _ := openTest(t, t.TempDir())
	png := []byte("\x89PNG fake")
	it, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: png, Width: 2, Height: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(it.ImagePath); err != nil || !bytes.Equal(got, png) {
		t.Fatalf("image file = %q, %v", got, err)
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
	if _, err := os.Stat(it.ImagePath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("image file after delete: %v", err)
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
	if err := s.SaveSnippet(t.Context(), it.ID, " one ", " sql "); err != nil {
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
	if err := s.SaveSnippet(t.Context(), snippet.ID, "deploy script", "sh"); err != nil {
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
	if got, err := s.Get(t.Context(), it.ID); err != nil || got.ImagePath != it.ImagePath {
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

func TestDeletedTextLeavesNoBytesInFile(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	const secret = "zebra-quartz-8841-secret"
	it := addText(t, s, secret)
	checkpoint := func() []byte {
		t.Helper()
		if _, err := s.db.ExecContext(t.Context(), "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, dbName))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// Guards the check below: the text does reach the file while the item lives.
	if !bytes.Contains(checkpoint(), []byte(secret)) {
		t.Fatal("text not found in the database file before the delete")
	}
	if err := s.SoftDelete(t.Context(), it.ID); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(checkpoint(), []byte(secret)) {
		t.Error("deleted text is still in the database file")
	}
}
