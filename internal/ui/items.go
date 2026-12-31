// Package ui holds the services the panel's frontend calls, and the panel
// window itself.
package ui

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/tallica/wklejam/internal/store"
)

const (
	previewLines = 10
	previewBytes = 2000
	// Time for the reactivated app to take the keyboard back before Cmd+V
	// reaches it; 50 ms is a first guess, to verify.
	pasteDelay = 50 * time.Millisecond
)

// Store is the part of *store.Store the services use.
type Store interface {
	List(ctx context.Context, labelID string, limit int) ([]store.Item, error)
	Search(ctx context.Context, query, labelID string, limit int) ([]store.Item, error)
	Get(ctx context.Context, id string) (store.Item, error)
	Touch(ctx context.Context, id string) error
	SoftDelete(ctx context.Context, id string) error
	SetPinned(ctx context.Context, id string, pinned bool) error
	SaveSnippet(ctx context.Context, id, text, title, language string) error
	SetText(ctx context.Context, id, text string) error
	UpsertItem(ctx context.Context, c store.Clip) (store.Item, error)
	CreateSnippet(ctx context.Context, text, title, language string) (store.Item, error)
	ReadRich(ctx context.Context, id string) (rtf, html []byte, err error)
	ImageReader
}

// Board writes the pasteboard; each write returns the change count after it.
type Board interface {
	WriteText(text string, rtf, html []byte) (int, error)
	WritePNG(data []byte) (int, error)
	WriteFiles(paths []string) (int, error)
}

// OwnWriter runs the app's own pasteboard writes, as *history.Watcher does,
// so that they are not recorded as new items.
type OwnWriter interface {
	OwnWrite(write func() (int, error)) error
}

type Hider interface {
	Hide()
}

// Paster pastes into the app the panel opened over, as *paste.Paster does.
type Paster interface {
	Trusted() bool
	Reactivate() bool
	PostCmdV() error
}

// Browser opens a URL in the default browser, as *application.BrowserManager does.
type Browser interface {
	OpenURL(url string) error
}

// Card is an item as the panel shows it.
type Card struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"`
	Text      string   `json:"text"`  // the first lines only
	Chars     int      `json:"chars"` // characters in the whole text; 0 for other kinds
	Image     string   `json:"image"` // URL of the PNG; empty for text
	Width     int      `json:"width"`
	Height    int      `json:"height"`
	Files     int      `json:"files"`    // how many files a files card holds
	FileList  []File   `json:"fileList"` // the first of them, to list
	SourceApp string   `json:"sourceApp"`
	AppColor  string   `json:"appColor"` // a CSS colour from the app's icon; empty when none
	AppIcon   string   `json:"appIcon"`  // URL of the app's icon; empty when none
	Title     string   `json:"title"`
	Language  string   `json:"language"`  // a Shiki language id; empty is plain text
	Formatted bool     `json:"formatted"` // the text has RTF or HTML, which is never shown
	Pinned    bool     `json:"pinned"`
	LabelIDs  []string `json:"labelIds"`
	UsedAt    int64    `json:"usedAt"` // Unix milliseconds
}

// Items is the frontend's service for history cards.
type Items struct {
	store  Store
	board  Board
	writes OwnWriter
	panel  Hider
	paster Paster
	web    Browser
	colors *AppColors
	delay  time.Duration
	log    *slog.Logger
}

// NewItems returns the service; colors may be nil, and the cards then have no
// app colour.
func NewItems(
	s Store,
	b Board,
	w OwnWriter,
	panel Hider,
	p Paster,
	web Browser,
	colors *AppColors,
	log *slog.Logger,
) *Items {
	return &Items{
		store: s, board: b, writes: w, panel: panel, paster: p, web: web, colors: colors,
		delay: pasteDelay, log: log,
	}
}

// List returns cards newest first, only those under labelID unless it is
// empty, and at most limit unless it is 0 or less.
func (i *Items) List(ctx context.Context, labelID string, limit int) ([]Card, error) {
	items, err := i.store.List(ctx, labelID, limit)
	if err != nil {
		return nil, err
	}
	return i.cards(ctx, items), nil
}

