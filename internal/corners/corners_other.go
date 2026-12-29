//go:build !darwin

// Package corners sets which corners of a window are rounded.
package corners

import "unsafe"

// RoundTop does nothing: corners are only set on macOS.
func RoundTop(unsafe.Pointer) {}
