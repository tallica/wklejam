package history

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tallica/wklejam/internal/store"
)

// fakeSource is locked so that the Run test can copy while Run polls.
type fakeSource struct {
	mu    sync.Mutex
	count int
	clip  Clip
	reads int
	// during, when set, runs once in the middle of a Read, as another app would.
	during func()
}

func (f *fakeSource) ChangeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.count
}

func (f *fakeSource) Read(context.Context) (Clip, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	c := f.clip
	if f.during != nil {
		f.during()
		f.during = nil
	}
	return c, nil
}

// copy puts c on the fake pasteboard as another app would.
func (f *fakeSource) copy(c Clip) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.count++
	f.clip = c
}

type fakeSink struct {
	settings map[string]string
	items    []store.Clip
	prunes   []int
}

func (f *fakeSink) UpsertItem(_ context.Context, c store.Clip) (store.Item, error) {
	f.items = append(f.items, c)
	return store.Item{}, nil
}

func (f *fakeSink) Prune(_ context.Context, limit int) (int, error) {
	f.prunes = append(f.prunes, limit)
	return 0, nil
}

func (f *fakeSink) Setting(_ context.Context, key string) (string, error) {
	v, ok := f.settings[key]
	if !ok {
		return "", store.ErrNotFound
	}
	return v, nil
}

func (f *fakeSink) SetSetting(_ context.Context, key, value string) error {
	f.settings[key] = value
	return nil
}

func newTest(t *testing.T) (*Watcher, *fakeSource, *fakeSink, *int) {
	t.Helper()
	src := &fakeSource{}
	sink := &fakeSink{settings: map[string]string{SettingLimit: "1000", SettingPaused: "false"}}
	notified := new(int)
	w := New(src, sink, func() { *notified++ }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return w, src, sink, notified
}

func TestUnchangedCountReadsNothing(t *testing.T) {
	w, src, sink, notified := newTest(t)
	src.copy(Clip{Text: "one"})
	w.poll(t.Context())
	w.poll(t.Context())
	if src.reads != 1 || len(sink.items) != 1 || *notified != 1 {
		t.Fatalf("reads %d, items %d, notified %d; want 1 each", src.reads, len(sink.items), *notified)
	}
	if got := sink.items[0]; got.Kind != store.KindText || got.Text != "one" {
		t.Fatalf("recorded %+v", got)
	}
	if len(sink.prunes) != 1 || sink.prunes[0] != 1000 {
		t.Fatalf("prunes %v, want [1000]", sink.prunes)
	}
}

func TestWrittenAfterTheCountChangedIsRecorded(t *testing.T) {
	types := []string{"public.utf8-plain-text"}
	for name, first := range map[string]Clip{"cleared": {}, "types declared": {Types: types}} {
		t.Run(name, func(t *testing.T) {
			w, src, sink, _ := newTest(t)
			src.copy(first)
			w.poll(t.Context())
			src.clip = Clip{Types: types, Text: "late"}
			w.poll(t.Context())
			w.poll(t.Context())
			if len(sink.items) != 1 || sink.items[0].Text != "late" {
				t.Fatalf("recorded %+v, want the text once", sink.items)
			}
		})
	}
}

func TestMarkedItemIsReadOnce(t *testing.T) {
	w, src, _, _ := newTest(t)
	src.copy(Clip{Types: []string{"org.nspasteboard.ConcealedType"}})
	w.poll(t.Context())
	w.poll(t.Context())
	if src.reads != 1 {
		t.Fatalf("%d reads of a marked item, want 1", src.reads)
	}
}

func TestClearedPasteboardIsReadOnlyAFewTimes(t *testing.T) {
	w, src, sink, _ := newTest(t)
	for clears := 1; clears <= 2; clears++ {
		src.copy(Clip{})
		for range 3 * emptyReads {
			w.poll(t.Context())
		}
		if want := clears * emptyReads; src.reads != want || len(sink.items) != 0 {
			t.Fatalf(
				"after %d clears: %d reads, recorded %v; want %d reads, nothing",
				clears,
				src.reads,
				sink.items,
				want,
			)
		}
	}
}

func TestReadDuringAChangeIsReadAgain(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Text: "half of two copies"})
	src.during = func() {
		src.count++
		src.clip = Clip{Text: "second"}
	}
	w.poll(t.Context())
	if len(sink.items) != 0 {
		t.Fatalf("recorded %+v from a pasteboard that changed under the read", sink.items)
	}
	w.poll(t.Context())
	if len(sink.items) != 1 || sink.items[0].Text != "second" {
		t.Fatalf("recorded %+v, want the second copy", sink.items)
	}
}

