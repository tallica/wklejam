package ui

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestLabelMenu(t *testing.T) {
	for _, tc := range []struct {
		name string
		show []LabelItem
		want []string
	}{
		{"all, in the menu's order", []LabelItem{LabelDelete, LabelNew, LabelRename}, []string{"Rename…", "---", "New label…", "---", "Delete…"}},
		{"new alone, off a label's tab", []LabelItem{LabelNew}, []string{"New label…"}},
		{"rename alone", []LabelItem{LabelRename}, []string{"Rename…"}},
		{"delete alone", []LabelItem{LabelDelete}, []string{"Delete…"}},
		{"none", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			menu := application.NewMenu()
			fillLabelMenu(menu, tc.show, func(LabelItem) {})
			if got := menuLabels(menu); !slices.Equal(got, tc.want) {
				t.Errorf("menu = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLabelMenuRefill(t *testing.T) {
	menu := application.NewMenu()
	fillLabelMenu(menu, []LabelItem{LabelRename, LabelDelete}, func(LabelItem) {})
	menu.Clear()
	fillLabelMenu(menu, []LabelItem{LabelDelete}, func(LabelItem) {})
	if got, want := menuLabels(menu), []string{"Delete…"}; !slices.Equal(got, want) {
		t.Errorf("refilled menu = %q, want %q", got, want)
	}
}
