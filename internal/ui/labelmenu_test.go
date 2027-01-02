package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func ignoreChoice(LabelItem, string) {}

func TestLabelMenu(t *testing.T) {
	for _, tc := range []struct {
		name string
		show []LabelItem
		want []string
	}{
		{
			"all, in the menu's order",
			[]LabelItem{LabelDelete, LabelNew, LabelColour, LabelRename},
			[]string{"Rename…", "Colour", "---", "New label…", "---", "Delete…"},
		},
		{"new alone, off a label's tab", []LabelItem{LabelNew}, []string{"New label…"}},
		{"rename alone", []LabelItem{LabelRename}, []string{"Rename…"}},
		{"colour alone", []LabelItem{LabelColour}, []string{"Colour"}},
		{"delete alone", []LabelItem{LabelDelete}, []string{"Delete…"}},
		{"none", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			menu := application.NewMenu()
			fillLabelMenu(menu, tc.show, "", ignoreChoice)
			if got := menuLabels(menu); !slices.Equal(got, tc.want) {
				t.Errorf("menu = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLabelMenuColours(t *testing.T) {
	names := []string{"Blue", "Green", "Orange", "Red", "Purple", "Teal", "Pink", "Brown"}
	for _, tc := range []struct {
		name, color string
		want        []string
	}{
		{"the label's colour", "#ff9f0a", []string{"Orange"}},
		{"a colour not in the palette", "#123456", nil},
		{"no colour", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			menu := application.NewMenu()
			fillLabelMenu(menu, []LabelItem{LabelColour}, tc.color, ignoreChoice)
			colours := menu.ItemAt(0).GetSubmenu()
			if got := menuLabels(colours); !slices.Equal(got, names) {
				t.Errorf("colours = %q, want %q", got, names)
			}
			var checked []string
			for _, item := range menuItems(colours) {
				if item.Checked() {
					checked = append(checked, item.Label())
				}
			}
			if !slices.Equal(checked, tc.want) {
				t.Errorf("checked = %q, want %q", checked, tc.want)
			}
		})
	}
}

func TestSwatchHoldsItsColour(t *testing.T) {
	for _, s := range palette {
		if got := string(s.svg()); !strings.Contains(got, `fill="`+s.hex+`"`) {
			t.Errorf("%s swatch = %s, want it filled with %s", s.name, got, s.hex)
		}
	}
}

func TestLabelMenuRefill(t *testing.T) {
	menu := application.NewMenu()
	fillLabelMenu(menu, []LabelItem{LabelRename, LabelColour, LabelDelete}, "", ignoreChoice)
	colours := menu.ItemAt(1).GetSubmenu()
	fillLabelMenu(menu, []LabelItem{LabelDelete}, "", ignoreChoice)
	if got, want := menuLabels(menu), []string{"Delete…"}; !slices.Equal(got, want) {
		t.Errorf("refilled menu = %q, want %q", got, want)
	}
	if got := menuLabels(colours); got != nil {
		t.Errorf("old colours = %q, want them cleared", got)
	}
}
