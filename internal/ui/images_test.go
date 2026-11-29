package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tallica/wklejam/internal/store"
)

// fakeImages holds decrypted PNGs by file name.
type fakeImages map[string][]byte

func (f fakeImages) ReadImage(_ context.Context, name string) ([]byte, error) {
	if name == "0b9c3a52-4c1e-4b8e-9f2a-6d7e8f90ffff.bin" {
		return nil, errors.New("message authentication failed")
	}
	data, ok := f[name]
	if !ok {
		return nil, fmt.Errorf("image %s: %w", name, store.ErrNotFound)
	}
	return data, nil
}

func TestImages(t *testing.T) {
	const id = "0b9c3a52-4c1e-4b8e-9f2a-6d7e8f901234"
	images := fakeImages{id + ".bin": []byte("png"), "secret.bin": []byte("no")}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	h := Images(images)(next)

	tests := []struct {
		path string
		want int
	}{
		{"/images/" + id + ".png", http.StatusOK},
		{"/index.html", http.StatusTeapot},
		{"/images/", http.StatusNotFound},
		{"/images/" + id + ".bin", http.StatusNotFound},
		{"/images/../secret.png", http.StatusNotFound},
		{"/images/secret.png", http.StatusNotFound},
		{"/images/" + id + ".png/x", http.StatusNotFound},
		{"/images/x/" + id + ".png", http.StatusNotFound},
		{"/images/0b9c3a52-4c1e-4b8e-9f2a-6d7e8f909999.png", http.StatusNotFound},
		{"/images/0b9c3a52-4c1e-4b8e-9f2a-6d7e8f90ffff.png", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://wails.localhost"+tt.path, http.NoBody))
		if rec.Code != tt.want {
			t.Errorf("GET %s = %d, want %d", tt.path, rec.Code, tt.want)
		}
		if rec.Code != http.StatusOK {
			continue
		}
		if body := rec.Body.String(); body != "png" {
			t.Errorf("GET %s body = %q, want the decrypted image", tt.path, body)
		}
		if got := rec.Header().Get("Content-Type"); got != "image/png" {
			t.Errorf("GET %s Content-Type = %q, want image/png", tt.path, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET %s Cache-Control = %q, want no-store", tt.path, got)
		}
	}
}
