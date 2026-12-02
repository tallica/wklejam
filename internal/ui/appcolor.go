package ui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	appIconPx      = 44 // 22 pt at 2x, the header's icon size
	appIconsPrefix = "/app-icons/"
	hueBins        = 12
)

var bundleID = regexp.MustCompile(`^[A-Za-z0-9.-]{1,255}$`)

// AppColors finds an app's icon and its colour by bundle id.
type AppColors struct {
	icon IconFunc // from a bundle id, as fileicon.AppPNG does
	log  *slog.Logger

	mu   sync.Mutex
	apps map[string]appLook
}

type appLook struct {
	color string
	png   []byte // nil when the icon could not be drawn
}

func NewAppColors(icon IconFunc, log *slog.Logger) *AppColors {
	return &AppColors{icon: icon, log: log, apps: map[string]appLook{}}
}

// Color returns a CSS colour for the app, or "" for none.
func (a *AppColors) Color(ctx context.Context, bundle string) string {
	return a.look(ctx, bundle).color
}

func (a *AppColors) Icon(ctx context.Context, bundle string) []byte {
	return a.look(ctx, bundle).png
}

// look draws each icon once; a failure is remembered, so it is not retried.
func (a *AppColors) look(ctx context.Context, bundle string) appLook {
	if a == nil || !bundleID.MatchString(bundle) {
		return appLook{}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if l, ok := a.apps[bundle]; ok {
		return l
	}
	var l appLook
	data, err := a.icon(ctx, bundle, appIconPx)
	if err == nil {
		var img image.Image
		if img, err = png.Decode(bytes.NewReader(data)); err == nil {
			l = appLook{color: dominant(img), png: data}
		}
	}
	if err != nil {
		a.log.Debug("app icon", "bundle", bundle, "err", err)
	}
	a.apps[bundle] = l
	return l
}

func (a *AppColors) iconURL(ctx context.Context, bundle string) string {
	if a.Icon(ctx, bundle) == nil {
		return ""
	}
	return appIconsPrefix + bundle + ".png"
}

// AppIcons serves /app-icons/<bundle id>.png and passes other requests to next.
func AppIcons(apps *AppColors) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path, ok := strings.CutPrefix(r.URL.Path, appIconsPrefix)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			bundle, ok := strings.CutSuffix(path, ".png")
			data := apps.Icon(r.Context(), bundle)
			if !ok || data == nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			http.ServeContent(w, r, path, time.Time{}, bytes.NewReader(data))
		})
	}
}

// dominant is the average colour of the icon's most common hue, counting
// only opaque pixels with colour enough to tell apps apart; "" when none has.
func dominant(img image.Image) string {
	var bins [hueBins]struct{ weight, r, g, b float64 }
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if a16 < 0xc000 {
				continue
			}
			// Un-premultiply, to 0..1.
			r, g, b := float64(r16)/float64(a16), float64(g16)/float64(a16), float64(b16)/float64(a16)
			hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
			if hi < 0.2 || hi-lo < 0.25*hi {
				continue
			}
			bin := &bins[int(hue(r, g, b, hi, lo)/360*hueBins)%hueBins]
			w := hi - lo
			bin.weight += w
			bin.r += r * w
			bin.g += g * w
			bin.b += b * w
		}
	}
	best := 0
	for i := range bins {
		if bins[i].weight > bins[best].weight {
			best = i
		}
	}
	bin := bins[best]
	if bin.weight == 0 {
		return ""
	}
	to8 := func(v float64) int { return int(math.Round(v / bin.weight * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", to8(bin.r), to8(bin.g), to8(bin.b))
}

func hue(r, g, b, hi, lo float64) float64 {
	d := hi - lo
	var h float64
	switch hi {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h
}
