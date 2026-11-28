// Package frontend holds the built Svelte panel for the Go binary to serve.
package frontend

import "embed"

// Dist is the Vite build output; `make frontend` writes it before any Go build.
//
//go:embed all:dist
var Dist embed.FS
