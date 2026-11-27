package test

import (
	"context"

	"github.com/cylixlee/fwb/internal/domain"
)

// Releases is an in-memory domain.WindowsSDKReleaseSource returning a fixed
// release and remembering the storage base it was asked about.
type Releases struct {
	Release domain.WindowsSDKRelease
	Err     error
	Base    string
}

func (r *Releases) Find(_ context.Context, _ domain.FlutterVersion, storageBase string) (domain.WindowsSDKRelease, error) {
	r.Base = storageBase
	return r.Release, r.Err
}
