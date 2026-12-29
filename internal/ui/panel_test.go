package ui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestBounds(t *testing.T) {
	tests := []struct {
		work   application.Rect
		height int
		want   application.Rect
	}{
		{
			application.Rect{X: 0, Y: 25, Width: 1440, Height: 800},
			panelHeight,
			application.Rect{X: 0, Y: 545, Width: 1440, Height: 280},
		},
		{
			application.Rect{X: 0, Y: 25, Width: 1440, Height: 800},
			tallHeight,
			application.Rect{X: 0, Y: 345, Width: 1440, Height: 480},
		},
		// A second display above and left of the primary one.
		{
			application.Rect{X: -1920, Y: -1080, Width: 1920, Height: 1055},
			panelHeight,
			application.Rect{X: -1920, Y: -305, Width: 1920, Height: 280},
		},
		{
			application.Rect{X: -1920, Y: -1080, Width: 1920, Height: 1055},
			tallHeight,
			application.Rect{X: -1920, Y: -505, Width: 1920, Height: 480},
		},
		// A work area shorter than the tall panel caps it; the usual one still fits.
		{
			application.Rect{X: 0, Y: 25, Width: 1024, Height: 400},
			tallHeight,
			application.Rect{X: 0, Y: 25, Width: 1024, Height: 400},
		},
		{
			application.Rect{X: 0, Y: 25, Width: 1024, Height: 400},
			panelHeight,
			application.Rect{X: 0, Y: 145, Width: 1024, Height: 280},
		},
		{
			application.Rect{X: 0, Y: 0, Width: 640, Height: 200},
			panelHeight,
			application.Rect{X: 0, Y: 0, Width: 640, Height: 200},
		},
	}
	for _, tt := range tests {
		if got := bounds(tt.work, tt.height); got != tt.want {
			t.Errorf("bounds(%+v, %d) = %+v, want %+v", tt.work, tt.height, got, tt.want)
		}
	}
}

// Hide clears the work area to zero, as it is before the first Show.
func TestSetTallWithoutAWorkAreaIsANoOp(t *testing.T) {
	p := &Panel{} // no window: a call that reached it would panic
	p.SetTall(true)
	p.SetTall(false)
}

func TestNoticeLastsTheFirstOpeningOnly(t *testing.T) {
	p := &Panel{notice: "set aside"}
	// Read before the first opening and during it, as the frontend may.
	if got := p.Notice(); got != "set aside" {
		t.Errorf("Notice before the panel opens = %q", got)
	}
	p.shown()
	if got := p.Notice(); got != "set aside" {
		t.Errorf("Notice on the first opening = %q", got)
	}
	p.shown()
	if got := p.Notice(); got != "" {
		t.Errorf("Notice on the second opening = %q, want empty", got)
	}
}

func TestOnlyTheLatestShowIsCurrent(t *testing.T) {
	p := &Panel{}
	first := p.shown()
	if !p.current(first) {
		t.Error("the only show is not current")
	}
	second := p.shown()
	if p.current(first) {
		t.Error("an earlier show is still current")
	}
	if !p.current(second) {
		t.Error("the latest show is not current")
	}
}
