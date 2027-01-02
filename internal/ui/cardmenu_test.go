package ui

import (
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var update = flag.Bool("update", false, "rewrite golden files")

// menuItems lists a menu's items in order, up to the first gap.
func menuItems(menu *application.Menu) []*application.MenuItem {
	var items []*application.MenuItem
	for i := 0; menu.ItemAt(i) != nil; i++ {
		items = append(items, menu.ItemAt(i))
	}
	return items
}

func menuLabels(menu *application.Menu) []string {
	var labels []string
	for _, item := range menuItems(menu) {
		if item.IsSeparator() {
			labels = append(labels, "---")
		} else {
			labels = append(labels, item.Label())
		}
	}
	return labels
}

// The golden file is what the frontend's cardmenu test checks keyAction against.
func TestCardMenu(t *testing.T) {
	// Stated apart from cardGroups, so that a row holding the wrong item fails.
	rows := []struct {
		item  CardItem
		label string
	}{
		{CardPaste, "Paste"},
		{CardPastePlain, "Paste as plain text"},
		{CardCopy, "Copy"},
		{CardCopyPlain, "Copy as plain text"},
		{"", "---"},
		{CardOpen, "Open in browser"},
		{CardEdit, "Edit text…"},
		{CardSaveSnippet, "Save as snippet…"},
		{CardEditSnippet, "Edit snippet…"},
		{CardPin, "Pin"},
		{CardUnpin, "Unpin"},
		{CardLabels, "Labels…"},
		{"", "---"},
		{CardDelete, "Delete"},
	}
	var all []CardItem
	var want []string
	for _, r := range rows {
		want = append(want, r.label)
		if r.item == "" {
			continue
		}
		all = append(all, r.item)
		one := application.NewMenu()
		fillCardMenu(one, []CardItem{r.item}, func(CardItem) {})
		if got := menuLabels(one); !slices.Equal(got, []string{r.label}) {
			t.Errorf("menu of %q = %q, want %q", r.item, got, r.label)
		}
	}
	menu := application.NewMenu()
	fillCardMenu(menu, all, func(CardItem) {})
	if got := menuLabels(menu); !slices.Equal(got, want) {
		t.Fatalf("menu = %q, want %q", got, want)
	}

	var got strings.Builder
	for i, item := range menuItems(menu) {
		if item.IsSeparator() {
			got.WriteString("---\n")
			continue
		}
		got.WriteString(string(rows[i].item) + " " + item.GetAccelerator() + "\n")
	}
	const golden = "testdata/cardmenu.golden"
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != string(saved) {
		t.Errorf("accelerators =\n%swant\n%s", got.String(), saved)
	}
}

func TestCardMenuSubsetAndRefill(t *testing.T) {
	menu := application.NewMenu()
	fillCardMenu(menu, []CardItem{CardDelete, CardPaste, CardPin}, func(CardItem) {})
	want := []string{"Paste", "---", "Pin", "---", "Delete"}
	if got := menuLabels(menu); !slices.Equal(got, want) {
		t.Errorf("menu = %q, want %q", got, want)
	}

	menu.Clear()
	fillCardMenu(menu, []CardItem{CardCopy, CardDelete}, func(CardItem) {})
	want = []string{"Copy", "---", "Delete"}
	if got := menuLabels(menu); !slices.Equal(got, want) {
		t.Errorf("refilled menu = %q, want %q", got, want)
	}
}

func TestMenuCallWhileOneIsOpenIsDropped(t *testing.T) {
	p := &Panel{} // no menu or window: a call that reached them would panic
	p.menuMu.Lock()
	defer p.menuMu.Unlock()
	p.OpenCardMenu(0, 0, "1", []CardItem{CardPaste})
	p.OpenLabelMenu(0, 0, "1", "", []LabelItem{LabelRename})
}
