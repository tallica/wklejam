package ui

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tallica/wklejam/internal/store"
)

type fakeStore struct {
	fakeImages
	items    map[string]store.Item
	touched  []string
	touchErr error
	calls    *calls
	searched []string // query and label of each Search
	found    []store.Item
	rich     map[string][2][]byte // RTF and HTML by item id
	richRead []string
}

func (f *fakeStore) ReadRich(_ context.Context, id string) (rtf, html []byte, err error) {
	f.richRead = append(f.richRead, id)
	r, ok := f.rich[id]
	if !ok {
		return nil, nil, store.ErrNotFound
	}
	return r[0], r[1], nil
}

func (f *fakeStore) Search(_ context.Context, query, labelID string, _ int) ([]store.Item, error) {
	f.searched = append(f.searched, query+"|"+labelID)
	return f.found, nil
}

func (f *fakeStore) List(context.Context, string, int) ([]store.Item, error) {
	out := make([]store.Item, 0, len(f.items))
	for _, it := range f.items {
		out = append(out, it)
	}
	return out, nil
}

func (f *fakeStore) Get(_ context.Context, id string) (store.Item, error) {
	it, ok := f.items[id]
	if !ok {
		return store.Item{}, store.ErrNotFound
	}
	return it, nil
}

func (f *fakeStore) Touch(_ context.Context, id string) error {
	f.touched = append(f.touched, id)
	if f.calls != nil {
		*f.calls = append(*f.calls, "touch")
	}
	return f.touchErr
}

func (f *fakeStore) SoftDelete(_ context.Context, id string) error {
	delete(f.items, id)
	return nil
}

func (f *fakeStore) SetPinned(_ context.Context, id string, pinned bool) error {
	it := f.items[id]
	it.Pinned = pinned
	f.items[id] = it
	return nil
}

func (f *fakeStore) SaveSnippet(_ context.Context, id, text, title, language string) error {
	it := f.items[id]
	it.Text, it.Title, it.Language, it.Pinned = text, title, language, true
	f.items[id] = it
	return nil
}

func (f *fakeStore) CreateSnippet(_ context.Context, text, title, language string) (store.Item, error) {
	it := store.Item{
		ID: "new", Kind: store.KindText, Text: text, Title: title, Language: language, Pinned: true,
	}
	f.items[it.ID] = it
	return it, nil
}

func (f *fakeStore) SetText(_ context.Context, id, text string) error {
	it := f.items[id]
	it.Text = text
	f.items[id] = it
	return nil
}

func (f *fakeStore) UpsertItem(_ context.Context, c store.Clip) (store.Item, error) {
	it := store.Item{ID: "added", Kind: c.Kind, Text: c.Text, SourceApp: c.SourceApp, SourceBundle: c.SourceBundle}
	f.items[it.ID] = it
	return it, nil
}

type fakeBoard struct {
	text  string
	rtf   []byte
	html  []byte
	png   []byte
	files []string
	count int
	err   error
}

func (f *fakeBoard) WriteText(text string, rtf, html []byte) (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.text, f.rtf, f.html = text, rtf, html
	f.count++
	return f.count, nil
}

func (f *fakeBoard) WritePNG(data []byte) (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.png = data
	f.count++
	return f.count, nil
}

func (f *fakeBoard) WriteFiles(paths []string) (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	f.files = paths
	f.count++
	return f.count, nil
}

// fakeWatcher records the change count each own write leaves.
type fakeWatcher struct{ last []int }

func (f *fakeWatcher) OwnWrite(write func() (int, error)) error {
	n, err := write()
	if err != nil {
		return err
	}
	f.last = append(f.last, n)
	return nil
}

// calls is the order the store, the panel and the paster are used in.
type calls []string

type fakePanel struct {
	hidden int
	calls  *calls
}

func (f *fakePanel) Hide() {
	f.hidden++
	*f.calls = append(*f.calls, "hide")
}

// fakePaster is not trusted until a test says so.
type fakePaster struct {
	trusted, back bool
	err           error
	calls         *calls
}

func (f *fakePaster) Trusted() bool { return f.trusted }

func (f *fakePaster) Reactivate() bool {
	*f.calls = append(*f.calls, "reactivate")
	return f.back
}

func (f *fakePaster) PostCmdV() error {
	*f.calls = append(*f.calls, "post")
	return f.err
}

