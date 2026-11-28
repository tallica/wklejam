package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestImages(t *testing.T) {
	dir := t.TempDir()
	const name = "0b9c3a52-4c1e-4b8e-9f2a-6d7e8f901234.png"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "secret.png"), []byte("no"), 0o600); err != nil {
		t.Fatal(err)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	h := Images(dir)(next)

	tests := []struct {
		path string
		want int
	}{
		{"/images/" + name, http.StatusOK},
		{"/index.html", http.StatusTeapot},
		{"/images/", http.StatusNotFound},
		{"/images/../secret.png", http.StatusNotFound},
		{"/images/" + name + "/x", http.StatusNotFound},
		{"/images/0b9c3a52-4c1e-4b8e-9f2a-6d7e8f909999.png", http.StatusNotFound},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://wails.localhost"+tt.path, http.NoBody))
		if rec.Code != tt.want {
			t.Errorf("GET %s = %d, want %d", tt.path, rec.Code, tt.want)
		}
	}
}
