package main

import (
	"context"
	_ "embed"
	"log/slog"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/tallica/wklejam/internal/about"
	"github.com/tallica/wklejam/internal/history"
	"github.com/tallica/wklejam/internal/paste"
	"github.com/tallica/wklejam/internal/store"
	"github.com/tallica/wklejam/internal/ui"
	"github.com/tallica/wklejam/internal/version"
)

//go:embed menubar.png
var menubarIcon []byte

// addMenu makes the one menu that the menu bar icon and the panel both open.
func addMenu(
	app *application.App,
	panel *ui.Panel,
	paster *paste.Paster,
	watcher *history.Watcher,
	db *store.Store,
	log *slog.Logger,
) {
	paused, err := watcher.Paused(app.Context())
	if err != nil {
		log.Error("read the pause setting", "err", err)
	}
	menu := app.Menu.New()
	addOption := func(label string, on bool, set func(on bool) error) {
		menu.AddCheckbox(label, on).OnClick(func(c *application.Context) {
			if err := set(c.IsChecked()); err != nil {
				log.Error("save a setting", "option", label, "err", err)
				c.ClickedMenuItem().SetChecked(!c.IsChecked())
			}
		})
	}

	menu.Add(ui.ShowPanelLabel).OnClick(func(*application.Context) { panel.Show() })
	addOption("Pause recording", paused, func(on bool) error {
		return watcher.SetPaused(app.Context(), on)
	})
	addOption("Show site icons", siteIcons(app.Context(), db, log), func(on bool) error {
		return db.SetSetting(app.Context(), ui.SettingSiteIcons, strconv.FormatBool(on))
	})
	menu.Add("Allow pasting…").OnClick(func(*application.Context) { paster.Prompt() })
	menu.AddSeparator()
	menu.Add("About " + appName).OnClick(func(*application.Context) { application.InvokeSync(showAbout) })
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })

	app.ContextMenu.Add(ui.PanelMenu, &application.ContextMenu{Menu: menu})
	app.SystemTray.New().SetTemplateIcon(menubarIcon).SetMenu(menu)
}

func showAbout() {
	about.Show(about.Info{
		Name:        appName,
		Version:     strings.TrimPrefix(version.Version, "v"),
		Build:       version.ShortCommit(),
		Description: description,
		URL:         homepage,
	})
}

// siteIcons reports whether link cards may fetch site icons; off when unknown.
func siteIcons(ctx context.Context, db *store.Store, log *slog.Logger) bool {
	v, err := db.Setting(ctx, ui.SettingSiteIcons)
	if err != nil {
		log.Error("read the site icons setting", "err", err)
	}
	return v == "true"
}
