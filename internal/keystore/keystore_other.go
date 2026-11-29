//go:build !darwin

package keystore

import (
	"context"
	"errors"
)

// Login is the login Keychain, which exists only on macOS.
type Login struct{}

func (Login) Get(context.Context) ([]byte, error) { return nil, errors.ErrUnsupported }

func (Login) Create(context.Context, []byte) error { return errors.ErrUnsupported }
