package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ImageExt names image files by what they hold: sealed bytes, not a PNG.
const ImageExt = ".bin"

// tempMarker follows an image's name in the temporary file writeImage renames.
const tempMarker = ".tmp"

// ReadImage returns the PNG in the image file name, an Item's ImageName. A
// name outside the images folder, or not in it, is ErrNotFound.
func (s *Store) ReadImage(ctx context.Context, name string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if filepath.Base(name) != name || filepath.Ext(name) != ImageExt {
		return nil, fmt.Errorf("image %q: %w", name, ErrNotFound)
	}
	data, err := os.ReadFile(filepath.Join(s.dir, imagesDir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("image %s: %w", name, ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return openImage(s.images, name, data)
}

// writeImage seals png into the images folder as name. The file is synced
// under a temporary name and then renamed, so name is never a partial file.
func (s *Store) writeImage(name string, png []byte) (err error) {
	dir := filepath.Join(s.dir, imagesDir)
	f, err := os.CreateTemp(dir, name+tempMarker+"*")
	if err != nil {
		return err
	}
	written := f.Name()
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(written))
		}
	}()
	_, err = f.Write(sealImage(s.images, name, png))
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err = os.Rename(written, filepath.Join(dir, name)); err != nil {
		return err
	}
	written = filepath.Join(dir, name)
	return syncDir(dir)
}

// syncDir makes the renames and removals in dir durable.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// removeTemps deletes the temporary files an interrupted writeImage left.
func removeTemps(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.Contains(e.Name(), ImageExt+tempMarker) {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// removeOrphans deletes the image files that no item has, as a crash between
// writeImage and the commit leaves, once a call before cutoff, in Unix
// milliseconds, has found them so.
func (s *Store) removeOrphans(ctx context.Context, cutoff int64) error {
	dir := filepath.Join(s.dir, imagesDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		if !e.Type().IsRegular() || filepath.Ext(e.Name()) != ImageExt {
			continue
		}
		seen, orphan, err := s.orphanSince(ctx, e.Name())
		if err == nil && orphan && seen < cutoff {
			err = removeIfExists(filepath.Join(dir, e.Name()))
			if err == nil {
				_, err = s.db.ExecContext(ctx, "DELETE FROM orphan_images WHERE name = ?", e.Name())
			}
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// orphanSince reports whether no item has the image file name, and when that was
// first found, which is now for one not found before.
func (s *Store) orphanSince(ctx context.Context, name string) (seen int64, orphan bool, err error) {
	var used bool
	err = s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM items WHERE id = ? AND blob_path <> '')",
		strings.TrimSuffix(name, ImageExt)).Scan(&used)
	if err != nil || used {
		return 0, false, err
	}
	err = s.db.QueryRowContext(ctx, `INSERT INTO orphan_images (name, seen_at) VALUES (?, ?)
		ON CONFLICT (name) DO UPDATE SET seen_at = seen_at RETURNING seen_at`, name, s.nowMilli()).Scan(&seen)
	return seen, err == nil, err
}
