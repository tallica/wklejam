//go:build !darwin

// Package fileicon renders the icon Finder shows for a file.
package fileicon

import (
	"context"
	"errors"
)

// PNG is unsupported: file icons come from macOS.
func PNG(context.Context, string, int) ([]byte, error) { return nil, errors.ErrUnsupported }