type fakeBrowser struct{ opened []string }

func (f *fakeBrowser) OpenURL(u string) error {
	f.opened = append(f.opened, u)
	return nil
}

func newTest(items ...store.Item) (*Items, *fakeStore, *fakeBoard, *fakeWatcher, *fakePanel) {
	i, s, b, w, p, _ := newPasteTest(items...)
	return i, s, b, w, p
}

func newPasteTest(items ...store.Item) (*Items, *fakeStore, *fakeBoard, *fakeWatcher, *fakePanel, *fakePaster) {
	s := &fakeStore{items: map[string]store.Item{}, fakeImages: fakeImages{}}
	for _, it := range items {
		s.items[it.ID] = it
	}
	c := &calls{}
	s.calls = c
	b, w, p, ps := &fakeBoard{}, &fakeWatcher{}, &fakePanel{calls: c}, &fakePaster{calls: c}
	i := NewItems(s, b, w, p, ps, &fakeBrowser{}, nil, slog.New(slog.DiscardHandler))
	i.delay = 0
	return i, s, b, w, p, ps
}

func TestChooseText(t *testing.T) {
	i, s, b, w, p := newTest(store.Item{ID: "a", Kind: store.KindText, Text: "hello"})

	out, err := i.Choose(t.Context(), "a", true, false)
	if err != nil || out != NoGrant {
		t.Fatalf("Choose = %q, %v; want %q, nil", out, err, NoGrant)
	}
	if b.text != "hello" {
		t.Errorf("pasteboard text = %q, want hello", b.text)
	}
	if len(w.last) != 1 || w.last[0] != b.count {
		t.Errorf("own writes = %v, want the write's change count %d", w.last, b.count)
	}
	if len(s.touched) != 1 || s.touched[0] != "a" {
		t.Errorf("touched = %v, want [a]", s.touched)
	}
	if p.hidden != 1 {
		t.Errorf("panel hidden %d times, want 1", p.hidden)
	}
}

func TestChoosePastes(t *testing.T) {
	i, s, b, _, _, ps := newPasteTest(store.Item{ID: "a", Kind: store.KindText, Text: "hello"})
	ps.trusted, ps.back = true, true

	out, err := i.Choose(t.Context(), "a", true, false)
	if err != nil || out != Pasted {
		t.Fatalf("Choose = %q, %v; want %q, nil", out, err, Pasted)
	}
	if want := (calls{"touch", "hide", "reactivate", "post"}); !slices.Equal(*ps.calls, want) {
		t.Errorf("calls = %v, want %v", *ps.calls, want)
	}
	if b.text != "hello" || len(s.touched) != 1 {
		t.Errorf("pasteboard text %q, touched %v; want hello, [a]", b.text, s.touched)
	}
}

func TestChooseCopiesOnly(t *testing.T) {
	tests := []struct {
		name          string
		paste         bool
		trusted, back bool
		postErr       error
		want          Outcome
		calls         calls
	}{
		{"copy asked", false, true, true, nil, Copied, calls{"touch", "hide"}},
		{"no Accessibility grant", true, false, true, nil, NoGrant, calls{"touch", "hide"}},
		{"no app to return to", true, true, false, nil, NoApp, calls{"touch", "hide", "reactivate"}},
		{
			"post fails",
			true,
			true,
			true,
			errors.New("no event"),
			PasteFailed,
			calls{"touch", "hide", "reactivate", "post"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i, s, b, _, _, ps := newPasteTest(store.Item{ID: "a", Kind: store.KindText, Text: "hello"})
			ps.trusted, ps.back, ps.err = tt.trusted, tt.back, tt.postErr

			out, err := i.Choose(t.Context(), "a", tt.paste, false)
			if err != nil || out != tt.want {
				t.Fatalf("Choose = %q, %v; want %q, nil", out, err, tt.want)
			}
			if !slices.Equal(*ps.calls, tt.calls) {
				t.Errorf("calls = %v, want %v", *ps.calls, tt.calls)
			}
			if b.text != "hello" || len(s.touched) != 1 {
				t.Errorf("pasteboard text %q, touched %v; want hello, [a]", b.text, s.touched)
			}
		})
	}
}

