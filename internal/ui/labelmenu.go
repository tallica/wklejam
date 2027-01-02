package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// LabelItem is an entry of the menu a right-click on the tab row opens.
type LabelItem string

const (
	LabelRename LabelItem = "rename"
	LabelNew    LabelItem = "new"
	LabelDelete LabelItem = "delete"
)

const labelMenuName = "label"

type labelEntry struct {
	item  LabelItem
	label string
}

var labelGroups = [][]labelEntry{
	{{LabelRename, "Rename…"}},
	{{LabelNew, "New label…"}},
	{{LabelDelete, "Delete…"}},
}

type labelChoice struct {
	ID   string    `json:"id"`
	Item LabelItem `json:"item"`
}

func fillLabelMenu(menu *application.Menu, show []LabelItem, click func(LabelItem)) {
	for _, group := range labelGroups {
		parted := false
		for _, e := range group {
			if !slices.Contains(show, e.item) {
				continue
			}
			if !parted && menu.ItemAt(0) != nil {
				menu.AddSeparator()
			}
			parted = true
			menu.Add(e.label).OnClick(func(*application.Context) { click(e.item) })
		}
	}
}

// OpenLabelMenu is OpenCardMenu for the label with id, empty off a label's tab; a choice is emitted as label:chosen.
func (p *Panel) OpenLabelMenu(x, y int, id string, show []LabelItem) {
	if !p.menuMu.TryLock() {
		return
	}
	defer p.menuMu.Unlock()
	p.labelMenu.Clear()
	// The id is bound here for the reason OpenCardMenu gives.
	fillLabelMenu(p.labelMenu.Menu, show, func(item LabelItem) {
		p.app.Event.Emit("label:chosen", labelChoice{ID: id, Item: item})
	})
	p.win.OpenContextMenu(&application.ContextMenuData{Id: labelMenuName, X: x, Y: y})
}
