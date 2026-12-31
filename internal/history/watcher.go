// Package history records what is copied: it watches a pasteboard for changes
// and stores each new item that passes the capture policy.
package history

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tallica/wklejam/internal/store"
)

const (
	// Interval is how often the pasteboard is polled: macOS has no
	// clipboard-changed notification, only a change count.
	Interval = 250 * time.Millisecond

	SettingLimit  = "history.limit"
	SettingPaused = "history.paused"

	maxText  = 1 << 20
	maxImage = 10 << 20
	maxRich  = 2 << 20

	// emptyReads is how many polls in a row may find a changed pasteboard empty
	// before it counts as such: an app clears it or declares its types first and
	// writes after, and only the first step changes the count.
	emptyReads = 4
)

// skipTypes mark an item as not to be recorded: the nspasteboard.org types
// password managers set.
var skipTypes = []string{
	"org.nspasteboard.ConcealedType",
	"org.nspasteboard.TransientType",
}

const fileURLType = "public.file-url"

// Clip is what the pasteboard holds: its types, the paths of the files it
// references, and its text, the RTF and HTML copied with it, and its image (as
// PNG) where it has them.
type Clip struct {
	Types        []string
	Files        []string
	Text         string
	RTF          []byte
	HTML         []byte
	PNG          []byte
	Width        int
	Height       int
	SourceApp    string
	SourceBundle string
}

type Source interface {
	// ChangeCount changes whenever anything writes to the pasteboard.
	ChangeCount() int
	Read(ctx context.Context) (Clip, error)
}

// Sink is the part of *store.Store the watcher uses.
type Sink interface {
	UpsertItem(ctx context.Context, c store.Clip) (store.Item, error)
	Prune(ctx context.Context, limit int) (int, error)
	Setting(ctx context.Context, key string) (string, error)
	SetSetting(ctx context.Context, key, value string) error
}

type Watcher struct {
	src    Source
	sink   Sink
	notify func()
	log    *slog.Logger
	ticker func(time.Duration) (<-chan time.Time, func())

	mu   sync.Mutex // held from reading the change count to reading the clip
	last int

	emptyAt int // the change count found empty, and in how many polls
	empties int
}

// New returns a watcher that records from src into sink and calls notify after
// each item it records.
func New(src Source, sink Sink, notify func(), log *slog.Logger) *Watcher {
	return &Watcher{
		src: src, sink: sink, notify: notify, log: log,
		ticker: func(d time.Duration) (<-chan time.Time, func()) {
			t := time.NewTicker(d)
			return t.C, t.Stop
		},
	}
}

// Run polls the pasteboard every Interval until ctx is done. What it holds at
// the start was copied before launch, perhaps a secret, and is not recorded.
func (w *Watcher) Run(ctx context.Context) {
	w.mu.Lock()
	w.last = w.src.ChangeCount()
	w.mu.Unlock()
	ticks, stop := w.ticker(Interval)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			w.poll(ctx)
		}
	}
}

// OwnWrite runs write, which writes to the pasteboard and returns its change
// count after, so that the app's own write is not recorded as a new item.
func (w *Watcher) OwnWrite(write func() (int, error)) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := write()
	if err != nil {
		return err
	}
	w.last = n
	return nil
}

// Paused reports whether recording is paused. A setting that cannot be read
// counts as paused, so that nothing is recorded against the user's choice.
func (w *Watcher) Paused(ctx context.Context) (bool, error) {
	v, err := w.sink.Setting(ctx, SettingPaused)
	if err != nil {
		return true, err
	}
	paused, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return true, fmt.Errorf("setting %s is %q, not true or false", SettingPaused, v)
	}
	return paused, nil
}

func (w *Watcher) SetPaused(ctx context.Context, paused bool) error {
	return w.sink.SetSetting(ctx, SettingPaused, strconv.FormatBool(paused))
}

func (w *Watcher) poll(ctx context.Context) {
	c, ok, err := w.next(ctx)
	if err != nil {
		w.log.Error("check the clipboard", "err", err)
	}
	if !ok {
		return
	}
	if _, err := w.sink.UpsertItem(ctx, c); err != nil {
		w.log.Error("record a clipboard item", "err", err)
		return
	}
	if err := w.prune(ctx); err != nil {
		w.log.Error("prune history", "err", err)
	}
	w.notify()
}

