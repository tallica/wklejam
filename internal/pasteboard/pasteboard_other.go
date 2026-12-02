//go:build !darwin

package pasteboard

import (
	"context"
	"errors"
	"log/slog"

	"github.com/tallica/wklejam/internal/history"
)

// Board is the general pasteboard, which exists only on macOS.
type Board struct {
	Log *slog.Logger
}

func (Board) ChangeCount() int { return 0 }

func (Board) Read(context.Context) (history.Clip, error) {
	return history.Clip{}, errors.ErrUnsupported
}

func (Board) WriteText(string, []byte, []byte) (int, error) { return 0, errors.ErrUnsupported }

func (Board) WritePNG([]byte) (int, error) { return 0, errors.ErrUnsupported }

func (Board) WriteFiles([]string) (int, error) { return 0, errors.ErrUnsupported }
