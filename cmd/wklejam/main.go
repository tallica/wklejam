package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/icons"

	"github.com/tallica/wklejam/frontend"
	"github.com/tallica/wklejam/internal/history"
	"github.com/tallica/wklejam/internal/keystore"
	"github.com/tallica/wklejam/internal/paste"
	"github.com/tallica/wklejam/internal/pasteboard"
	"github.com/tallica/wklejam/internal/store"
	"github.com/tallica/wklejam/internal/ui"
	"github.com/tallica/wklejam/internal/version"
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
	db, err := openStore(context.Background(), dir)
	if err != nil {
		return err
	}
	app := application.New(application.Options{
		Name:        "wklejam",
		Description: "Clipboard manager",
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: ui.Images(db),
		},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyAccessory,
		},
	})
	ctx := app.Context()
	paster := &paste.Paster{}
	panel := ui.NewPanel(app, paster)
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
	app.RegisterService(application.NewService(ui.NewItems(db, board, watcher, panel, paster, app.Browser, log)))
	app.RegisterService(application.NewService(ui.NewLabels(db)))
	addTray(app, panel, paster, watcher, log)
	return errors.Join(app.Run(), closeStore())
}

// openStore resolves the database key and opens the history in dir. Until
// conversion and setting aside exist, those cases quit and leave the folder as
// it is.
func openStore(ctx context.Context, dir string) (*store.Store, error) {
	p, err := store.Prepare(ctx, dir, keystore.Login{})
	if err != nil {
		return nil, err
	}
	switch p.Action {
	case store.OpenFresh, store.OpenExisting:
	case store.Convert:
		return nil, fmt.Errorf(
			"the history in %s is not encrypted and this build cannot convert it; the folder was left as it was",
			dir,
		)
	case store.SetAside:
		return nil, fmt.Errorf(
			"the history in %s needs a key the Keychain no longer has and this build cannot set it aside; the folder was left as it was",
			dir,
		)
	default:
		return nil, fmt.Errorf("unknown startup action %d", p.Action)
	}
	db, err := store.Open(ctx, dir, p.Key)
	if errors.Is(err, store.ErrWrongKey) {
		return nil, fmt.Errorf(
			"the Keychain's key does not open the history in %s; the folder was left as it was: %w",
			dir,
			err,
		)
	}
	return db, err
}

func addTray(app *application.App, panel *ui.Panel, paster *paste.Paster, watcher *history.Watcher, log *slog.Logger) {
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
	menu.Add("Allow pasting…").OnClick(func(*application.Context) { paster.Prompt() })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })
	app.SystemTray.New().SetTemplateIcon(icons.SystrayMacTemplate).SetMenu(menu)
}
