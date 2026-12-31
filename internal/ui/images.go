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

const imagesPrefix = "/images/"

// imageURL is an image URL after imagesPrefix; only a UUID reaches the store.
var imageURL = regexp.MustCompile(`^(` + uuidPattern + `)\.png$`)

// ImageReader returns the decrypted PNG of an image file, as *store.Store does.
type ImageReader interface {
	ReadImage(ctx context.Context, name string) ([]byte, error)
}

// Images serves the store's images under /images/, for the cards' image
// URLs, and passes every other request to next.
func Images(images ImageReader) func(next http.Handler) http.Handler {
	return under(imagesPrefix, func(w http.ResponseWriter, r *http.Request, path string) {
		m := imageURL.FindStringSubmatch(path)
		if m == nil {
			http.NotFound(w, r)
			return
		}
		data, err := images.ReadImage(r.Context(), m[1]+store.ImageExt)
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

// imageURLPath is the URL a card shows the image file name at.
func imageURLPath(name string) string {
	return imagesPrefix + strings.TrimSuffix(name, store.ImageExt) + ".png"
}