func TestSkipsMarkedItems(t *testing.T) {
	for _, typ := range []string{
		"org.nspasteboard.ConcealedType", "org.nspasteboard.TransientType",
	} {
		t.Run(typ, func(t *testing.T) {
			w, src, sink, notified := newTest(t)
			src.copy(Clip{Types: []string{"public.utf8-plain-text", typ}, Text: "secret"})
			w.poll(t.Context())
			if len(sink.items) != 0 || *notified != 0 {
				t.Fatalf("recorded %v", sink.items)
			}
		})
	}
}

func TestFilesKeptByPath(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{
		Types:     []string{"public.file-url", "public.utf8-plain-text", "public.tiff"},
		Files:     []string{"/path/to/a.txt", "/path/to/b dir"},
		Text:      "a.txt",
		PNG:       []byte("icon"),
		SourceApp: "Finder",
	})
	w.poll(t.Context())
	want := store.Clip{Kind: store.KindFiles, Text: "/path/to/a.txt\n/path/to/b dir", SourceApp: "Finder"}
	if len(sink.items) != 1 || !equalClip(sink.items[0], want) {
		t.Fatalf("recorded %+v, want %+v", sink.items, want)
	}
}

func TestSkipsFileURLWithoutPaths(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Types: []string{"public.file-url", "public.utf8-plain-text"}, Text: "a.txt"})
	w.poll(t.Context())
	if len(sink.items) != 0 {
		t.Fatalf("recorded %+v", sink.items)
	}
}

func TestSkipsMarkedFiles(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(
		Clip{Types: []string{"public.file-url", "org.nspasteboard.ConcealedType"}, Files: []string{"/path/to/key"}},
	)
	w.poll(t.Context())
	if len(sink.items) != 0 {
		t.Fatalf("recorded %+v", sink.items)
	}
}

func TestSkipsBlankAndOversize(t *testing.T) {
	for name, c := range map[string]Clip{
		"empty":      {},
		"blank":      {Text: " \n\t"},
		"long text":  {Text: strings.Repeat("a", maxText+1)},
		"large only": {PNG: make([]byte, maxImage+1)},
	} {
		t.Run(name, func(t *testing.T) {
			w, src, sink, _ := newTest(t)
			src.copy(c)
			w.poll(t.Context())
			if len(sink.items) != 0 {
				t.Fatalf("recorded %d items", len(sink.items))
			}
		})
	}
}

func TestKeepsAtSizeLimits(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Text: strings.Repeat("a", maxText)})
	w.poll(t.Context())
	src.copy(Clip{PNG: make([]byte, maxImage)})
	w.poll(t.Context())
	if len(sink.items) != 2 {
		t.Fatalf("recorded %d items, want 2", len(sink.items))
	}
}

func TestImagePreferredOverText(t *testing.T) {
	w, src, sink, _ := newTest(t)
	png := []byte("png")
	src.copy(Clip{Text: "caption", PNG: png, Width: 3, Height: 2, SourceApp: "Preview"})
	w.poll(t.Context())
	want := store.Clip{Kind: store.KindImage, PNG: png, Width: 3, Height: 2, SourceApp: "Preview"}
	if len(sink.items) != 1 || !equalClip(sink.items[0], want) {
		t.Fatalf("recorded %+v, want %+v", sink.items, want)
	}
}

