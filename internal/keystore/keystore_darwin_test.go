package keystore

import (
	"errors"
	"testing"
)

func TestStatusError(t *testing.T) {
	const (
		success = iota
		notFound
		denied
		other
	)
	for _, tc := range []struct {
		status int32
		want   int
	}{
		{0, success},
		{-25300, notFound},
		{-25293, denied},
		{-25308, denied},
		{-128, denied},
		{-25299, other}, // a duplicate item
		{-50, other},
	} {
		err := statusError(tc.status)
		got := other
		switch {
		case err == nil:
			got = success
		case errors.Is(err, ErrNotFound):
			got = notFound
		case errors.Is(err, ErrDenied):
			got = denied
		}
		if got != tc.want {
			t.Errorf("status %d: got %v", tc.status, err)
		}
	}
}
