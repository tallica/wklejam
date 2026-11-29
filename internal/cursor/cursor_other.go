//go:build !darwin

// Package cursor reports where the mouse pointer is.
package cursor

// Location is 0, 0: the pointer is only read on macOS.
func Location() (x, y int) { return 0, 0 }