func TestOversizeImageFallsBackToText(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Text: "cells", PNG: make([]byte, maxImage+1)})
	w.poll(t.Context())
	if len(sink.items) != 1 || sink.items[0].Kind != store.KindText || sink.items[0].Text != "cells" {
		t.Fatalf("recorded %+v", sink.items)
	}
}

func TestFormattedTextBeatsImage(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Text: "cells", RTF: []byte("{\\rtf1}"), PNG: []byte("png")})
	w.poll(t.Context())
	want := store.Clip{Kind: store.KindText, Text: "cells", RTF: []byte("{\\rtf1}")}
	if len(sink.items) != 1 || !equalClip(sink.items[0], want) {
		t.Fatalf("recorded %+v, want %+v", sink.items, want)
	}
}

func TestOversizeTextWithRTFFallsToImage(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Text: strings.Repeat("a", maxText+1), RTF: []byte("{\\rtf1}"), PNG: []byte("png")})
	w.poll(t.Context())
	if len(sink.items) != 1 || sink.items[0].Kind != store.KindImage {
		t.Fatalf("recorded %+v", sink.items)
	}
}

func TestImageWithHTMLButNoTextStaysImage(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{HTML: []byte("<img src=x>"), PNG: []byte("png"), Width: 1, Height: 1})
	w.poll(t.Context())
	if len(sink.items) != 1 || sink.items[0].Kind != store.KindImage || sink.items[0].HTML != nil {
		t.Fatalf("recorded %+v", sink.items)
	}
}

func TestBlankTextWithRTFFallsToImage(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Text: " ", RTF: []byte("{\\rtf1}"), PNG: []byte("png")})
	w.poll(t.Context())
	if len(sink.items) != 1 || sink.items[0].Kind != store.KindImage {
		t.Fatalf("recorded %+v", sink.items)
	}
}

func TestOversizeRichIsDroppedPerFormat(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Text: "page", RTF: make([]byte, maxRich+1), HTML: []byte("<b>page</b>")})
	w.poll(t.Context())
	want := store.Clip{Kind: store.KindText, Text: "page", HTML: []byte("<b>page</b>")}
	if len(sink.items) != 1 || !equalClip(sink.items[0], want) {
		t.Fatalf("recorded %+v, want %+v", sink.items, want)
	}
	src.copy(Clip{Text: "both", RTF: make([]byte, maxRich+1), HTML: make([]byte, maxRich+1)})
	w.poll(t.Context())
	want = store.Clip{Kind: store.KindText, Text: "both"}
	if len(sink.items) != 2 || !equalClip(sink.items[1], want) {
		t.Fatalf("recorded %+v, want %+v", sink.items[1], want)
	}
}

func TestSkipsMarkedFormattedText(t *testing.T) {
	w, src, sink, _ := newTest(t)
	src.copy(Clip{Types: []string{"org.nspasteboard.ConcealedType"}, Text: "secret", RTF: []byte("{\\rtf1}")})
	w.poll(t.Context())
	if len(sink.items) != 0 {
		t.Fatalf("recorded %+v", sink.items)
	}
}