// Search returns the cards whose text or title starts a word with each term of
// query, best match first, only those under labelID unless it is empty. A query
// with no searchable term returns the same as List.
func (i *Items) Search(ctx context.Context, query, labelID string) ([]Card, error) {
	items, err := i.store.Search(ctx, query, labelID, 0)
	if err != nil {
		return nil, err
	}
	return i.cards(ctx, items), nil
}

func (i *Items) cards(ctx context.Context, items []store.Item) []Card {
	out := make([]Card, 0, len(items))
	for _, it := range items {
		c := card(it)
		c.AppColor = i.colors.Color(ctx, it.SourceBundle)
		c.AppIcon = i.colors.iconURL(ctx, it.SourceBundle)
		out = append(out, c)
	}
	return out
}

// Outcome is what choosing a card did once it was on the pasteboard.
type Outcome string

const (
	Pasted      Outcome = "pasted"
	Copied      Outcome = "copied"       // only a copy was asked for
	NoGrant     Outcome = "no-grant"     // copied: no Accessibility permission
	NoApp       Outcome = "no-app"       // copied: the previous app is gone
	PasteFailed Outcome = "paste-failed" // copied: Cmd+V could not be posted
)

// Choose puts an item on the pasteboard, moves it to the top of the history
// and hides the panel. When paste is true it also pastes the item into the app
// the panel opened over, if it can. Formatted text goes with its RTF and HTML
// unless plain is true. An error means nothing was copied; once the item is
// copied, failures are logged and told apart by the outcome.
func (i *Items) Choose(ctx context.Context, id string, paste, plain bool) (Outcome, error) {
	it, err := i.store.Get(ctx, id)
	if err != nil {
		return "", err
	}
	var write func() (int, error)
	switch it.Kind {
	case store.KindText:
		var rtf, html []byte
		if !plain && it.Formatted {
			if rtf, html, err = i.store.ReadRich(ctx, id); err != nil {
				return "", err
			}
		}
		write = func() (int, error) { return i.board.WriteText(it.Text, rtf, html) }
	case store.KindImage:
		data, err := i.store.ReadImage(ctx, it.ImageName)
		if err != nil {
			return "", err
		}
		write = func() (int, error) { return i.board.WritePNG(data) }
	case store.KindFiles:
		write = func() (int, error) { return i.board.WriteFiles(strings.Split(it.Text, "\n")) }
	}
	if err := i.writes.OwnWrite(write); err != nil {
		return "", err
	}
	// Before the hide, which has the frontend load the list for the next open.
	if err := i.store.Touch(ctx, id); err != nil {
		i.log.Error("move the chosen item to the top", "err", err)
	}
	i.panel.Hide()
	return i.paste(ctx, paste), nil
}

// paste posts Cmd+V once the previous app is back in front.
func (i *Items) paste(ctx context.Context, want bool) Outcome {
	switch {
	case !want:
		return Copied
	case !i.paster.Trusted():
		return NoGrant
	case !i.paster.Reactivate():
		return NoApp
	}
	t := time.NewTimer(i.delay)
	defer t.Stop()
	select {
	case <-ctx.Done():
		i.log.Error("paste the chosen item", "err", ctx.Err())
		return PasteFailed
	case <-t.C:
	}
	if err := i.paster.PostCmdV(); err != nil {
		i.log.Error("paste the chosen item", "err", err)
		return PasteFailed
	}
	return Pasted
}

// ErrNotURL is returned by Open for an item that is not a single web address.
var ErrNotURL = errors.New("the item is not a web address")

// Open hides the panel and opens an item that is one web address in the browser.
func (i *Items) Open(ctx context.Context, id string) error {
	it, err := i.store.Get(ctx, id)
	if err != nil {
		return err
	}
	u, ok := webURL(it)
	if !ok {
		return ErrNotURL
	}
	i.panel.Hide()
	return i.web.OpenURL(u)
}

// webURL accepts only http and https: macOS open launches any app's scheme.
func webURL(it store.Item) (string, bool) {
	text := strings.TrimSpace(it.Text)
	if it.Kind != store.KindText || text == "" || strings.ContainsFunc(text, unicode.IsSpace) {
		return "", false
	}
	u, err := url.Parse(text)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	return u.String(), true
}

