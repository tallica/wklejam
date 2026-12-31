package ui

import (
	"net/http"
	"strings"
)

// uuidPattern is an item id in an asset URL.
const uuidPattern = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`

// under serves the paths below prefix with serve, which gets the rest of the
// path, and passes every other request to next.
func under(
	prefix string, serve func(w http.ResponseWriter, r *http.Request, path string),
) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path, ok := strings.CutPrefix(r.URL.Path, prefix)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			serve(w, r, path)
		})
	}
}
