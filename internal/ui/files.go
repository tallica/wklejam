package ui

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tallica/wklejam/internal/store"
)

const (
	fileRows        = 4 // files listed on a card; the rest are counted
	fileIconsPrefix = "/file-icons/"
	fileIconPx      = 64 // 32 pt at 2x
)

// File is one file of a files card.
type File struct {
	Name string `json:"name"`
	Dir  string `json:"dir"`  // shortened for the card
	Icon string `json:"icon"` // URL of its Finder icon
}

// fileIconURL is a file icon URL after fileIconsPrefix: the item's id and the
// file's index in it, so that only paths in the history are ever looked up.
var fileIconURL = regexp.MustCompile(
	`^([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})/([0-9]{1,4})\.png$`,
)

var homeDir, _ = os.UserHomeDir()

func paths(it store.Item) []string { return strings.Split(it.Text, "\n") }

func fileList(it store.Item, home string) []File {
	ps := paths(it)
	out := make([]File, 0, min(len(ps), fileRows))
	for n, p := range ps[:min(len(ps), fileRows)] {
		out = append(out, File{
			Name: filepath.Base(p),
			Dir:  shortDir(filepath.Dir(p), home),
			Icon: fileIconsPrefix + it.ID + "/" + strconv.Itoa(n) + ".png",
		})
	}
	return out
}

// shortDir writes home as ~ and keeps only the first and the last two folders
// of a deeper path.
func shortDir(dir, home string) string {
	if home != "" && home != "/" {
		if dir == home {
			return "~"
		}
		if rest, ok := strings.CutPrefix(dir, home+"/"); ok {
			dir = "~/" + rest
		}
	}
	root, rest := "", dir
	if after, ok := strings.CutPrefix(dir, "/"); ok {
		root, rest = "/", after
	}
	segs := strings.Split(rest, "/")
	if rest == "" || len(segs) <= 3 {
		return dir
	}
	return root + segs[0] + "/…/" + strings.Join(segs[len(segs)-2:], "/")
}

// IconFunc renders an icon as a px by px PNG: of the file at a path, as
// fileicon.PNG does, or of the app with a bundle id, as fileicon.AppPNG does.
type IconFunc func(ctx context.Context, path string, px int) ([]byte, error)

// ItemGetter looks up an item, as *store.Store does.
type ItemGetter interface {
	Get(ctx context.Context, id string) (store.Item, error)
}

// FileIcons serves the Finder icons of the files cards' files under
// /file-icons/, and passes every other request to next. A file that is gone
// is not found, and the card shows a plain icon.
func FileIcons(items ItemGetter, icon IconFunc) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path, ok := strings.CutPrefix(r.URL.Path, fileIconsPrefix)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			m := fileIconURL.FindStringSubmatch(path)
			if m == nil {
				http.NotFound(w, r)
				return
			}
			it, err := items.Get(r.Context(), m[1])
			n, _ := strconv.Atoi(m[2])
			if errors.Is(err, store.ErrNotFound) || err == nil && (it.Kind != store.KindFiles || n >= len(paths(it))) {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				http.Error(w, "the item could not be read", http.StatusInternalServerError)
				return
			}
			data, err := icon(r.Context(), paths(it)[n], fileIconPx)
			if errors.Is(err, fs.ErrNotExist) {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				http.Error(w, "the icon could not be drawn", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "no-store")
			http.ServeContent(w, r, path, time.Time{}, bytes.NewReader(data))
		})
	}
}
