package main

import (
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
	"github.com/tallica/wklejam/internal/pasteboard"
	"github.com/tallica/wklejam/internal/store"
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
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	app := application.New(application.Options{
		Name:        "wklejam",
		Description: "Clipboard manager",
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyAccessory,
		},
	})
	ctx := app.Context()

	db, err := store.Open(ctx, filepath.Join(dir, "wklejam"))
	if err != nil {
		return err
	}
	if _, err := db.Purge(ctx, tombstoneAge); err != nil {
		log.Error("purge deleted items", "err", err)
	}
	watcher := history.New(pasteboard.Board{Log: log}, db, func() { app.Event.Emit("history:changed") }, log)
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

	addTray(app, watcher, log)
	return errors.Join(app.Run(), closeStore())
}

func addTray(app *application.App, watcher *history.Watcher, log *slog.Logger) {
	paused, err := watcher.Paused(app.Context())
	if err != nil {
		log.Error("read the pause setting", "err", err)
	}
	menu := app.Menu.New()
	menu.AddCheckbox("Pause recording", paused).OnClick(func(c *application.Context) {
		if err := watcher.SetPaused(app.Context(), c.IsChecked()); err != nil {
			log.Error("save the pause setting", "err", err)
			c.ClickedMenuItem().SetChecked(!c.IsChecked())
		}
	})
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })
	app.SystemTray.New().SetTemplateIcon(icons.SystrayMacTemplate).SetMenu(menu)
}
