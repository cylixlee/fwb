// Package test provides in-memory implementations of the domain ports the
// srv use cases depend on. Everything here is a test fixture: the sample paths
// and values it carries are literals on purpose.
package test

import (
	"context"

	"github.com/cylixlee/fwb/internal/domain"
)

// Flutter is an in-memory domain.WSLFlutterCLI.
type Flutter struct {
	AvailableErr error
	Current      domain.FlutterVersion
	VersionErr   error
	ConfigureErr error
	Configured   int
}

func (f *Flutter) Available() error { return f.AvailableErr }

func (f *Flutter) Version(context.Context) (domain.FlutterVersion, error) {
	return f.Current, f.VersionErr
}

func (f *Flutter) ConfigureCustomDevices(context.Context) error {
	f.Configured++
	return f.ConfigureErr
}
