package ui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestBounds(t *testing.T) {
	tests := []struct{ work, want application.Rect }{
		{
			application.Rect{X: 0, Y: 25, Width: 1440, Height: 800},
			application.Rect{X: 0, Y: 545, Width: 1440, Height: 280},
		},
		// A second display above and left of the primary one.
		{
			application.Rect{X: -1920, Y: -1080, Width: 1920, Height: 1055},
			application.Rect{X: -1920, Y: -305, Width: 1920, Height: 280},
		},
		{application.Rect{X: 0, Y: 0, Width: 640, Height: 200}, application.Rect{X: 0, Y: 0, Width: 640, Height: 200}},
	}
	for _, tt := range tests {
		if got := bounds(tt.work); got != tt.want {
			t.Errorf("bounds(%+v) = %+v, want %+v", tt.work, got, tt.want)
		}
	}
}

func TestNoticeIsShownOnce(t *testing.T) {
	p := &Panel{notice: "set aside"}
	if got := p.Notice(); got != "set aside" {
		t.Errorf("first Notice = %q", got)
	}
	if got := p.Notice(); got != "" {
		t.Errorf("second Notice = %q, want empty", got)
	}
}