func TestChooseTouchFailureAfterPaste(t *testing.T) {
	i, s, _, _, _, ps := newPasteTest(store.Item{ID: "a", Kind: store.KindText, Text: "hello"})
	ps.trusted, ps.back = true, true
	s.touchErr = errors.New("database is locked")
	var log bytes.Buffer
	i.log = slog.New(slog.NewTextHandler(&log, nil))

	out, err := i.Choose(t.Context(), "a", true, false)
	if err != nil || out != Pasted {
		t.Fatalf("Choose = %q, %v; want %q, nil", out, err, Pasted)
	}
	if !strings.Contains(log.String(), "database is locked") {
		t.Errorf("log = %q, want the Touch error", log.String())
	}
}

func TestChooseCancelledBeforePaste(t *testing.T) {
	i, _, _, _, _, ps := newPasteTest(store.Item{ID: "a", Kind: store.KindText, Text: "hello"})
	ps.trusted, ps.back = true, true
	i.delay = time.Hour
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	out, err := i.Choose(ctx, "a", true, false)
	if err != nil || out != PasteFailed {
		t.Errorf("Choose = %q, %v; want %q, nil", out, err, PasteFailed)
	}
	if slices.Contains(*ps.calls, "post") {
		t.Errorf("calls = %v, want no post after cancel", *ps.calls)
	}
}

func TestChooseImage(t *testing.T) {
	data := []byte("\x89PNG fake")
	i, s, b, _, _ := newTest(store.Item{ID: "a", Kind: store.KindImage, ImageName: "a.bin"})
	s.fakeImages["a.bin"] = data

	if _, err := i.Choose(t.Context(), "a", false, false); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.png, data) || b.text != "" {
		t.Errorf("pasteboard png = %q, text = %q; want the file and no text", b.png, b.text)
	}
	if len(s.touched) != 1 {
		t.Errorf("touched = %v, want [a]", s.touched)
	}
}

func TestChooseFiles(t *testing.T) {
	i, _, b, _, _ := newTest(store.Item{ID: "a", Kind: store.KindFiles, Text: "/path/to/a.txt\n/path/to/b dir"})

	if _, err := i.Choose(t.Context(), "a", false, false); err != nil {
		t.Fatal(err)
	}
	if want := []string{"/path/to/a.txt", "/path/to/b dir"}; !slices.Equal(b.files, want) || b.text != "" {
		t.Errorf("pasteboard files = %q, text = %q; want %q and no text", b.files, b.text, want)
	}
}

func TestChooseFailureLeavesPanelAndHistory(t *testing.T) {
	i, s, b, _, p := newTest(
		store.Item{ID: "text", Kind: store.KindText, Text: "x"},
		store.Item{ID: "image", Kind: store.KindImage, ImageName: "gone.bin"},
	)
	b.err = errors.New("pasteboard busy")

	for _, id := range []string{"text", "image", "missing"} {
		if _, err := i.Choose(t.Context(), id, false, false); err == nil {
			t.Errorf("Choose(%s): err = nil, want a failure", id)
		}
	}
	if len(s.touched) != 0 || p.hidden != 0 {
		t.Errorf("touched %v, hidden %d times; want neither after failed writes", s.touched, p.hidden)
	}
}

func TestChooseFormatted(t *testing.T) {
	tests := []struct {
		name      string
		formatted bool
		plain     bool
		rtf, html string
		readsRich bool
	}{
		{"formatted", true, false, "{\\rtf1 hi}", "<b>hi</b>", true},
		{"formatted, asked plain", true, true, "", "", false},
		{"not formatted", false, false, "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i, s, b, _, _ := newTest(store.Item{ID: "a", Kind: store.KindText, Text: "hi", Formatted: tt.formatted})
			s.rich = map[string][2][]byte{"a": {[]byte("{\\rtf1 hi}"), []byte("<b>hi</b>")}}

			if _, err := i.Choose(t.Context(), "a", false, tt.plain); err != nil {
				t.Fatal(err)
			}
			if b.text != "hi" || string(b.rtf) != tt.rtf || string(b.html) != tt.html {
				t.Errorf("pasteboard %q, rtf %q, html %q; want hi, %q, %q", b.text, b.rtf, b.html, tt.rtf, tt.html)
			}
			if (len(s.richRead) > 0) != tt.readsRich {
				t.Errorf("ReadRich calls %v, want reads %v", s.richRead, tt.readsRich)
			}
		})
	}
}

