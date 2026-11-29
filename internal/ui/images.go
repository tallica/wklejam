package ui

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/tallica/wklejam/internal/store"
)

const (
	imagesPrefix = "/images/"
	// storedExt is the store's extension for an image file; URLs say .png.
	storedExt = ".bin"
)

// imageURL is an image URL after imagesPrefix; only a UUID reaches the store.
var imageURL = regexp.MustCompile(`^([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\.png$`)

// ImageReader returns the decrypted PNG of an image file, as *store.Store does.
type ImageReader interface {
	ReadImage(ctx context.Context, name string) ([]byte, error)
}

// Images serves the store's images under /images/, for the cards' image
// URLs, and passes every other request to next.
func Images(images ImageReader) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path, ok := strings.CutPrefix(r.URL.Path, imagesPrefix)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			m := imageURL.FindStringSubmatch(path)
			if m == nil {
				http.NotFound(w, r)
				return
			}
			data, err := images.ReadImage(r.Context(), m[1]+storedExt)
			if errors.Is(err, store.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				http.Error(w, "the image could not be read", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "no-store")
			http.ServeContent(w, r, path, time.Time{}, bytes.NewReader(data))
		})
	}
}

// imageURLPath is the URL a card shows the image file name at.
func imageURLPath(name string) string {
	return imagesPrefix + strings.TrimSuffix(name, storedExt) + ".png"
}
