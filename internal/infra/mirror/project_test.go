package mirror

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// staticConfig is a domain.ConfigStore that only knows the settings a test sets.
type staticConfig map[string]string

func (c staticConfig) Get(key string) string { return c[key] }
func (c staticConfig) Set(key, value string) error {
	c[key] = value
	return nil
}
func (c staticConfig) Unset(key string) error { delete(c, key); return nil }
func (c staticConfig) All() map[string]string { return c }
func (c staticConfig) Keys() []string         { return nil }
func (c staticConfig) Source(string) string   { return consts.ConfigSourceUnset }
func (c staticConfig) Path() string           { return "" }

// newMirror builds a project mirror rooted in a temporary directory.
func newMirror(t *testing.T, target consts.Target, projectRoot string, cfg domain.ConfigStore) *projectMirror {
	t.Helper()
	if cfg == nil {
		cfg = staticConfig{}
	}
	return &projectMirror{
		project: domain.NewProject(projectRoot),
		root:    t.TempDir(),
		cfg:     cfg,
		target:  target,
	}
}

func TestSyncRootsFollowTheTarget(t *testing.T) {
	windows := newMirror(t, consts.TargetWindows, "/project", nil).syncRoots()
	android := newMirror(t, consts.TargetAndroid, "/project", nil).syncRoots()

	if !slices.Contains(windows, consts.WindowsDirectory) || slices.Contains(windows, consts.AndroidDirectory) {
		t.Fatalf("windows roots = %v", windows)
	}
	if !slices.Contains(android, consts.AndroidDirectory) || slices.Contains(android, consts.WindowsDirectory) {
		t.Fatalf("android roots = %v", android)
	}
	for _, root := range []string{consts.LibDirectoryName, consts.AssetsDirectoryName, consts.FontsDirectoryName, consts.ShadersDirectoryName} {
		if !slices.Contains(windows, root) || !slices.Contains(android, root) {
			t.Errorf("%s is missing from the shared roots", root)
		}
	}
}

func TestSyncRootsIncludeConfiguredExtras(t *testing.T) {
	cfg := staticConfig{consts.ConfigKeySyncExtra: " packages/shared , ios ,"}
	roots := newMirror(t, consts.TargetWindows, "/project", cfg).syncRoots()

	if !slices.Contains(roots, "packages/shared") || !slices.Contains(roots, "ios") {
		t.Fatalf("roots = %v, want the configured extras", roots)
	}
	if slices.Contains(roots, "") || slices.Contains(roots, " ") {
		t.Errorf("roots = %v, want no blank entries", roots)
	}
}

func TestSyncCopiesOnlyTheTargetSources(t *testing.T) {
	project := t.TempDir()
	for _, name := range []string{consts.PubspecFileName, consts.LibDirectoryName, consts.WindowsDirectory, consts.AndroidDirectory} {
		if err := os.MkdirAll(filepath.Join(project, name), consts.DirectoryPermissions); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(project, consts.LibDirectoryName, "main.dart"), []byte("void main() {}"), consts.FilePermissions); err != nil {
		t.Fatalf("write main.dart: %v", err)
	}

	m := newMirror(t, consts.TargetAndroid, project, nil)
	if err := m.Sync(); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}

	for _, present := range []string{consts.PubspecFileName, consts.LibDirectoryName, consts.AndroidDirectory} {
		if _, err := os.Stat(filepath.Join(m.Path(), present)); err != nil {
			t.Errorf("%s was not copied: %v", present, err)
		}
	}
	if _, err := os.Stat(filepath.Join(m.Path(), consts.WindowsDirectory)); !os.IsNotExist(err) {
		t.Errorf("the android mirror contains the windows sources: %v", err)
	}
}

func TestStageSnapshotsTheBundle(t *testing.T) {
	project := t.TempDir()
	m := newMirror(t, consts.TargetWindows, project, nil)
	bundle := t.TempDir()
	if err := os.WriteFile(filepath.Join(bundle, "AssetManifest.json"), []byte("{}"), consts.FilePermissions); err != nil {
		t.Fatalf("write bundle: %v", err)
	}

	if err := m.Stage(bundle); err != nil {
		t.Fatalf("Stage() error = %v", err)
	}
	staged := filepath.Join(m.stagingDir(), consts.FlutterAssetsDir, "AssetManifest.json")
	if _, err := os.Stat(staged); err != nil {
		t.Errorf("staged bundle is missing: %v", err)
	}

	if err := m.Stage(filepath.Join(project, "missing")); err == nil {
		t.Error("Stage() accepted a missing bundle")
	}
}