func TestChooseFormattedReadFailure(t *testing.T) {
	i, s, b, _, p := newTest(store.Item{ID: "a", Kind: store.KindText, Text: "hi", Formatted: true})

	if _, err := i.Choose(t.Context(), "a", false, false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("Choose: err = %v, want ErrNotFound", err)
	}
	if b.count != 0 || len(s.touched) != 0 || p.hidden != 0 {
		t.Errorf("writes %d, touched %v, hidden %d; want none", b.count, s.touched, p.hidden)
	}
}

func TestListCards(t *testing.T) {
	used := time.UnixMilli(1_800_000_000_000)
	long := strings.Repeat("line\n", 20)
	i, _, _, _, _ := newTest(
		store.Item{ID: "t", Kind: store.KindText, Text: long, SourceApp: "Notes", Pinned: true, UsedAt: used},
		store.Item{ID: "i", Kind: store.KindImage, ImageName: "i.bin", Width: 3, Height: 2},
		store.Item{ID: "f", Kind: store.KindFiles, Text: strings.TrimSuffix(strings.Repeat("/path/to/f\n", 12), "\n")},
		store.Item{ID: "r", Kind: store.KindText, Text: "bold", Formatted: true},
	)

	cards, err := i.List(t.Context(), "", 0)
	if err != nil || len(cards) != 4 {
		t.Fatalf("List = %v, %v", cards, err)
	}
	byID := map[string]Card{}
	for _, c := range cards {
		byID[c.ID] = c
	}
	text := byID["t"]
	if want := strings.TrimSuffix(strings.Repeat("line\n", previewLines), "\n"); text.Text != want {
		t.Errorf("text preview = %q, want the first %d lines", text.Text, previewLines)
	}
	if text.Chars != len(long) || byID["i"].Chars != 0 {
		t.Errorf("chars: text %d, image %d; want %d and 0", text.Chars, byID["i"].Chars, len(long))
	}
	if text.Kind != "text" || text.SourceApp != "Notes" || !text.Pinned || text.UsedAt != used.UnixMilli() {
		t.Errorf("text card = %+v", text)
	}
	if img := byID["i"]; img.Image != "/images/i.png" || img.Width != 3 || img.Height != 2 || img.Kind != "image" {
		t.Errorf("image card = %+v", img)
	}
	if f := byID["f"]; f.Files != 12 || byID["t"].Files != 0 {
		t.Errorf("files card counts %d files, text card %d; want 12 and 0", f.Files, byID["t"].Files)
	}
	if !byID["r"].Formatted || text.Formatted {
		t.Errorf("formatted: rich card %v, plain card %v; want true and false", byID["r"].Formatted, text.Formatted)
	}
}

func TestSearchCards(t *testing.T) {
	i, s, _, _, _ := newTest()
	s.found = []store.Item{{ID: "a", Kind: store.KindText, Text: "alpha beta", SourceApp: "Notes"}}

	got, err := i.Search(t.Context(), "alp", "work")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.searched, []string{"alp|work"}) {
		t.Errorf("store searched %v, want the query and label passed through", s.searched)
	}
	if len(got) != 1 || got[0].ID != "a" || got[0].Text != "alpha beta" || got[0].SourceApp != "Notes" {
		t.Errorf("Search = %+v, want the found item as a card", got)
	}

	s.found = nil
	if got, err := i.Search(t.Context(), "zzz", ""); err != nil || got == nil || len(got) != 0 {
		t.Errorf("Search with no match = %#v, %v, want an empty non-nil slice", got, err)
	}
}

func TestPreview(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"one\ntwo\n", "one\ntwo"},
		{strings.Repeat("a", previewBytes+5), strings.Repeat("a", previewBytes)},
		// A cut inside a two-byte rune drops the whole rune.
		{strings.Repeat("a", previewBytes-1) + "é", strings.Repeat("a", previewBytes-1)},
	}
	for _, tt := range tests {
		if got := preview(tt.in); got != tt.want {
			t.Errorf("preview(%.20q…) = %.20q…, want %.20q…", tt.in, got, tt.want)
		}
	}
}

