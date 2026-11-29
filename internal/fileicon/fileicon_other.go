//go:build !darwin

// Package fileicon renders the icons Finder shows for files and apps.
package fileicon

import (
	"context"
	"errors"
)

// PNG is unsupported: file icons come from macOS.
func PNG(context.Context, string, int) ([]byte, error) { return nil, errors.ErrUnsupported }

func AppPNG(context.Context, string, int) ([]byte, error) { return nil, errors.ErrUnsupported }
