package store

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tallica/wklejam/internal/keystore"
)

// Database files of each kind Prepare may find, each written into a new
// directory. Only none and empty are no history.
var dbFiles = map[string]func(t *testing.T, dir string){
	"none": func(*testing.T, string) {},
	"empty": func(t *testing.T, dir string) {
		t.Helper()
		writeDB(t, dir, nil)
	},
	"plaintext": func(t *testing.T, dir string) {
		t.Helper()
		s, err := open(t.Context(), dir, nil, testKey)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	},
	"encrypted store": func(t *testing.T, dir string) {
		t.Helper()
		s, err := Open(t.Context(), dir, testKey)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	},
	"encrypted": func(t *testing.T, dir string) {
		t.Helper()
		writeDB(t, dir, bytes.Repeat([]byte{0xa5}, 4096))
	},
	"empty images": func(t *testing.T, dir string) {
		t.Helper()
		if err := os.Mkdir(filepath.Join(dir, imagesDir), 0o700); err != nil {
			t.Fatal(err)
		}
	},
	"images only": writeOrphanImage,
	"short": func(t *testing.T, dir string) {
		t.Helper()
		writeDB(t, dir, []byte("SQLite"))
	},
}

// writeOrphanImage writes images/ with a PNG from a build before encryption,
// and no database.
func writeOrphanImage(t *testing.T, dir string) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(dir, imagesDir), 0o700); err != nil {
		t.Fatal(err)
	}
	png := filepath.Join(dir, imagesDir, "11111111-1111-4111-8111-111111111111.png")
	if err := os.WriteFile(png, []byte("old png"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeDB(t *testing.T, dir string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, dbName), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// snapshot reads every file under dir, so a test can check nothing changed.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		files[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestPrepareDecisionTable(t *testing.T) {
	stored := bytes.Repeat([]byte{7}, KeySize)
	for _, tc := range []struct {
		file    string
		inChain bool
		want    Action
	}{
		{"none", false, OpenFresh},
		{"none", true, OpenFresh},
		{"empty", false, OpenFresh},
		{"empty", true, OpenFresh},
		{"plaintext", false, SetAside},
		{"plaintext", true, OpenExisting},
		{"encrypted", true, OpenExisting},
		{"encrypted", false, SetAside},
		{"encrypted store", true, OpenExisting},
		{"encrypted store", false, SetAside},
		{"short", true, OpenExisting},
		{"short", false, SetAside},
		{"empty images", true, OpenFresh},
		{"empty images", false, OpenFresh},
		{"images only", true, SetAside},
		{"images only", false, SetAside},
	} {
		name := tc.file + "/not found"
		if tc.inChain {
			name = tc.file + "/found"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			dbFiles[tc.file](t, dir)
			before := snapshot(t, dir)
			kc := keystore.NewFake(nil)
			if tc.inChain {
				kc = keystore.NewFake(stored)
			}
			got, err := Prepare(t.Context(), dir, kc)
			if err != nil {
				t.Fatal(err)
			}
			if got.Action != tc.want {
				t.Errorf("action %d, want %d", got.Action, tc.want)
			}
			if len(got.Key) != KeySize || !bytes.Equal(got.Key, kc.Key()) {
				t.Errorf("key %x, keychain holds %x", got.Key, kc.Key())
			}
			wantCreates := 1
			if tc.inChain {
				wantCreates = 0
				if !bytes.Equal(got.Key, stored) {
					t.Errorf("key %x, want the stored %x", got.Key, stored)
				}
			} else if bytes.Equal(got.Key, make([]byte, KeySize)) {
				t.Error("new key is all zeros")
			}
			if kc.Creates != wantCreates {
				t.Errorf("%d keychain creates, want %d", kc.Creates, wantCreates)
			}
			if after := snapshot(t, dir); !maps.Equal(before, after) {
				t.Errorf("files changed: before %d, after %d", len(before), len(after))
			}
		})
	}
}

func TestPrepareChangesNothingOnKeychainError(t *testing.T) {
	errOther := errors.New("keychain: status -50")
	for _, tc := range []struct {
		name string
		kc   func() *keystore.Fake
		want error
	}{
		{"get denied", func() *keystore.Fake {
			f := keystore.NewFake(nil)
			f.GetErr = keystore.ErrDenied
			return f
		}, keystore.ErrDenied},
		{"get other", func() *keystore.Fake {
			f := keystore.NewFake(nil)
			f.GetErr = errOther
			return f
		}, errOther},
		{"create denied", func() *keystore.Fake {
			f := keystore.NewFake(nil)
			f.CreateErr = keystore.ErrDenied
			return f
		}, keystore.ErrDenied},
	} {
		for file, write := range dbFiles {
			t.Run(tc.name+"/"+file, func(t *testing.T) {
				dir := t.TempDir()
				write(t, dir)
				before := snapshot(t, dir)
				kc := tc.kc()
				got, err := Prepare(t.Context(), dir, kc)
				if !errors.Is(err, tc.want) {
					t.Fatalf("got %v, want %v", err, tc.want)
				}
				if got.Key != nil || got.Action != 0 {
					t.Errorf("got %+v alongside the error", got)
				}
				if errors.Is(err, keystore.ErrNotFound) {
					t.Errorf("%v reads as a missing key", err)
				}
				if kc.Creates != 0 || kc.Key() != nil {
					t.Errorf("keychain changed: %d creates", kc.Creates)
				}
				if after := snapshot(t, dir); !maps.Equal(before, after) {
					t.Errorf("files changed: before %d, after %d", len(before), len(after))
				}
			})
		}
	}
}

func TestPrepareRejectsKeyOfWrongLength(t *testing.T) {
	for _, n := range []int{0, 16, KeySize + 1} {
		kc := keystore.NewFake(make([]byte, n))
		_, err := Prepare(t.Context(), t.TempDir(), kc)
		if err == nil || !strings.Contains(err.Error(), `"`+keystore.Service+`"`) ||
			!strings.Contains(err.Error(), `"`+keystore.Account+`"`) {
			t.Errorf("%d-byte key: got %v, want an error naming the Keychain item", n, err)
		}
		if kc.Creates != 0 {
			t.Errorf("%d-byte key: replaced in the keychain", n)
		}
	}
}

func TestPrepareFailsOnUnreadableDatabase(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, dbName), 0o700); err != nil {
		t.Fatal(err)
	}
	kc := keystore.NewFake(nil)
	if _, err := Prepare(t.Context(), dir, kc); err == nil {
		t.Fatal("no error for a directory in place of the database")
	}
	if kc.Creates != 0 {
		t.Error("a key was stored before the database was read")
	}
}