func TestDeleteAndPin(t *testing.T) {
	i, s, _, _, _ := newTest(store.Item{ID: "a"}, store.Item{ID: "b"})
	if err := i.SetPinned(t.Context(), "a", true); err != nil || !s.items["a"].Pinned {
		t.Errorf("SetPinned: %v, pinned %v", err, s.items["a"].Pinned)
	}
	if err := i.Delete(t.Context(), "b"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.items["b"]; ok {
		t.Error("b still kept after Delete")
	}
}

func TestSaveSnippet(t *testing.T) {
	i, s, _, _, _ := newTest(store.Item{ID: "a", Kind: store.KindText, Text: "select 1"})

	if err := i.SaveSnippet(t.Context(), "a", " select 2\n", "one", "sql"); err != nil {
		t.Fatal(err)
	}
	cards, err := i.List(t.Context(), "", 0)
	if err != nil || len(cards) != 1 {
		t.Fatalf("List = %v, %v", cards, err)
	}
	if c := cards[0]; c.Title != "one" || c.Language != "sql" || !c.Pinned {
		t.Errorf("card = %+v, want the title, language and pin of a snippet", c)
	}
	if got := s.items["a"].Text; got != " select 2\n" {
		t.Errorf("text = %q, want it kept exactly as given", got)
	}

	if err := i.SaveSnippet(t.Context(), "a", "select 3", "  ", "sql"); err == nil {
		t.Error("SaveSnippet with a blank title returned nil, want an error")
	}
	if err := i.SaveSnippet(t.Context(), "a", " \n\t", "two", "sql"); err == nil {
		t.Error("SaveSnippet with a blank text returned nil, want an error")
	}
	if got := s.items["a"]; got.Title != "one" || got.Text != " select 2\n" {
		t.Errorf("item = %+v after blank saves, want it as saved first", got)
	}
}

func TestText(t *testing.T) {
	long := strings.Repeat("line\n", previewLines+5)
	i, _, _, _, _ := newTest(
		store.Item{ID: "a", Kind: store.KindText, Text: long},
		store.Item{ID: "i", Kind: store.KindImage},
	)
	if got, err := i.Text(t.Context(), "a"); err != nil || got != long {
		t.Errorf("Text = %d bytes, %v; want all %d", len(got), err, len(long))
	}
	if _, err := i.Text(t.Context(), "i"); err == nil {
		t.Error("Text on an image returned nil, want an error")
	}
	if _, err := i.Text(t.Context(), "missing"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Text(missing): err = %v, want ErrNotFound", err)
	}
}

func TestCreateSnippet(t *testing.T) {
	i, s, _, _, _ := newTest()

	c, err := i.CreateSnippet(t.Context(), " make lint\n", "lint", "sh")
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != "new" || c.Text != " make lint" || c.Title != "lint" || c.Language != "sh" || !c.Pinned {
		t.Errorf("card = %+v, want the created snippet with its id", c)
	}
	if got := s.items["new"].Text; got != " make lint\n" {
		t.Errorf("text = %q, want it kept exactly as given", got)
	}

	delete(s.items, "new")
	if _, err := i.CreateSnippet(t.Context(), "make test", " ", "sh"); err == nil {
		t.Error("CreateSnippet with a blank title returned nil, want an error")
	}
	if _, err := i.CreateSnippet(t.Context(), " \n\t", "test", "sh"); err == nil {
		t.Error("CreateSnippet with a blank text returned nil, want an error")
	}
	if len(s.items) != 0 {
		t.Errorf("items = %+v after blank creates, want none", s.items)
	}
}

func TestSaveSnippetRefusesImages(t *testing.T) {
	i, s, _, _, _ := newTest(store.Item{ID: "i", Kind: store.KindImage})

	if err := i.SaveSnippet(t.Context(), "i", "text", "pic", "go"); err == nil {
		t.Error("SaveSnippet on an image returned nil, want an error")
	}
	if s.items["i"].Pinned || s.items["i"].Title != "" {
		t.Errorf("image = %+v, want it untouched", s.items["i"])
	}
}

func TestOpen(t *testing.T) {
	i, _, _, _, p := newTest(store.Item{ID: "a", Kind: store.KindText, Text: " https://example.com/a?b=c\n"})
	web := &fakeBrowser{}
	i.web = web

	if err := i.Open(t.Context(), "a"); err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	if want := []string{"https://example.com/a?b=c"}; !slices.Equal(web.opened, want) {
		t.Errorf("opened = %v, want %v", web.opened, want)
	}
	if p.hidden != 1 {
		t.Errorf("panel hidden %d times, want 1", p.hidden)
	}
}

func TestOpenRefusesOtherText(t *testing.T) {
	for _, it := range []store.Item{
		{Kind: store.KindText, Text: "file:///etc/passwd"},
		{Kind: store.KindText, Text: "javascript:alert(1)"},
		{Kind: store.KindText, Text: "x-apple.systempreferences:com.apple.preference"},
		{Kind: store.KindText, Text: "https://example.com and more"},
		{Kind: store.KindText, Text: "https://a.example\nhttps://b.example"},
		{Kind: store.KindText, Text: "https:///no-host"},
		{Kind: store.KindText, Text: "example.com"},
		{Kind: store.KindImage, Text: "https://example.com"},
	} {
		it.ID = "a"
		i, _, _, _, p := newTest(it)
		web := &fakeBrowser{}
		i.web = web
		if err := i.Open(t.Context(), "a"); !errors.Is(err, ErrNotURL) {
			t.Errorf("Open(%q) = %v, want ErrNotURL", it.Text, err)
		}
		if len(web.opened) != 0 || p.hidden != 0 {
			t.Errorf("Open(%q) opened %v, hid %d times; want nothing", it.Text, web.opened, p.hidden)
		}
	}
}

func TestFilesSize(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if err := os.WriteFile(a, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	i, _, _, _, _ := newTest(
		store.Item{ID: "files", Kind: store.KindFiles, Text: a + "\n" + b},
		store.Item{ID: "folder", Kind: store.KindFiles, Text: a + "\n" + dir},
		store.Item{ID: "gone", Kind: store.KindFiles, Text: filepath.Join(dir, "gone")},
		store.Item{ID: "text", Kind: store.KindText, Text: "hi"},
	)
	for id, want := range map[string]int64{"files": 8, "folder": -1, "gone": -1} {
		if got, err := i.FilesSize(t.Context(), id); err != nil || got != want {
			t.Errorf("FilesSize(%s) = %d, %v; want %d", id, got, err, want)
		}
	}
	if _, err := i.FilesSize(t.Context(), "text"); err == nil {
		t.Error("FilesSize of a text card succeeded")
	}
}

func TestSetText(t *testing.T) {
	i, s, _, _, _ := newTest(
		store.Item{ID: "a", Kind: store.KindText, Text: "git pull"},
		store.Item{ID: "f", Kind: store.KindFiles, Text: "/path/to/a.txt"},
	)
	if err := i.SetText(t.Context(), "a", " git pull --rebase\n"); err != nil {
		t.Fatal(err)
	}
	if got := s.items["a"].Text; got != " git pull --rebase\n" {
		t.Errorf("text = %q, want it kept exactly as given", got)
	}
	if err := i.SetText(t.Context(), "a", " \n\t"); err == nil {
		t.Error("SetText with a blank text returned nil, want an error")
	}
	if err := i.SetText(t.Context(), "f", "/path/to/b.txt"); err == nil {
		t.Error("SetText on a files card returned nil, want an error")
	}
	if got := s.items["f"].Text; got != "/path/to/a.txt" {
		t.Errorf("files card text = %q, want it untouched", got)
	}
}

func TestAddText(t *testing.T) {
	i, s, _, _, _ := newTest(store.Item{
		ID: "a", Kind: store.KindText, Text: "make", SourceApp: "Terminal", SourceBundle: "com.apple.Terminal",
	})
	c, err := i.AddText(t.Context(), "a", "make test\n")
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != "added" || s.items["added"].Text != "make test\n" || c.Pinned {
		t.Errorf("card = %+v, want the added card with its id, unpinned", c)
	}
	if got := s.items["added"]; got.SourceApp != "Terminal" || got.SourceBundle != "com.apple.Terminal" {
		t.Errorf("source = %q, %q; want the edited card's app", got.SourceApp, got.SourceBundle)
	}
	delete(s.items, "added")
	if _, err := i.AddText(t.Context(), "a", "  "); err == nil {
		t.Error("AddText with a blank text returned nil, want an error")
	}
	if _, err := i.AddText(t.Context(), "missing", "x"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("AddText(missing): err = %v, want ErrNotFound", err)
	}
	if len(s.items) != 1 {
		t.Errorf("items = %+v after refused adds, want only the original", s.items)
	}
}