// next returns the new pasteboard item, if there is one to record.
func (w *Watcher) next(ctx context.Context) (store.Clip, bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := w.src.ChangeCount()
	if n == w.last {
		return store.Clip{}, false, nil
	}
	if paused, err := w.Paused(ctx); paused || err != nil {
		w.last = n
		return store.Clip{}, false, err
	}
	c, err := w.src.Read(ctx)
	if err != nil {
		w.last = n
		return store.Clip{}, false, err
	}
	// Written to meanwhile, c may mix two copies; the next poll reads it again.
	if w.src.ChangeCount() != n || w.unwritten(n, c) {
		return store.Clip{}, false, nil
	}
	w.last = n
	sc, ok := keep(c)
	return sc, ok, nil
}

// unwritten reports whether c, read at change count n, has no content, whatever
// types it declares, and may still be written.
func (w *Watcher) unwritten(n int, c Clip) bool {
	if Marked(c.Types) || len(c.Files) > 0 || c.Text != "" || len(c.PNG) > 0 {
		return false
	}
	if n != w.emptyAt {
		w.emptyAt, w.empties = n, 0
	}
	w.empties++
	return w.empties < emptyReads
}

// Marked reports whether types carry one of skipTypes, so that a source need
// not read what they mark.
func Marked(types []string) bool {
	return slices.ContainsFunc(types, func(t string) bool { return slices.Contains(skipTypes, t) })
}

// Formatted reports whether c is text to keep with its RTF or HTML, over any picture.
func Formatted(c Clip) bool {
	return (len(c.RTF) > 0 || len(c.HTML) > 0) && len(c.Text) <= maxText && strings.TrimSpace(c.Text) != ""
}

// keep applies the capture policy: copied files are kept by their paths,
// formatted text is preferred over an image, an image over plain text, and an
// item marked by skipTypes, blank, or over the size limits is not kept.
func keep(c Clip) (store.Clip, bool) {
	if Marked(c.Types) {
		return store.Clip{}, false
	}
	// The name and icon that come with a copied file are not what was copied.
	if len(c.Files) > 0 || slices.Contains(c.Types, fileURLType) {
		paths := strings.Join(c.Files, "\n")
		if paths == "" || len(paths) > maxText {
			return store.Clip{}, false
		}
		return store.Clip{
			Kind:         store.KindFiles,
			Text:         paths,
			SourceApp:    c.SourceApp,
			SourceBundle: c.SourceBundle,
		}, true
	}
	if Formatted(c) {
		sc := store.Clip{
			Kind:         store.KindText,
			Text:         c.Text,
			SourceApp:    c.SourceApp,
			SourceBundle: c.SourceBundle,
		}
		if len(c.RTF) <= maxRich {
			sc.RTF = c.RTF
		}
		if len(c.HTML) <= maxRich {
			sc.HTML = c.HTML
		}
		return sc, true
	}
	if len(c.PNG) > 0 && len(c.PNG) <= maxImage {
		return store.Clip{
			Kind: store.KindImage, PNG: c.PNG, Width: c.Width, Height: c.Height,
			SourceApp: c.SourceApp, SourceBundle: c.SourceBundle,
		}, true
	}
	if len(c.Text) <= maxText && strings.TrimSpace(c.Text) != "" {
		return store.Clip{
			Kind:         store.KindText,
			Text:         c.Text,
			SourceApp:    c.SourceApp,
			SourceBundle: c.SourceBundle,
		}, true
	}
	return store.Clip{}, false
}

func (w *Watcher) prune(ctx context.Context) error {
	v, err := w.sink.Setting(ctx, SettingLimit)
	if err != nil {
		return err
	}
	limit, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || limit < 1 {
		return fmt.Errorf("setting %s is %q, not a whole number above 0", SettingLimit, v)
	}
	_, err = w.sink.Prune(ctx, limit)
	return err
}
