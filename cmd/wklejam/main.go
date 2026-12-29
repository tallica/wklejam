package main

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/tallica/wklejam/frontend"
	"github.com/tallica/wklejam/internal/about"
	"github.com/tallica/wklejam/internal/fileicon"
	"github.com/tallica/wklejam/internal/history"
	"github.com/tallica/wklejam/internal/keystore"
	"github.com/tallica/wklejam/internal/paste"
	"github.com/tallica/wklejam/internal/pasteboard"
	"github.com/tallica/wklejam/internal/store"
	"github.com/tallica/wklejam/internal/ui"
	"github.com/tallica/wklejam/internal/version"
)

//go:embed menubar.png
var menubarIcon []byte

const (
	appName     = "wklejam"
	description = "Clipboard manager"
	homepage    = "https://github.com/tallica/wklejam"
)

// tombstoneAge is how long deletes are kept before the startup purge.
const tombstoneAge = 30 * 24 * time.Hour

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version.String())
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "wklejam:", err)
		os.Exit(1)
	}
}

func run() error {
	assets, err := fs.Sub(frontend.Dist, "dist")
	if err != nil {
		return err
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "wklejam")
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	// The image middleware reads through the store, so it opens before the app.
	db, setAside, err := openStore(context.Background(), dir)
	if err != nil {
		return err
	}
	var notice string
	if setAside {
		log.Warn("the history could not be decrypted and was set aside", "dir", dir)
		notice = "The history could not be decrypted and was set aside; a new one has started."
	}
	apps := ui.NewAppColors(fileicon.AppPNG, log)
	sites := ui.NewFavicons(ui.FetchFavicon(ui.PublicClient()), func(ctx context.Context) bool {
		return siteIcons(ctx, db, log)
	}, log)
	app := application.New(application.Options{
		Name:        appName,
		Description: description,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
			Middleware: func(next http.Handler) http.Handler {
				return ui.Images(db)(ui.FileIcons(db, fileicon.PNG)(ui.AppIcons(apps)(ui.SiteIcons(sites)(next))))
			},
		},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyAccessory,
		},
	})
	ctx := app.Context()
	paster := &paste.Paster{}
	panel := ui.NewPanel(app, paster, notice)
	if err := app.GlobalShortcut.Register(ui.Shortcut, panel.Toggle); err != nil {
		return errors.Join(err, db.Close())
	}
	if _, err := db.Purge(ctx, tombstoneAge); err != nil {
		log.Error("purge deleted items", "err", err)
	}
	board := pasteboard.Board{Log: log}
	watcher := history.New(board, db, func() { app.Event.Emit("history:changed") }, log)
	done := make(chan struct{})
	go func() {
		defer close(done)
		watcher.Run(ctx)
	}()
	// macOS may exit the process from inside the shutdown hooks, before Run
	// returns, so the store is closed from there as well.
	closeStore := sync.OnceValue(func() error {
		<-done
		return db.Close()
	})
	app.OnShutdown(func() {
		if err := closeStore(); err != nil {
			log.Error("close the database", "err", err)
		}
	})

	app.RegisterService(application.NewService(panel))
	app.RegisterService(
		application.NewService(
			ui.NewItems(db, board, watcher, panel, paster, app.Browser, apps, log),
		),
	)
	app.RegisterService(application.NewService(ui.NewLabels(db)))
	addTray(app, panel, paster, watcher, db, log)
	return errors.Join(app.Run(), closeStore())
}

// openStore resolves the database key and opens the history in dir.
func openStore(ctx context.Context, dir string) (db *store.Store, setAside bool, err error) {
	p, err := store.Prepare(ctx, dir, keystore.Login{})
	if err != nil {
		return nil, false, err
	}
	return store.Start(ctx, dir, p)
}

func addTray(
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
	menu.Add("Show panel").OnClick(func(*application.Context) { panel.Show() })
	menu.AddCheckbox("Pause recording", paused).OnClick(func(c *application.Context) {
		if err := watcher.SetPaused(app.Context(), c.IsChecked()); err != nil {
			log.Error("save the pause setting", "err", err)
			c.ClickedMenuItem().SetChecked(!c.IsChecked())
		}
	})
	menu.AddCheckbox("Show site icons", siteIcons(app.Context(), db, log)).OnClick(func(c *application.Context) {
		if err := db.SetSetting(app.Context(), ui.SettingSiteIcons, strconv.FormatBool(c.IsChecked())); err != nil {
			log.Error("save the site icons setting", "err", err)
			c.ClickedMenuItem().SetChecked(!c.IsChecked())
		}
	})
	menu.Add("Allow pasting…").OnClick(func(*application.Context) { paster.Prompt() })
	menu.AddSeparator()
	menu.Add("About " + appName).OnClick(func(*application.Context) { application.InvokeSync(showAbout) })
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })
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
