//go:build !darwin

// Package opacity sets how opaque a window is.
package opacity

import "unsafe"

// Set does nothing: opacity is only set on macOS.
func Set(unsafe.Pointer, float64) {}
