package infra

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// sdkCache prepares an SDK cache under a temporary mirror root and returns the
// store plus the cache directory.
func sdkCache(t *testing.T) (*sdkStore, string) {
	t.Helper()
	root := t.TempDir()
	cfg := newTestConfig(t, consts.ConfigKeyWindowsMirrorRoot, root)
	store := NewSDKStore(cfg, nil).(*sdkStore)
	dir := filepath.Join(root, consts.SDKDirectoryName)
	if err := os.MkdirAll(dir, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	return store, dir
}

func TestPruneKeepsTheSDKInUse(t *testing.T) {
	store, dir := sdkCache(t)
	keep := domain.FlutterVersion{Framework: "3.47.9", Channel: "stable"}
	current := filepath.Join(dir, "3.47.9-stable")
	stale := []string{
		filepath.Join(dir, "3.35.0-stable"),
		filepath.Join(dir, "3.47.9-beta"),
	}
	for _, path := range append([]string{current}, stale...) {
		if err := os.MkdirAll(path, consts.DirectoryPermissions); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	downloads := filepath.Join(dir, consts.SDKDownloadsDirectory)
	if err := os.MkdirAll(downloads, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	removed, err := store.Prune(context.Background(), keep)
	if err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	if len(removed) != len(stale) {
		t.Fatalf("removed = %v, want the stale SDKs", removed)
	}
	for _, path := range append([]string{current, downloads}, stale...) {
		_, statErr := os.Stat(path)
		shouldExist := path == current || path == downloads
		if shouldExist && statErr != nil {
			t.Errorf("%s was removed: %v", path, statErr)
		}
		if !shouldExist && !os.IsNotExist(statErr) {
			t.Errorf("%s survived: %v", path, statErr)
		}
	}
}

func TestPruneWithoutAnSDKCache(t *testing.T) {
	store, dir := sdkCache(t)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("remove: %v", err)
	}

	removed, err := store.Prune(context.Background(), domain.FlutterVersion{Framework: "3.47.9"})
	if err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	if len(removed) != 0 {
		t.Fatalf("removed = %v, want nothing", removed)
	}
}

// testConfig is a domain.ConfigStore holding a few settings.
type testConfig map[string]string

func newTestConfig(t *testing.T, kv ...string) testConfig {
	t.Helper()
	cfg := testConfig{}
	for i := 0; i+1 < len(kv); i += 2 {
		cfg[kv[i]] = kv[i+1]
	}
	return cfg
}

func (c testConfig) Get(key string) string { return c[key] }
func (c testConfig) Set(key, value string) error {
	c[key] = value
	return nil
}
func (c testConfig) Unset(key string) error { delete(c, key); return nil }
func (c testConfig) All() map[string]string { return c }
func (c testConfig) Keys() []string         { return nil }
func (c testConfig) Source(string) string   { return consts.ConfigSourceUnset }
func (c testConfig) Path() string           { return "" }

func TestInstalledListsCachedSDKs(t *testing.T) {
	store, dir := sdkCache(t)
	for _, name := range []string{"3.47.9-stable", "3.35.0-beta", consts.SDKDownloadsDirectory, ".trash"} {
		if err := os.MkdirAll(filepath.Join(dir, name), consts.DirectoryPermissions); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}

	sdks, err := store.Installed(context.Background())
	if err != nil {
		t.Fatalf("Installed() error = %v", err)
	}
	if len(sdks) != 2 {
		t.Fatalf("sdks = %v, want the two version directories", sdks)
	}
	if sdks[0].Name != "3.47.9-stable" || sdks[0].Version.Framework != "3.47.9" || sdks[0].Version.Channel != "stable" {
		t.Errorf("first = %+v", sdks[0])
	}
	if sdks[1].Version.Channel != "beta" {
		t.Errorf("second = %+v", sdks[1])
	}
}

func TestInstalledWithoutAnSDKCache(t *testing.T) {
	store, dir := sdkCache(t)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("remove: %v", err)
	}

	sdks, err := store.Installed(context.Background())
	if err != nil {
		t.Fatalf("Installed() error = %v", err)
	}
	if len(sdks) != 0 {
		t.Fatalf("sdks = %v, want none", sdks)
	}
}