func (i *Items) Delete(ctx context.Context, id string) error {
	return i.store.SoftDelete(ctx, id)
}

func (i *Items) SetPinned(ctx context.Context, id string, pinned bool) error {
	return i.store.SetPinned(ctx, id, pinned)
}

// Text returns a text item's whole text, which its card cuts to a preview.
func (i *Items) Text(ctx context.Context, id string) (string, error) {
	it, err := i.store.Get(ctx, id)
	if err != nil {
		return "", err
	}
	if it.Kind != store.KindText {
		return "", errNotText
	}
	return it.Text, nil
}

var errNotText = errors.New("only a text card can be edited")

// SaveSnippet keeps text exactly as given; a text another card holds is
// store.ErrDuplicate.
func (i *Items) SaveSnippet(ctx context.Context, id, text, title, language string) error {
	if err := checkSnippet(text, title); err != nil {
		return err
	}
	it, err := i.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if it.Kind != store.KindText {
		return errNotText
	}
	return i.store.SaveSnippet(ctx, id, text, title, language)
}

// CreateSnippet keeps text exactly as given; a text a snippet holds is
// store.ErrDuplicate.
func (i *Items) CreateSnippet(ctx context.Context, text, title, language string) (Card, error) {
	if err := checkSnippet(text, title); err != nil {
		return Card{}, err
	}
	it, err := i.store.CreateSnippet(ctx, text, title, language)
	if err != nil {
		return Card{}, err
	}
	return i.cards(ctx, []store.Item{it})[0], nil
}

var errNoText = errors.New("a card needs text")

// SetText replaces a text card's text, kept exactly as given; a text another
// card holds is store.ErrDuplicate.
func (i *Items) SetText(ctx context.Context, id, text string) error {
	if strings.TrimSpace(text) == "" {
		return errNoText
	}
	it, err := i.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if it.Kind != store.KindText {
		return errNotText
	}
	return i.store.SetText(ctx, id, text)
}

// AddText keeps text edited from card id as a new card, as if it were copied
// from the same app; a text already kept moves that card to the top.
func (i *Items) AddText(ctx context.Context, id, text string) (Card, error) {
	if strings.TrimSpace(text) == "" {
		return Card{}, errNoText
	}
	from, err := i.store.Get(ctx, id)
	if err != nil {
		return Card{}, err
	}
	it, err := i.store.UpsertItem(ctx, store.Clip{
		Kind: store.KindText, Text: text, SourceApp: from.SourceApp, SourceBundle: from.SourceBundle,
	})
	if err != nil {
		return Card{}, err
	}
	return i.cards(ctx, []store.Item{it})[0], nil
}

func checkSnippet(text, title string) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("a snippet needs a title")
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("a snippet needs text")
	}
	return nil
}

// FilesSize totals a files card's bytes; -1 when one is a folder or is gone.
// It is apart from List because a stat can stall on a slow volume.
func (i *Items) FilesSize(ctx context.Context, id string) (int64, error) {
	it, err := i.store.Get(ctx, id)
	if err != nil {
		return 0, err
	}
	if it.Kind != store.KindFiles {
		return 0, errors.New("only a files card has a size")
	}
	var total int64
	for _, p := range paths(it) {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		n, ok := regularSize(p)
		if !ok {
			return -1, nil
		}
		total += n
	}
	return total, nil
}

func regularSize(path string) (int64, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return 0, false
	}
	return info.Size(), true
}

func card(it store.Item) Card {
	c := Card{
		ID: it.ID, Kind: string(it.Kind), Text: preview(it.Text),
		Width: it.Width, Height: it.Height, SourceApp: it.SourceApp,
		Title: it.Title, Language: it.Language, Pinned: it.Pinned, Formatted: it.Formatted,
		LabelIDs: append([]string{}, it.LabelIDs...), UsedAt: it.UsedAt.UnixMilli(),
	}
	if it.Kind == store.KindText {
		c.Chars = utf8.RuneCountInString(it.Text)
	}
	if it.ImageName != "" {
		c.Image = imageURLPath(it.ImageName)
	}
	if it.Kind == store.KindFiles {
		c.Files = len(paths(it))
		c.FileList = fileList(it, homeDir)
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
