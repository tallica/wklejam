//go:build !darwin

// Package about shows the standard macOS About panel.
package about

// Show does nothing: the panel is only on macOS.
func Show(Info) {}
