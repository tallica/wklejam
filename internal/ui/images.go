package ui

import (
	"net/http"
	"os"
	"regexp"
	"strings"
)

const imagesPrefix = "/images/"

// imageName is the store's file name for an image: its item's UUID.
var imageName = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.png$`)

// Images serves the PNG files in dir under /images/, for the cards' image
// URLs, and passes every other request to next.
func Images(dir string) func(next http.Handler) http.Handler {
	files := os.DirFS(dir)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name, ok := strings.CutPrefix(r.URL.Path, imagesPrefix)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			if !imageName.MatchString(name) {
				http.NotFound(w, r)
				return
			}
			http.ServeFileFS(w, r, files, name)
		})
	}
}
