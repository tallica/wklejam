package main

import (
	"context"
	_ "embed"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"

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

const loginItemsSettings = "x-apple.systempreferences:com.apple.LoginItems-Settings.extension"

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
	icon := &menuBarIcon{app: app, menu: menu}
	save := func(key string, on bool) error {
		return db.SetSetting(app.Context(), key, strconv.FormatBool(on))
	}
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
	addOption("Show site icons", enabled(app.Context(), db, ui.SettingSiteIcons, false, log), func(on bool) error {
		if err := save(ui.SettingSiteIcons, on); err != nil {
			return err
		}
		app.Event.Emit("siteIcons:changed")
		return nil
	})
	showIcon := enabled(app.Context(), db, ui.SettingMenuBarIcon, true, log)
	addOption("Show menu bar icon", showIcon, func(on bool) error {
		if err := save(ui.SettingMenuBarIcon, on); err != nil {
			return err
		}
		icon.show(on)
		return nil
	})
	atLogin, err := app.Autostart.IsEnabled()
	if err != nil {
		log.Error("read the login item", "err", err)
	}
	addOption("Start at login", atLogin, func(on bool) error { return startAtLogin(app, on) })
	menu.Add("Allow pasting…").OnClick(func(*application.Context) { paster.Prompt() })
	menu.AddSeparator()
	menu.Add("About " + appName).OnClick(func(*application.Context) { application.InvokeSync(showAbout) })
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })

	app.ContextMenu.Add(ui.PanelMenu, &application.ContextMenu{Menu: menu})
	icon.show(showIcon)
}

// menuBarIcon is the menu bar item. It is removed rather than hidden, as macOS
// remembers a hidden one across launches, apart from the setting.
type menuBarIcon struct {
	app  *application.App
	menu *application.Menu

	mu   sync.Mutex
	tray *application.SystemTray // nil while not shown
}

func (i *menuBarIcon) show(on bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	switch {
	case on && i.tray == nil:
		i.tray = i.app.SystemTray.New().SetTemplateIcon(menubarIcon).SetMenu(i.menu)
	case !on && i.tray != nil:
		i.tray.Destroy()
		i.tray = nil
	}
}

// startAtLogin adds or removes the login item. When macOS does not allow it, as
// after it was turned off in System Settings, it opens the settings that do.
func startAtLogin(app *application.App, on bool) error {
	if !on {
		return app.Autostart.Disable()
	}
	enableErr := app.Autostart.Enable()
	// Enable fails on an item already allowed in System Settings, and can
	// succeed on one still waiting to be, so the status decides.
	enabled, err := app.Autostart.IsEnabled()
	if enabled {
		return nil
	}
	return errors.Join(
		errors.New("the login item is not enabled"),
		enableErr,
		err,
		app.Browser.OpenURL(loginItemsSettings),
	)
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

// enabled reads an on-or-off setting, or returns fallback when it cannot be read.
func enabled(ctx context.Context, db *store.Store, key string, fallback bool, log *slog.Logger) bool {
	v, err := db.Setting(ctx, key)
	if err != nil {
		log.Error("read a setting", "key", key, "err", err)
		return fallback
	}
	return v == "true"
}
