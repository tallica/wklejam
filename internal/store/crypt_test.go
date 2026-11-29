package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSealImage(t *testing.T) {
	c, err := imageCipher(testKey)
	if err != nil {
		t.Fatal(err)
	}
	const name = "a.bin"
	png := []byte("\x89PNG fake")
	sealed := sealImage(c, name, png)
	if sealed[0] != imageVersion || len(sealed) != 1+12+len(png)+16 {
		t.Errorf("sealed = version %d, %d bytes; want version 1, %d bytes", sealed[0], len(sealed), 1+12+len(png)+16)
	}
	if again := sealImage(c, name, png); bytes.Equal(again[1:13], sealed[1:13]) {
		t.Error("two seals share a nonce")
	}
	if got, err := openImage(c, name, sealed); err != nil || !bytes.Equal(got, png) {
		t.Fatalf("openImage = %q, %v; want the PNG", got, err)
	}

	for i := range sealed {
		tampered := bytes.Clone(sealed)
		tampered[i] ^= 1
		if _, err := openImage(c, name, tampered); err == nil {
			t.Errorf("byte %d flipped: opened", i)
		}
	}
	for _, data := range [][]byte{nil, {imageVersion}, sealed[:20]} {
		if _, err := openImage(c, name, data); err == nil {
			t.Errorf("openImage(%d bytes) succeeded", len(data))
		}
	}
	if _, err := openImage(c, "b.bin", sealed); err == nil {
		t.Error("opened under another name")
	}
	other, err := imageCipher(bytes.Repeat([]byte{0x43}, KeySize))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := openImage(other, name, sealed); err == nil {
		t.Error("opened with another key")
	}
}

func TestReadImageRefusesSwappedFile(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	a, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: []byte("png a")})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: []byte("png b")})
	if err != nil {
		t.Fatal(err)
	}
	images := filepath.Join(dir, imagesDir)
	if err := os.Rename(filepath.Join(images, a.ImageName), filepath.Join(images, b.ImageName)); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ReadImage(t.Context(), b.ImageName); err == nil {
		t.Errorf("ReadImage of a's file under b's name = %q, want an error", got)
	}
}

func TestReadImageRefusesNames(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	// A sealed file beside the images folder, which no name may reach.
	sealed := sealImage(s.images, "x.bin", []byte("png"))
	if err := os.WriteFile(filepath.Join(dir, "x.bin"), sealed, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", "../x.bin", "images/x.bin", "x.png", "missing.bin"} {
		if _, err := s.ReadImage(t.Context(), name); !errors.Is(err, ErrNotFound) {
			t.Errorf("ReadImage(%q): err = %v, want ErrNotFound", name, err)
		}
	}
}

func TestOpenRemovesTempImages(t *testing.T) {
	dir := t.TempDir()
	s, _ := openTest(t, dir)
	it, err := s.UpsertItem(t.Context(), Clip{Kind: KindImage, PNG: []byte("png")})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	images := filepath.Join(dir, imagesDir)
	for _, name := range []string{it.ImageName + ".tmp123", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(images, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	s, _ = openTest(t, dir)
	if names := imageFiles(t, dir); !slices.Equal(names, []string{it.ImageName, "notes.txt"}) {
		t.Errorf("images folder after Open = %q, want the image and the unrelated file", names)
	}
	if _, err := s.ReadImage(t.Context(), it.ImageName); err != nil {
		t.Errorf("ReadImage after Open: %v", err)
	}
}

func TestSyncDir(t *testing.T) {
	if err := syncDir(t.TempDir()); err != nil {
		t.Errorf("syncDir: %v", err)
	}
	if err := syncDir(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("syncDir(missing): err = %v, want not-exist", err)
	}
}