func TestOwnWriteNotRecaptured(t *testing.T) {
	w, src, sink, _ := newTest(t)
	err := w.OwnWrite(func() (int, error) {
		src.copy(Clip{Text: "chosen"})
		return src.count, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	w.poll(t.Context())
	if src.reads != 0 || len(sink.items) != 0 {
		t.Fatalf("reads %d, recorded %v", src.reads, sink.items)
	}
	src.copy(Clip{Text: "next"})
	w.poll(t.Context())
	if len(sink.items) != 1 {
		t.Fatalf("recorded %d items after another copy, want 1", len(sink.items))
	}
}

func TestOwnWriteErrorKeepsWatching(t *testing.T) {
	w, src, sink, _ := newTest(t)
	failed := errors.New("write failed")
	if err := w.OwnWrite(func() (int, error) { return 0, failed }); !errors.Is(err, failed) {
		t.Fatalf("OwnWrite error %v, want %v", err, failed)
	}
	src.copy(Clip{Text: "one"})
	w.poll(t.Context())
	if len(sink.items) != 1 {
		t.Fatalf("recorded %d items, want 1", len(sink.items))
	}
}

func TestPausedRecordsNothing(t *testing.T) {
	w, src, sink, _ := newTest(t)
	if err := w.SetPaused(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	src.copy(Clip{Text: "while paused"})
	w.poll(t.Context())
	if src.reads != 0 || len(sink.items) != 0 {
		t.Fatalf("reads %d, recorded %v", src.reads, sink.items)
	}
	if err := w.SetPaused(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	w.poll(t.Context())
	if len(sink.items) != 0 {
		t.Fatal("recorded the item copied while paused after resuming")
	}
}

func TestUnreadablePausedCountsAsPaused(t *testing.T) {
	for name, settings := range map[string]map[string]string{
		"invalid": {SettingLimit: "1000", SettingPaused: "maybe"},
		"missing": {SettingLimit: "1000"},
	} {
		t.Run(name, func(t *testing.T) {
			w, src, sink, _ := newTest(t)
			sink.settings = settings
			if paused, err := w.Paused(t.Context()); !paused || err == nil {
				t.Fatalf("Paused() = %v, %v; want true and an error", paused, err)
			}
			src.copy(Clip{Text: "one"})
			w.poll(t.Context())
			if len(sink.items) != 0 {
				t.Fatalf("recorded %v", sink.items)
			}
		})
	}
}

func TestInvalidLimitDoesNotPrune(t *testing.T) {
	for _, limit := range []string{"0", "-5", "lots", ""} {
		t.Run(limit, func(t *testing.T) {
			w, src, sink, notified := newTest(t)
			sink.settings[SettingLimit] = limit
			src.copy(Clip{Text: "one"})
			w.poll(t.Context())
			if len(sink.items) != 1 || len(sink.prunes) != 0 || *notified != 1 {
				t.Fatalf("items %d, prunes %v, notified %d", len(sink.items), sink.prunes, *notified)
			}
		})
	}
}

func TestRunSkipsPreLaunchClipAndPollsOnTicks(t *testing.T) {
	w, src, sink, _ := newTest(t)
	ticks := make(chan time.Time)
	w.ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }
	recorded := make(chan struct{})
	w.notify = func() { recorded <- struct{}{} }
	src.copy(Clip{Text: "copied before launch"})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Run(ctx)
	}()
	// tick reports false when a poll records instead of taking the tick.
	tick := func() bool {
		select {
		case ticks <- time.Time{}:
			return true
		case <-recorded:
			return false
		}
	}
	// Run takes a tick only between polls, so after the second tick the first
	// poll, which must find nothing new, has finished.
	for range 2 {
		if !tick() {
			t.Fatal("recorded the clip copied before Run started")
		}
	}
	src.copy(Clip{Text: "two"})
	// The poll now running or the next one records it; notify is the last
	// thing a poll does, so sink is the test's once it is received.
	for tick() {
	}
	if len(sink.items) != 1 || sink.items[0].Text != "two" {
		t.Fatalf("recorded %+v, want only two", sink.items)
	}
	cancel()
	<-done
}

func equalClip(a, b store.Clip) bool {
	return a.Kind == b.Kind && a.Text == b.Text && bytes.Equal(a.PNG, b.PNG) &&
		bytes.Equal(a.RTF, b.RTF) && bytes.Equal(a.HTML, b.HTML) &&
		a.Width == b.Width && a.Height == b.Height && a.SourceApp == b.SourceApp
}
