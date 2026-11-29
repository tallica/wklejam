package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const asideMarker = ".unreadable-"

var journals = []string{"-wal", "-shm", "-journal"}

// Start opens the history in dir as Prepare decided. Only SetAside or
// ErrWrongKey moves anything; any other error leaves the files as they were.
func Start(ctx context.Context, dir string, p Prepared) (s *Store, setAside bool, err error) {
	return start(ctx, dir, p, time.Now)
}

func start(ctx context.Context, dir string, p Prepared, now func() time.Time) (*Store, bool, error) {
	if len(p.Key) != KeySize {
		return nil, false, fmt.Errorf("database key is %d bytes, want %d", len(p.Key), KeySize)
	}
	switch p.Action {
	case OpenFresh, OpenExisting:
	case SetAside:
		return openAside(ctx, dir, p.Key, now())
	default:
		return nil, false, fmt.Errorf("unknown startup action %d", p.Action)
	}
	s, err := Open(ctx, dir, p.Key)
	if errors.Is(err, ErrWrongKey) {
		return openAside(ctx, dir, p.Key, now())
	}
	return s, false, err
}

func openAside(ctx context.Context, dir string, key []byte, at time.Time) (*Store, bool, error) {
	if err := moveAside(dir, at, syncDir); err != nil {
		return nil, false, fmt.Errorf("set the unreadable history aside: %w", err)
	}
	s, err := Open(ctx, dir, key)
	return s, true, err
}

// moveAside renames the database, its journals and images/ with at's stamp.
// The links and the rename are synced before any unlink, and journals are
// unlinked first, so neither a crash nor a power loss parts a database from
// its journal or frees it; a link also refuses a name already taken.
func moveAside(dir string, at time.Time, sync func(dir string) error) error {
	stamp := asideMarker + at.Format("20060102-150405")
	db := filepath.Join(dir, dbName)
	for _, suffix := range slices.Concat([]string{""}, journals) {
		err := os.Link(db+suffix, db+stamp+suffix)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
	}
	images := filepath.Join(dir, imagesDir)
	ok, err := exists(images)
	if err != nil {
		return err
	}
	if ok {
		taken, err := exists(images + stamp)
		if err != nil {
			return err
		}
		if taken {
			return fmt.Errorf("%s%s: %w", imagesDir, stamp, os.ErrExist)
		}
		if err := os.Rename(images, images+stamp); err != nil {
			return err
		}
	}
	if err := sync(dir); err != nil {
		return err
	}
	for _, suffix := range slices.Concat(journals, []string{""}) {
		if err := removeIfExists(db + suffix); err != nil {
			return err
		}
	}
	return sync(dir)
}

func exists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
