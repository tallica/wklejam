package store

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tallica/wklejam/internal/keystore"
)

var asideAt = time.Date(2026, 11, 29, 14, 5, 9, 0, time.Local)

const asideStamp = asideMarker + "20261129-140509"

func fixedNow() time.Time { return asideAt }

func copyDir(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o700)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// writeSnapshot writes files back as snapshot read them.
func writeSnapshot(t *testing.T, files map[string]string) {
	t.Helper()
	for path, data := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// encryptedHistory writes a history under key with one item and one image,
// and returns the bytes of every file under dir.
func encryptedHistory(t *testing.T, dir string, key []byte) map[string]string {
	t.Helper()
	s, err := Open(t.Context(), dir, key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertItem(t.Context(), Clip{Kind: KindText, Text: "kept for the old key"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: []byte("old png")}); err != nil {
		t.Fatal(err)
	}
	// The files are read while the store is open, so the -wal is set aside too.
	files := snapshot(t, dir)
	if _, ok := files[filepath.Join(dir, dbName+"-wal")]; !ok {
		t.Fatal("no WAL to set aside")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	return files
}

// checkSetAside checks each file in before is under its set-aside name in dir
// with the same bytes, and that the fresh store s is empty and records.
func checkSetAside(t *testing.T, dir string, before map[string]string, s *Store) {
	t.Helper()
	if got := list(t, s, ""); len(got) != 0 {
		t.Errorf("fresh history holds %q", got)
	}
	addText(t, s, "recorded after")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	after := snapshot(t, dir)
	for path, data := range before {
		rel, _ := filepath.Rel(dir, path)
		first, rest, _ := strings.Cut(rel, string(filepath.Separator))
		moved := filepath.Join(dir, strings.Replace(first, dbName, dbName+asideStamp, 1))
		if first == imagesDir {
			moved = filepath.Join(dir, imagesDir+asideStamp, rest)
		}
		if after[moved] != data {
			t.Errorf("%s not kept byte for byte as %s", rel, moved)
		}
	}
}

func TestStartSetsAsideAnUnreadableHistory(t *testing.T) {
	newKey := bytes.Repeat([]byte{0x24}, KeySize)
	for _, action := range []Action{SetAside, OpenExisting} {
		name := map[Action]string{SetAside: "key lost", OpenExisting: "wrong key"}[action]
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			before := encryptedHistory(t, dir, testKey)
			writeSnapshot(t, before)
			s, aside, err := start(t.Context(), dir, Prepared{Key: newKey, Action: action}, fixedNow)
			if err != nil {
				t.Fatal(err)
			}
			if !aside {
				t.Error("not reported as set aside")
			}
			checkSetAside(t, dir, before, s)
			// The set-aside files open again with the old key.
			restored := t.TempDir()
			for _, suffix := range slices.Concat([]string{""}, journals) {
				data, err := os.ReadFile(filepath.Join(dir, dbName+asideStamp+suffix))
				if errors.Is(err, fs.ErrNotExist) {
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(restored, dbName+suffix), data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			copyDir(t, filepath.Join(dir, imagesDir+asideStamp), filepath.Join(restored, imagesDir))
			r, err := Open(t.Context(), restored, testKey)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			items, err := r.List(t.Context(), "", 0)
			if err != nil || len(items) != 2 {
				t.Fatalf("restored history: %d items, %v", len(items), err)
			}
			for _, it := range items {
				if _, err := r.ReadImage(t.Context(), it.ImageName); it.Kind == KindImage && err != nil {
					t.Errorf("restored image: %v", err)
				}
			}
		})
	}
}

// A history from a build before encryption is a plaintext SQLite file, which
// no key opens: it is set aside like any other.
func TestStartSetsAsideAPlaintextHistory(t *testing.T) {
	for _, inChain := range []bool{true, false} {
		name := map[bool]string{true: "key found", false: "key not found"}[inChain]
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			plain, err := open(t.Context(), dir, nil, testKey)
			if err != nil {
				t.Fatal(err)
			}
			addText(t, plain, "from an earlier build")
			if _, err := plain.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: []byte("old png")}); err != nil {
				t.Fatal(err)
			}
			if err := plain.Close(); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, dir)
			kc := keystore.NewFake(nil)
			if inChain {
				kc = keystore.NewFake(testKey)
			}
			p, err := Prepare(t.Context(), dir, kc)
			if err != nil {
				t.Fatal(err)
			}
			s, aside, err := start(t.Context(), dir, p, fixedNow)
			if err != nil {
				t.Fatal(err)
			}
			if !aside {
				t.Error("not reported as set aside")
			}
			checkSetAside(t, dir, before, s)
			header, err := os.ReadFile(filepath.Join(dir, dbName))
			if err != nil {
				t.Fatal(err)
			}
			if bytes.HasPrefix(header, []byte("SQLite format 3\x00")) {
				t.Error("the fresh history is plaintext")
			}
			r, err := Open(t.Context(), dir, p.Key)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			if got := list(t, r, ""); !slices.Equal(got, []string{"recorded after"}) {
				t.Errorf("fresh history holds %q", got)
			}
		})
	}
}

