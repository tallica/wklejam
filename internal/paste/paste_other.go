//go:build !darwin

// Package paste pastes into the app that was in front when the panel opened.
package paste

import "errors"

// Paster pastes only on macOS; elsewhere nothing is trusted to paste.
type Paster struct{}

func (*Paster) Remember() {}

func (*Paster) Reactivate() bool { return false }

func (*Paster) Trusted() bool { return false }

func (*Paster) Prompt() bool { return false }

func (*Paster) PostCmdV() error { return errors.ErrUnsupported }
