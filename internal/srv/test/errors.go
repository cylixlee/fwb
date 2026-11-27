package test

import (
	"errors"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// ErrInjected is what a fake returns when a test forces a failure.
var ErrInjected = errors.New("injected failure")

// CodeOf reports the domain.ErrorCode carried by err.
func CodeOf(t *testing.T, err error) consts.ErrorCode {
	t.Helper()
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) {
		t.Fatalf("error %v is not a domain error", err)
	}
	return domainErr.Code
}

// Must calls fn once and fails the test when it reports an error.
func Must[T any](t *testing.T, fn func() (T, error)) T {
	t.Helper()
	value, err := fn()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return value
}