func TestStartSetsAsideAShortFile(t *testing.T) {
	dir := t.TempDir()
	writeDB(t, dir, []byte("SQLite"))
	p, err := Prepare(t.Context(), dir, keystore.NewFake(testKey))
	if err != nil {
		t.Fatal(err)
	}
	if p.Action != OpenExisting {
		t.Fatalf("action %d, want OpenExisting", p.Action)
	}
	s, aside, err := start(t.Context(), dir, p, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !aside {
		t.Error("not reported as set aside")
	}
	kept, err := os.ReadFile(filepath.Join(dir, dbName+asideStamp))
	if err != nil || string(kept) != "SQLite" {
		t.Errorf("set-aside file %q, %v; want the 6 bytes kept", kept, err)
	}
	if got := list(t, s, ""); len(got) != 0 {
		t.Errorf("fresh history holds %q", got)
	}
	addText(t, s, "recorded after")
}

func TestStartSetsNothingAsideOnOtherErrors(t *testing.T) {
	dir := t.TempDir()
	encryptedHistory(t, dir, testKey)
	// A file where the images folder goes fails the open after the key check.
	if err := os.RemoveAll(filepath.Join(dir, imagesDir)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, imagesDir), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dir)
	_, aside, err := Start(t.Context(), dir, Prepared{Key: testKey, Action: OpenExisting})
	if err == nil || errors.Is(err, ErrWrongKey) {
		t.Fatalf("got %v, want an error other than the key", err)
	}
	if aside {
		t.Error("reported as set aside")
	}
	if after := snapshot(t, dir); !maps.Equal(before, after) {
		t.Errorf("files changed: before %d, after %d", len(before), len(after))
	}
}

func TestSetAsideRefusesATakenName(t *testing.T) {
	dir := t.TempDir()
	encryptedHistory(t, dir, testKey)
	taken := filepath.Join(dir, dbName+asideStamp)
	if err := os.WriteFile(taken, []byte("earlier"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dir)
	_, _, err := start(t.Context(), dir, Prepared{Key: testKey, Action: SetAside}, fixedNow)
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("got %v, want the name refused", err)
	}
	if after := snapshot(t, dir); !maps.Equal(before, after) {
		t.Errorf("files changed: before %d, after %d", len(before), len(after))
	}
}

func TestStartSetsAsideImagesWithNoDatabase(t *testing.T) {
	for _, inChain := range []bool{true, false} {
		name := map[bool]string{true: "key found", false: "key not found"}[inChain]
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeOrphanImage(t, dir)
			before := snapshot(t, dir)
			kc := keystore.NewFake(nil)
			if inChain {
				kc = keystore.NewFake(testKey)
			}
			p, err := Prepare(t.Context(), dir, kc)
			if err != nil {
				t.Fatal(err)
			}
			s, aside, err := start(t.Context(), dir, p, fixedNow)
			if err != nil {
				t.Fatal(err)
			}
			if !aside {
				t.Error("not reported as set aside")
			}
			checkSetAside(t, dir, before, s)
			left, err := os.ReadDir(filepath.Join(dir, imagesDir))
			if err != nil || len(left) != 0 {
				t.Errorf("images/ of the fresh history holds %d files, %v", len(left), err)
			}
		})
	}
}

func TestSetAsideSyncsBeforeUnlinking(t *testing.T) {
	dir := t.TempDir()
	encryptedHistory(t, dir, testKey)
	db := filepath.Join(dir, dbName)
	var seen [][]bool
	sync := func(d string) error {
		var at []bool
		for _, path := range []string{db, db + asideStamp, filepath.Join(dir, imagesDir+asideStamp)} {
			ok, err := exists(path)
			if err != nil {
				return err
			}
			at = append(at, ok)
		}
		seen = append(seen, at)
		return syncDir(d)
	}
	if err := moveAside(dir, asideAt, sync); err != nil {
		t.Fatal(err)
	}
	// Database, its set-aside link and the renamed images/, at each sync.
	want := [][]bool{{true, true, true}, {false, true, true}}
	if !slices.EqualFunc(seen, want, slices.Equal) {
		t.Errorf("at each sync %v, want %v", seen, want)
	}
}
