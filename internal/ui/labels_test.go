package ui

import (
	"bytes"
	"errors"
	"log/slog"
	"slices"
	"testing"

	"github.com/tallica/wklejam/internal/store"
)

func newLabelTest(t *testing.T) (*Labels, *Items, *store.Store) {
	t.Helper()
	db, err := store.Open(t.Context(), t.TempDir(), bytes.Repeat([]byte{1}, store.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	items := NewItems(
		db,
		&fakeBoard{},
		&fakeWatcher{},
		&fakePanel{calls: &calls{}},
		&fakePaster{calls: &calls{}},
		&fakeBrowser{},
		nil,
		slog.New(slog.DiscardHandler),
	)
	return NewLabels(db), items, db
}

func TestLabelsListEmpty(t *testing.T) {
	l, _, _ := newLabelTest(t)

	got, err := l.List(t.Context())
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("List = %#v, %v; want an empty, non-nil slice", got, err)
	}
}

func TestLabelsCreateTakesFreshColours(t *testing.T) {
	l, _, _ := newLabelTest(t)
	a, err := l.Create(t.Context(), " work ")
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.Create(t.Context(), "home")
	if err != nil {
		t.Fatal(err)
	}
	if a.Name != "work" || a.Color == "" || a.Color == b.Color {
		t.Errorf("labels %+v and %+v; want a trimmed name and two colours", a, b)
	}
	if err := l.Delete(t.Context(), a.ID); err != nil {
		t.Fatal(err)
	}
	c, err := l.Create(t.Context(), "later")
	if err != nil || c.Color != a.Color {
		t.Errorf("Create = %+v, %v; want the colour %s freed by the delete", c, err, a.Color)
	}
}

func TestNextColorOrder(t *testing.T) {
	wants := []string{
		"#4c9bff", "#34c759", "#ff9f0a", "#ff453a", "#bf5af2", "#30d0c6", "#ff6482", "#a2845e",
		"#4c9bff", "#34c759", // all taken: in turn
	}
	all := make([]store.Label, 0, len(wants))
	for i, want := range wants {
		got := nextColor(all)
		if got != want {
			t.Errorf("colour of label %d = %q, want %q", i+1, got, want)
		}
		all = append(all, store.Label{Color: got})
	}
}

func TestLabelsSetColor(t *testing.T) {
	l, _, _ := newLabelTest(t)
	work, err := l.Create(t.Context(), "work")
	if err != nil {
		t.Fatal(err)
	}
	if err := l.SetColor(t.Context(), work.ID, "#a2845e"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "#000000", "Brown", "#A2845E"} {
		if err := l.SetColor(t.Context(), work.ID, bad); err == nil {
			t.Errorf("SetColor(%q) = nil, want it refused", bad)
		}
	}
	got, err := l.List(t.Context())
	if err != nil || len(got) != 1 || got[0].Color != "#a2845e" {
		t.Errorf("labels = %+v, %v; want the one in brown", got, err)
	}
	if err := l.SetColor(t.Context(), "missing", "#a2845e"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("SetColor of a missing label = %v, want ErrNotFound", err)
	}
}

func TestLabelsRejectBadNames(t *testing.T) {
	l, _, _ := newLabelTest(t)
	a, _ := l.Create(t.Context(), "work")
	b, _ := l.Create(t.Context(), "home")

	if _, err := l.Create(t.Context(), "  "); !errors.Is(err, store.ErrEmptyName) {
		t.Errorf("Create blank = %v, want ErrEmptyName", err)
	}
	if _, err := l.Create(t.Context(), "work"); !errors.Is(err, store.ErrNameTaken) {
		t.Errorf("Create duplicate = %v, want ErrNameTaken", err)
	}
	if err := l.Rename(t.Context(), b.ID, "work"); !errors.Is(err, store.ErrNameTaken) {
		t.Errorf("Rename to a taken name = %v, want ErrNameTaken", err)
	}
	if _, err := l.Create(t.Context(), "WORK"); !errors.Is(err, store.ErrNameTaken) {
		t.Errorf("Create differing in case = %v, want ErrNameTaken", err)
	}
	if err := l.Rename(t.Context(), b.ID, "Work"); !errors.Is(err, store.ErrNameTaken) {
		t.Errorf("Rename differing in case = %v, want ErrNameTaken", err)
	}
	if err := l.Rename(t.Context(), a.ID, "WORK"); err != nil {
		t.Errorf("Rename to its own name in another case = %v, want nil", err)
	}
	if err := l.Rename(t.Context(), a.ID, "office"); err != nil {
		t.Fatal(err)
	}
	got, _ := l.List(t.Context())
	if names := []string{got[0].Name, got[1].Name}; !slices.Equal(names, []string{"home", "office"}) {
		t.Errorf("names = %v, want [home office]", names)
	}
}

func TestAssignShowsOnCardsAndFilters(t *testing.T) {
	l, items, db := newLabelTest(t)
	one, _ := db.UpsertItem(t.Context(), store.Clip{Kind: store.KindText, Text: "one"})
	two, _ := db.UpsertItem(t.Context(), store.Clip{Kind: store.KindText, Text: "two"})
	work, _ := l.Create(t.Context(), "work")
	if err := l.Assign(t.Context(), one.ID, []string{work.ID}); err != nil {
		t.Fatal(err)
	}

	got, err := items.List(t.Context(), work.ID, 0)
	if err != nil || len(got) != 1 || got[0].ID != one.ID || !slices.Equal(got[0].LabelIDs, []string{work.ID}) {
		t.Fatalf("List under the label = %+v, %v; want only the labelled card, carrying its label", got, err)
	}
	all, _ := items.List(t.Context(), "", 0)
	for _, c := range all {
		if c.ID == two.ID && (c.LabelIDs == nil || len(c.LabelIDs) != 0) {
			t.Errorf("unlabelled card LabelIDs = %#v, want an empty, non-nil slice", c.LabelIDs)
		}
	}

	if err := l.Delete(t.Context(), work.ID); err != nil {
		t.Fatal(err)
	}
	all, _ = items.List(t.Context(), "", 0)
	for _, c := range all {
		if len(c.LabelIDs) != 0 {
			t.Errorf("card %s still has labels %v after the label was deleted", c.ID, c.LabelIDs)
		}
	}
}
