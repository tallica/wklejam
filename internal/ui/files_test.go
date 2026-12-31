package ui

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tallica/wklejam/internal/store"
)

func TestShortDir(t *testing.T) {
	const home = "/path/to/home"
	for dir, want := range map[string]string{
		"/":                 "/",
		"/tmp":              "/tmp",
		"/srv/data/app":     "/srv/data/app",
		"/srv/data/app/bin": "/srv/…/app/bin",
		home:                "~",
		home + "/Desktop":   "~/Desktop",
		home + "/Library/Application Support/SomeApp/media": "~/…/SomeApp/media",
		"/path/to/homeother/a/b/c":                          "/path/…/b/c",
	} {
		if got := shortDir(dir, home); got != want {
			t.Errorf("shortDir(%q) = %q, want %q", dir, got, want)
		}
	}
	if got := shortDir("/a/b/c/d", ""); got != "/a/…/c/d" {
		t.Errorf("shortDir with no home = %q", got)
	}
}

func TestFileListShowsTheFirstFiles(t *testing.T) {
	it := store.Item{ID: "x", Kind: store.KindFiles, Text: "/a/1\n/a/2\n/a/3\n/a/4\n/a/5\n/"}
	got := fileList(it, "")
	if len(got) != fileRows {
		t.Fatalf("listed %d files, want %d", len(got), fileRows)
	}
	if want := (File{Name: "2", Dir: "/a", Icon: "/file-icons/x/1.png"}); got[1] != want {
		t.Errorf("second file = %+v, want %+v", got[1], want)
	}
}

type fakeItems map[string]store.Item

func (f fakeItems) Get(_ context.Context, id string) (store.Item, error) {
	if id == "0b9c3a52-4c1e-4b8e-9f2a-6d7e8f90ffff" {
		return store.Item{}, errors.New("disk I/O error")
	}
	it, ok := f[id]
	if !ok {
		return store.Item{}, store.ErrNotFound
	}
	return it, nil
}

func TestFileIcons(t *testing.T) {
	const files, text = "0b9c3a52-4c1e-4b8e-9f2a-6d7e8f901234", "0b9c3a52-4c1e-4b8e-9f2a-6d7e8f905678"
	items := fakeItems{
		files: {ID: files, Kind: store.KindFiles, Text: "/path/to/a.txt\n/path/to/gone\n/path/to/broken"},
		text:  {ID: text, Kind: store.KindText, Text: "/path/to/a.txt"},
	}
	var asked []string
	icon := func(_ context.Context, path string, px int) ([]byte, error) {
		asked = append(asked, path)
		switch {
		case px != fileIconPx:
			t.Errorf("icon asked at %d px", px)
		case path == "/path/to/gone":
			return nil, fs.ErrNotExist
		case path == "/path/to/broken":
			return nil, errors.New("draw failed")
		}
		return []byte("icon"), nil
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	h := FileIcons(items, icon)(next)

	for path, want := range map[string]int{
		"/file-icons/" + files + "/0.png":                        http.StatusOK,
		"/file-icons/" + files + "/1.png":                        http.StatusNotFound,
		"/file-icons/" + files + "/2.png":                        http.StatusInternalServerError,
		"/file-icons/" + files + "/3.png":                        http.StatusNotFound,
		"/file-icons/" + text + "/0.png":                         http.StatusNotFound,
		"/file-icons/0b9c3a52-4c1e-4b8e-9f2a-6d7e8f909999/0.png": http.StatusNotFound,
		"/file-icons/0b9c3a52-4c1e-4b8e-9f2a-6d7e8f90ffff/0.png": http.StatusInternalServerError,
		"/file-icons/" + files + "/-1.png":                       http.StatusNotFound,
		"/file-icons/" + files + "/../0.png":                     http.StatusNotFound,
		"/file-icons/%2Fetc%2Fhosts.png":                         http.StatusNotFound,
		"/index.html":                                            http.StatusTeapot,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://wails.localhost"+path, http.NoBody))
		if rec.Code != want {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, want)
		}
		if rec.Code != http.StatusOK {
			continue
		}
		if rec.Body.String() != "icon" || rec.Header().Get("Content-Type") != "image/png" {
			t.Errorf("GET %s = %q as %q", path, rec.Body.String(), rec.Header().Get("Content-Type"))
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET %s Cache-Control = %q, want no-store", path, got)
		}
	}
	for _, p := range asked {
		if p == "/path/to/a.txt" || p == "/path/to/gone" || p == "/path/to/broken" {
			continue
		}
		t.Errorf("icon asked for %q, not a path in the history", p)
	}
}
