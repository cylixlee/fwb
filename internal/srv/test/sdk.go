package test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// Provider is an in-memory domain.SDKProvider returning a fixed SDK.
type Provider struct {
	SDK          *domain.WindowsSDK
	Err          error
	Want         domain.FlutterVersion
	StaleSDKs    []string
	PruneErr     error
	PrunedKeep   domain.FlutterVersion
	PruneCalls   int
	SDKEntries   []domain.SDKEntry
	InstalledErr error
}

func (p *Provider) Ensure(_ context.Context, want domain.FlutterVersion, _ domain.EventReporter) (*domain.WindowsSDK, error) {
	p.Want = want
	return p.SDK, p.Err
}

// Store is an in-memory domain.SDKStore.
type Store struct {
	RootDir      string
	RootErr      error
	CachedSDK    *domain.WindowsSDK
	Hit          bool
	Prepared     *domain.WindowsSDK
	PrepErr      error
	Marked       int
	MarkErr      error
	Digest       string
	SumErr       error
	Sums         int
	StaleSDKs    []string
	PruneErr     error
	PrunedKeep   domain.FlutterVersion
	PruneCalls   int
	SDKEntries   []domain.SDKEntry
	InstalledErr error
}

func (s *Store) Root(context.Context) (string, error) { return s.RootDir, s.RootErr }

func (s *Store) Cached(context.Context, domain.FlutterVersion) (*domain.WindowsSDK, bool) {
	return s.CachedSDK, s.Hit
}

func (s *Store) Prepare(context.Context, domain.FlutterVersion) (*domain.WindowsSDK, error) {
	return s.Prepared, s.PrepErr
}

func (s *Store) MarkReady(context.Context, domain.FlutterVersion) error {
	s.Marked++
	return s.MarkErr
}

func (s *Store) Checksum(string) (string, error) {
	s.Sums++
	return s.Digest, s.SumErr
}

// SDKIn returns the SDK an extraction into dir produces.
func SDKIn(dir string) *domain.WindowsSDK {
	return &domain.WindowsSDK{
		Root:        dir,
		FlutterRoot: filepath.Join(dir, consts.FlutterSDKInnerDirName),
	}
}

// WriteSDK lays out <root>/bin/flutter.bat, the shape of an override SDK.
func WriteSDK(t *testing.T, root string) string {
	t.Helper()
	sdk := domain.WindowsSDK{Root: root, FlutterRoot: root}
	if err := os.MkdirAll(filepath.Dir(sdk.FlutterBat()), consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(sdk.FlutterBat(), nil, consts.FilePermissions); err != nil {
		t.Fatalf("write flutter.bat: %v", err)
	}
	return root
}

// Prune pretends to remove the unused SDKs.
func (s *Store) Prune(_ context.Context, keep domain.FlutterVersion) ([]string, error) {
	s.PrunedKeep = keep
	s.PruneCalls++
	return s.StaleSDKs, s.PruneErr
}

// Prune pretends to remove the unused SDKs.
func (p *Provider) Prune(_ context.Context, keep domain.FlutterVersion) ([]string, error) {
	p.PrunedKeep = keep
	p.PruneCalls++
	return p.StaleSDKs, p.PruneErr
}

// Installed reports the fake cached SDKs.
func (s *Store) Installed(context.Context) ([]domain.SDKEntry, error) {
	return s.SDKEntries, s.InstalledErr
}

// Installed reports the fake cached SDKs.
func (p *Provider) Installed(context.Context) ([]domain.SDKEntry, error) {
	return p.SDKEntries, p.InstalledErr
}
