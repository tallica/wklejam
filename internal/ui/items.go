// Package ui holds the services the panel's frontend calls, and the panel
// window itself.
package ui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/tallica/wklejam/internal/store"
)

const (
	previewLines = 10
	previewBytes = 2000
)

// Store is the part of *store.Store the services use.
type Store interface {
	List(ctx context.Context, labelID string, limit int) ([]store.Item, error)
	Get(ctx context.Context, id string) (store.Item, error)
	Touch(ctx context.Context, id string) error
	SoftDelete(ctx context.Context, id string) error
	SetPinned(ctx context.Context, id string, pinned bool) error
}

// Board writes the pasteboard; each write returns the change count after it.
type Board interface {
	WriteText(text string) (int, error)
	WritePNG(data []byte) (int, error)
}

// OwnWriter runs the app's own pasteboard writes, as *history.Watcher does,
// so that they are not recorded as new items.
type OwnWriter interface {
	OwnWrite(write func() (int, error)) error
}

type Hider interface {
	Hide()
}

// Card is an item as the panel shows it.
type Card struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`  // the first lines only
	Image     string `json:"image"` // URL of the PNG; empty for text
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	SourceApp string `json:"sourceApp"`
	Pinned    bool   `json:"pinned"`
	UsedAt    int64  `json:"usedAt"` // Unix milliseconds
}

// Items is the frontend's service for history cards.
type Items struct {
	store  Store
	board  Board
	writes OwnWriter
	panel  Hider
}

func NewItems(s Store, b Board, w OwnWriter, panel Hider) *Items {
	return &Items{store: s, board: b, writes: w, panel: panel}
}

// List returns cards newest first, only those under labelID unless it is
// empty, and at most limit unless it is 0 or less.
func (i *Items) List(ctx context.Context, labelID string, limit int) ([]Card, error) {
	items, err := i.store.List(ctx, labelID, limit)
	if err != nil {
		return nil, err
	}
	cards := make([]Card, 0, len(items))
	for _, it := range items {
		cards = append(cards, card(it))
	}
	return cards, nil
}

// Choose puts an item on the pasteboard, moves it to the top of the history
// and hides the panel. It reports whether it also pasted the item: pasting is
// not supported, so it copies only, whatever paste asks.
func (i *Items) Choose(ctx context.Context, id string, paste bool) (bool, error) {
	it, err := i.store.Get(ctx, id)
	if err != nil {
		return false, err
	}
	write := func() (int, error) { return i.board.WriteText(it.Text) }
	if it.Kind == store.KindImage {
		data, err := os.ReadFile(it.ImagePath)
		if err != nil {
			return false, err
		}
		write = func() (int, error) { return i.board.WritePNG(data) }
	}
	if err := i.writes.OwnWrite(write); err != nil {
		return false, err
	}
	i.panel.Hide()
	return false, i.store.Touch(ctx, id)
}

func (i *Items) Delete(ctx context.Context, id string) error {
	return i.store.SoftDelete(ctx, id)
}

func (i *Items) SetPinned(ctx context.Context, id string, pinned bool) error {
	return i.store.SetPinned(ctx, id, pinned)
}

func card(it store.Item) Card {
	c := Card{
		ID: it.ID, Kind: string(it.Kind), Text: preview(it.Text),
		Width: it.Width, Height: it.Height, SourceApp: it.SourceApp, Pinned: it.Pinned,
		UsedAt: it.UsedAt.UnixMilli(),
	}
	if it.ImagePath != "" {
		c.Image = imagesPrefix + filepath.Base(it.ImagePath)
	}
	return c
}

// preview cuts text to what a card can show, so the full text of every item
// does not cross to the frontend on each list.
func preview(text string) string {
	lines := strings.SplitAfterN(text, "\n", previewLines+1)
	if len(lines) > previewLines {
		text = strings.Join(lines[:previewLines], "")
	}
	text = strings.TrimRight(text, "\n")
	if len(text) <= previewBytes {
		return text
	}
	cut := previewBytes
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut]
}
