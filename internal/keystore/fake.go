package keystore

import (
	"context"
	"slices"
	"sync"
)

// Fake is an in-memory Keychain for tests. GetErr and CreateErr, when set,
// are returned in place of the call's result.
type Fake struct {
	mu        sync.Mutex
	key       []byte
	GetErr    error
	CreateErr error
	Creates   int
}

// NewFake returns a Fake holding key, or no key when key is nil.
func NewFake(key []byte) *Fake { return &Fake{key: slices.Clone(key)} }

func (f *Fake) Get(context.Context) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.GetErr != nil {
		return nil, f.GetErr
	}
	if f.key == nil {
		return nil, ErrNotFound
	}
	return slices.Clone(f.key), nil
}

func (f *Fake) Create(_ context.Context, key []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.CreateErr != nil {
		return f.CreateErr
	}
	f.Creates++
	f.key = slices.Clone(key)
	return nil
}

// Key returns the key the Fake holds, nil when none.
func (f *Fake) Key() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.key)
}
