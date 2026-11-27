package mirror

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
)

// projectsRoot prepares a factory whose mirror root is a temporary directory.
func projectsRoot(t *testing.T) (string, *factory) {
	t.Helper()
	root := t.TempDir()
	f := &factory{cfg: staticConfig{consts.ConfigKeyWindowsMirrorRoot: root}}
	projects := filepath.Join(root, consts.ProjectsDirectoryName)
	if err := os.MkdirAll(projects, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	return projects, f
}

// addMirror creates a project mirror directory, optionally with a used marker.
func addMirror(t *testing.T, projects, name string, used time.Time) string {
	t.Helper()
	meta := filepath.Join(projects, name, consts.MetaDirectoryName)
	if err := os.MkdirAll(meta, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	marker := filepath.Join(meta, consts.UsedMarkerFileName)
	if err := os.WriteFile(marker, []byte(used.UTC().Format(time.RFC3339)), consts.FilePermissions); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	if err := os.Chtimes(marker, used, used); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	return filepath.Join(projects, name)
}

func TestRemoveAllDeletesEveryMirror(t *testing.T) {
	projects, f := projectsRoot(t)
	addMirror(t, projects, "one", time.Now())
	addMirror(t, projects, "two", time.Now())

	removed, err := f.RemoveAll(context.Background())
	if err != nil {
		t.Fatalf("RemoveAll() error = %v", err)
	}
	if len(removed) != 2 {
		t.Fatalf("removed = %v, want both", removed)
	}
	entries, err := os.ReadDir(projects)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("%d mirrors survived", len(entries))
	}
}

func TestRemoveAllWithoutAMirrorRoot(t *testing.T) {
	root := t.TempDir()
	f := &factory{cfg: staticConfig{consts.ConfigKeyWindowsMirrorRoot: root}}

	removed, err := f.RemoveAll(context.Background())
	if err != nil {
		t.Fatalf("RemoveAll() error = %v", err)
	}
	if len(removed) != 0 {
		t.Fatalf("removed = %v, want nothing", removed)
	}
}

func TestPruneDropsOnlyStaleMirrors(t *testing.T) {
	projects, f := projectsRoot(t)
	old := addMirror(t, projects, "old", time.Now().Add(-30*24*time.Hour))
	fresh := addMirror(t, projects, "fresh", time.Now())
	current := addMirror(t, projects, "current", time.Now().Add(-30*24*time.Hour))

	removed, err := f.Prune(context.Background(), 14*24*time.Hour, current)
	if err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	if len(removed) != 1 || removed[0] != old {
		t.Fatalf("removed = %v, want only the stale mirror", removed)
	}
	for _, path := range []string{fresh, current} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s was removed: %v", path, err)
		}
	}
}

func TestPruneTreatsAMirrorWithoutAMarkerAsStale(t *testing.T) {
	projects, f := projectsRoot(t)
	path := filepath.Join(projects, "legacy")
	meta := filepath.Join(path, consts.MetaDirectoryName)
	if err := os.MkdirAll(meta, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	old := time.Now().Add(-30 * 24 * time.Hour)
	if err := os.Chtimes(meta, old, old); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	removed, err := f.Prune(context.Background(), time.Hour, "")
	if err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	if len(removed) != 1 || removed[0] != path {
		t.Fatalf("removed = %v, want the markerless mirror", removed)
	}
}

func TestTouchWritesTheUsedMarker(t *testing.T) {
	m := newMirror(t, consts.TargetWindows, t.TempDir(), nil)
	if err := m.Touch(); err != nil {
		t.Fatalf("Touch() error = %v", err)
	}
	marker := filepath.Join(m.metaDir(), consts.UsedMarkerFileName)
	data, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("read marker: %v", err)
	}
	used, err := time.Parse(time.RFC3339, string(data))
	if err != nil {
		t.Fatalf("parse marker %q: %v", data, err)
	}
	if time.Since(used) > time.Minute {
		t.Errorf("marker time = %v, want now", used)
	}
}

func TestMirrorsListsNewestUseFirst(t *testing.T) {
	projects, f := projectsRoot(t)
	addMirror(t, projects, "old", time.Now().Add(-48*time.Hour))
	newest := addMirror(t, projects, "newest", time.Now())
	addMirror(t, projects, "middle", time.Now().Add(-24*time.Hour))

	mirrors, err := f.Mirrors(context.Background())
	if err != nil {
		t.Fatalf("Mirrors() error = %v", err)
	}
	if len(mirrors) != 3 {
		t.Fatalf("mirrors = %v, want 3", mirrors)
	}
	if mirrors[0].Path != newest {
		t.Errorf("first = %s, want the most recently used mirror", mirrors[0].Path)
	}
	if !mirrors[0].HasUsed || time.Since(mirrors[0].Used) > time.Minute {
		t.Errorf("used = %v (has %v), want now", mirrors[0].Used, mirrors[0].HasUsed)
	}
}

func TestMirrorsTrustsTheMarkerContent(t *testing.T) {
	projects, f := projectsRoot(t)
	path := filepath.Join(projects, "copied")
	meta := filepath.Join(path, consts.MetaDirectoryName)
	if err := os.MkdirAll(meta, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	used := time.Now().Add(-40 * 24 * time.Hour)
	if err := os.WriteFile(filepath.Join(meta, consts.UsedMarkerFileName),
		[]byte(used.UTC().Format(time.RFC3339)), consts.FilePermissions); err != nil {
		t.Fatalf("write marker: %v", err)
	}

	mirrors, err := f.Mirrors(context.Background())
	if err != nil {
		t.Fatalf("Mirrors() error = %v", err)
	}
	if len(mirrors) != 1 || !mirrors[0].HasUsed {
		t.Fatalf("mirrors = %v", mirrors)
	}
	if mirrors[0].Used.Sub(used).Abs() > time.Second {
		t.Errorf("used = %v, want the marker content %v (not the file mtime)", mirrors[0].Used, used)
	}
	if removed, err := f.Prune(context.Background(), 14*24*time.Hour, ""); err != nil || len(removed) != 1 {
		t.Fatalf("Prune() = %v, %v; want the copied mirror pruned", removed, err)
	}
}
