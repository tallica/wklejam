package ui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"log/slog"
	"math"
	"sync"
)

const (
	appIconPx = 32
	hueBins   = 12
)

// AppColors finds the colour of an app's icon by its bundle id, drawing each
// icon once.
type AppColors struct {
	icon IconFunc // from a bundle id, as fileicon.AppPNG does
	log  *slog.Logger

	mu     sync.Mutex
	colors map[string]string
}

func NewAppColors(icon IconFunc, log *slog.Logger) *AppColors {
	return &AppColors{icon: icon, log: log, colors: map[string]string{}}
}

// Color returns a CSS colour for the app, or "" for an unknown app or a
// colourless icon. A failure is remembered too, so it is not retried.
func (a *AppColors) Color(ctx context.Context, bundle string) string {
	if a == nil || bundle == "" {
		return ""
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if c, ok := a.colors[bundle]; ok {
		return c
	}
	var c string
	data, err := a.icon(ctx, bundle, appIconPx)
	if err == nil {
		var img image.Image
		if img, err = png.Decode(bytes.NewReader(data)); err == nil {
			c = dominant(img)
		}
	}
	if err != nil {
		a.log.Debug("app icon colour", "bundle", bundle, "err", err)
	}
	a.colors[bundle] = c
	return c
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
