package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// CardItem is an entry of the menu a right-click on a card opens.
type CardItem string

const (
	CardPaste       CardItem = "paste"
	CardPastePlain  CardItem = "paste-plain"
	CardCopy        CardItem = "copy"
	CardCopyPlain   CardItem = "copy-plain"
	CardOpen        CardItem = "open"
	CardEdit        CardItem = "edit"
	CardSaveSnippet CardItem = "snippet"
	CardEditSnippet CardItem = "edit-snippet"
	CardPin         CardItem = "pin"
	CardUnpin       CardItem = "unpin"
	CardLabels      CardItem = "labels"
	CardDelete      CardItem = "delete"
)

const cardMenuName = "card"

type cardEntry struct {
	item       CardItem
	label, key string
}

// cardGroups is the card menu in order; a separator parts the groups. Each key
// is the panel's own for the same action, as keyAction in the frontend reads it.
var cardGroups = [][]cardEntry{
	{
		{CardPaste, "Paste", "Return"},
		{CardPastePlain, "Paste as plain text", "Option+Return"},
		{CardCopy, "Copy", "Cmd+C"},
		{CardCopyPlain, "Copy as plain text", "Shift+Option+Return"},
	},
	{
		{CardOpen, "Open in browser", "O"},
		{CardEdit, "Edit text…", "E"},
		{CardSaveSnippet, "Save as snippet…", "S"},
		{CardEditSnippet, "Edit snippet…", "S"},
		{CardPin, "Pin", "P"},
		{CardUnpin, "Unpin", "P"},
		{CardLabels, "Labels…", "L"},
	},
	{
		{CardDelete, "Delete", "Backspace"},
	},
}

type cardChoice struct {
	ID   string   `json:"id"`
	Item CardItem `json:"item"`
}

// fillCardMenu adds the items in show to menu; click gets the chosen one.
func fillCardMenu(menu *application.Menu, show []CardItem, click func(CardItem)) {
	for _, group := range cardGroups {
		parted := false
		for _, e := range group {
			if !slices.Contains(show, e.item) {
				continue
			}
			if !parted && menu.ItemAt(0) != nil {
				menu.AddSeparator()
			}
			parted = true
			menu.Add(e.label).SetAccelerator(e.key).OnClick(func(*application.Context) { click(e.item) })
		}
	}
}

// OpenCardMenu opens a menu of the items in show for the card with id, its top
// left corner at x, y in the page, and returns once it closes. A choice is
// emitted as card:chosen. A call while a card menu is open does nothing.
func (p *Panel) OpenCardMenu(x, y int, id string, show []CardItem) {
	if !p.cardMu.TryLock() {
		return
	}
	defer p.cardMu.Unlock()
	p.cardMenu.Clear()
	// The id is bound here: Wails' context data is read late, after a later open may have changed it.
	fillCardMenu(p.cardMenu.Menu, show, func(item CardItem) {
		p.app.Event.Emit("card:chosen", cardChoice{ID: id, Item: item})
	})
	p.win.OpenContextMenu(&application.ContextMenuData{Id: cardMenuName, X: x, Y: y})
}
