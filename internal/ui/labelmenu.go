package ui

import (
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// LabelItem is an entry of the menu a right-click on the tab row opens.
type LabelItem string

const (
	LabelRename LabelItem = "rename"
	LabelColour LabelItem = "colour"
	LabelNew    LabelItem = "new"
	LabelDelete LabelItem = "delete"
)

const labelMenuName = "label"

type labelEntry struct {
	item  LabelItem
	label string
}

var labelGroups = [][]labelEntry{
	{{LabelRename, "Rename…"}, {LabelColour, "Colour"}},
	{{LabelNew, "New label…"}},
	{{LabelDelete, "Delete…"}},
}

type labelChoice struct {
	ID    string    `json:"id"`
	Item  LabelItem `json:"item"`
	Color string    `json:"color,omitempty"` // for LabelColour only
}

// fillLabelMenu replaces menu's items with those in show; color is the one Colour checks.
func fillLabelMenu(menu *application.Menu, show []LabelItem, color string, click func(item LabelItem, color string)) {
	// Menu.Clear leaves a submenu's items registered with Wails.
	for i := 0; menu.ItemAt(i) != nil; i++ {
		if sub := menu.ItemAt(i).GetSubmenu(); sub != nil {
			sub.Clear()
		}
	}
	menu.Clear()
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
			if e.item == LabelColour {
				fillColours(menu.AddSubmenu(e.label), color, func(hex string) { click(e.item, hex) })
				continue
			}
			menu.Add(e.label).OnClick(func(*application.Context) { click(e.item, "") })
		}
	}
}

func fillColours(menu *application.Menu, color string, click func(hex string)) {
	for _, s := range palette {
		menu.AddRadio(s.name, s.hex == color).
			SetBitmap(s.svg()).
			OnClick(func(*application.Context) { click(s.hex) })
	}
}

// svg draws the swatch 12 pt wide; a PNG would show at a point per pixel, blurred on a Retina display.
func (s swatch) svg() []byte {
	return fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12">`+
		`<circle cx="6" cy="6" r="6" fill="%s"/></svg>`, s.hex)
}

// OpenLabelMenu is OpenCardMenu for the label with id and color, both empty off a label's tab; a choice is emitted as label:chosen.
func (p *Panel) OpenLabelMenu(x, y int, id, color string, show []LabelItem) {
	if !p.menuMu.TryLock() {
		return
	}
	defer p.menuMu.Unlock()
	// The id is bound here for the reason OpenCardMenu gives.
	fillLabelMenu(p.labelMenu.Menu, show, color, func(item LabelItem, chosen string) {
		p.app.Event.Emit("label:chosen", labelChoice{ID: id, Item: item, Color: chosen})
	})
	p.win.OpenContextMenu(&application.ContextMenuData{Id: labelMenuName, X: x, Y: y})
}
