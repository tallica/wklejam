package ui

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

// icon is a 10 by 10 image: n pixels of each colour, in order, then clear.
func icon(fill ...any) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	i := 0
	for k := 0; k < len(fill); k += 2 {
		for range fill[k+1].(int) {
			img.Set(i%10, i/10, fill[k].(color.Color))
			i++
		}
	}
	return img
}

func TestDominant(t *testing.T) {
	blue := color.NRGBA{0x20, 0x60, 0xe0, 0xff}
	red := color.NRGBA{0xe0, 0x20, 0x20, 0xff}
	white := color.NRGBA{0xff, 0xff, 0xff, 0xff}
	black := color.NRGBA{0, 0, 0, 0xff}
	clearRed := color.NRGBA{0xe0, 0x20, 0x20, 0x40}
	for name, tt := range map[string]struct {
		img  image.Image
		want string
	}{
		"most common hue":              {icon(blue, 30, red, 10), "#2060e0"},
		"white and black do not count": {icon(white, 60, black, 30, red, 5), "#e02020"},
		"see-through does not count":   {icon(clearRed, 80, blue, 5), "#2060e0"},
		"grey only":                    {icon(color.NRGBA{0x80, 0x80, 0x88, 0xff}, 100), ""},
		"empty":                        {icon(), ""},
	} {
		if got := dominant(tt.img); got != tt.want {
			t.Errorf("%s: dominant = %q, want %q", name, got, tt.want)
		}
	}
}

func TestAppColorsDrawsEachIconOnce(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, icon(color.NRGBA{0x20, 0x60, 0xe0, 0xff}, 50)); err != nil {
		t.Fatal(err)
	}
	drawn := map[string]int{}
	a := NewAppColors(func(_ context.Context, bundle string, _ int) ([]byte, error) {
		drawn[bundle]++
		if bundle == "com.example.gone" {
			return nil, errors.New("no such app")
		}
		return buf.Bytes(), nil
	}, slog.New(slog.DiscardHandler))

	for range 2 {
		if got := a.Color(t.Context(), "com.example.app"); got != "#2060e0" {
			t.Errorf("colour = %q, want #2060e0", got)
		}
		if got := a.Color(t.Context(), "com.example.gone"); got != "" {
			t.Errorf("colour of a missing app = %q, want none", got)
		}
	}
	if got := a.Color(t.Context(), ""); got != "" || len(drawn) != 2 {
		t.Errorf("no bundle: colour %q, drawn %v", got, drawn)
	}
	if drawn["com.example.app"] != 1 || drawn["com.example.gone"] != 1 {
		t.Errorf("icons drawn %v, want each once", drawn)
	}
	var none *AppColors
	if got := none.Color(t.Context(), "com.example.app"); got != "" {
		t.Errorf("nil AppColors colour = %q", got)
	}
}

func TestAppIcons(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, icon(color.NRGBA{0x20, 0x60, 0xe0, 0xff}, 50)); err != nil {
		t.Fatal(err)
	}
	var asked []string
	apps := NewAppColors(func(_ context.Context, bundle string, _ int) ([]byte, error) {
		asked = append(asked, bundle)
		if bundle == "com.example.gone" {
			return nil, errors.New("no such app")
		}
		return buf.Bytes(), nil
	}, slog.New(slog.DiscardHandler))
	if got := apps.iconURL(t.Context(), "com.example.app"); got != "/app-icons/com.example.app.png" {
		t.Errorf("icon URL = %q", got)
	}
	if got := apps.iconURL(t.Context(), "com.example.gone"); got != "" {
		t.Errorf("icon URL of a missing app = %q, want none", got)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	h := AppIcons(apps)(next)
	for path, want := range map[string]int{
		"/app-icons/com.example.app.png":  http.StatusOK,
		"/app-icons/com.example.gone.png": http.StatusNotFound,
		"/app-icons/com.example.app":      http.StatusNotFound,
		"/app-icons/..%2Fsecret.png":      http.StatusNotFound,
		"/index.html":                     http.StatusTeapot,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://wails.localhost"+path, http.NoBody))
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
		if want != http.StatusOK {
			continue
		}
		if !bytes.Equal(rec.Body.Bytes(), buf.Bytes()) {
			t.Errorf("%s: body is not the icon", path)
		}
		if got := rec.Header().Get("Content-Type"); got != "image/png" {
			t.Errorf("%s: Content-Type = %q, want image/png", path, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "" {
			t.Errorf("%s: Cache-Control = %q, want none", path, got)
		}
	}
	for _, b := range asked {
		if b != "com.example.app" && b != "com.example.gone" {
			t.Errorf("drew the icon of %q", b)
		}
	}
}
