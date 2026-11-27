package srv

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/srv/test"
)

func TestCleanRemovesProjectMirror(t *testing.T) {
	m := &test.Mirror{Dir: "/mirror/project"}
	cleaner := NewCleaner(&test.Factory{Mirror: m, RootDir: "/mirror"})

	report, err := cleaner.Clean(context.Background(), CleanOptions{})
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}
	if !m.Removed {
		t.Error("the mirror was not removed")
	}
	if len(report.Mirrors) != 1 || report.Mirrors[0] != m.Path() {
		t.Fatalf("removed = %v, want only the mirror", report.Mirrors)
	}
	if report.SDK != "" {
		t.Errorf("SDK = %q, want none", report.SDK)
	}
}

func TestCleanRemovesSDKCache(t *testing.T) {
	root := t.TempDir()
	sdkDir := filepath.Join(root, consts.SDKDirectoryName)
	if err := os.MkdirAll(sdkDir, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	m := &test.Mirror{Dir: "/mirror/project"}
	cleaner := NewCleaner(&test.Factory{Mirror: m, RootDir: root})

	report, err := cleaner.Clean(context.Background(), CleanOptions{WithSDK: true})
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}
	if report.SDK != sdkDir {
		t.Fatalf("SDK = %q, want %q", report.SDK, sdkDir)
	}
	if _, err := os.Stat(sdkDir); !os.IsNotExist(err) {
		t.Errorf("the SDK cache survived: %v", err)
	}
}

func TestCleanAllRemovesEveryMirror(t *testing.T) {
	f := &test.Factory{AllRemoved: []string{"/mirror/a", "/mirror/b"}}
	// No project in the working directory: --all must not need one.
	cleaner := NewCleaner(f)

	report, err := cleaner.Clean(context.Background(), CleanOptions{All: true})
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}
	if len(report.Mirrors) != 2 {
		t.Fatalf("removed = %v, want both mirrors", report.Mirrors)
	}
	if f.Mirror != nil {
		t.Errorf("--all touched the current project")
	}
}

func TestCleanFailsOutsideAProject(t *testing.T) {
	cleaner := NewCleaner(&test.Factory{ProjectErr: test.ErrInjected})

	report, err := cleaner.Clean(context.Background(), CleanOptions{})
	if err == nil {
		t.Fatal("Clean() succeeded outside a project")
	}
	if len(report.Mirrors) != 0 {
		t.Errorf("removed = %v, want nothing", report.Mirrors)
	}
}

func TestCleanFailsWhenTheMirrorCannotBeRemoved(t *testing.T) {
	m := &test.Mirror{Dir: "/mirror/project", RemoveErr: test.ErrInjected}
	cleaner := NewCleaner(&test.Factory{Mirror: m, RootDir: "/mirror"})

	if _, err := cleaner.Clean(context.Background(), CleanOptions{}); err == nil {
		t.Fatal("Clean() swallowed a removal failure")
	}
}

func TestCleanReportsMirrorRemovedWhenRootFails(t *testing.T) {
	m := &test.Mirror{Dir: "/mirror/project"}
	cleaner := NewCleaner(&test.Factory{Mirror: m, RootDir: "/mirror", RootErr: test.ErrInjected})

	report, err := cleaner.Clean(context.Background(), CleanOptions{WithSDK: true})
	if err == nil {
		t.Fatal("Clean() ignored the unresolved mirror root")
	}
	if len(report.Mirrors) != 1 || report.Mirrors[0] != m.Path() {
		t.Fatalf("removed = %v, want the mirror that was already deleted", report.Mirrors)
	}
}

func TestMirrorKeepFollowsTheSetting(t *testing.T) {
	cfg := test.NewConfig()
	if got := mirrorKeep(cfg); got != consts.DefaultMirrorKeepDays*consts.HoursPerDay*time.Hour {
		t.Fatalf("keep = %v, want the default", got)
	}

	if err := cfg.Set(consts.ConfigKeyMirrorKeepDays, "3"); err != nil {
		t.Fatalf("set: %v", err)
	}
	if got := mirrorKeep(cfg); got != 3*consts.HoursPerDay*time.Hour {
		t.Fatalf("keep = %v, want 3 days", got)
	}

	if err := cfg.Set(consts.ConfigKeyMirrorKeepDays, "0"); err != nil {
		t.Fatalf("set: %v", err)
	}
	if got := mirrorKeep(cfg); got != 0 {
		t.Fatalf("keep = %v, want the cleanup disabled", got)
	}
}

func TestPruneStaleSkipsDisabledAndEmptyResults(t *testing.T) {
	cfg := test.NewConfig()
	f := &test.Factory{}
	rep := &test.Reporter{}

	pruneStale(context.Background(), cfg, f, "/mirror/current", rep)
	if f.PruneCalls != 1 || f.PrunedExcept != "/mirror/current" {
		t.Fatalf("pruned %d times, except = %q", f.PruneCalls, f.PrunedExcept)
	}
	if rep.Has(consts.EventMirrorPruned) {
		t.Errorf("events = %v, want none for an empty result", rep.Events)
	}

	f.StaleRemoved = []string{"/mirror/old"}
	pruneStale(context.Background(), cfg, f, "/mirror/current", rep)
	if !rep.Has(consts.EventMirrorPruned) {
		t.Errorf("events = %v, want the prune event", rep.Events)
	}

	if err := cfg.Set(consts.ConfigKeyMirrorKeepDays, "0"); err != nil {
		t.Fatalf("set: %v", err)
	}
	calls := f.PruneCalls
	pruneStale(context.Background(), cfg, f, "/mirror/current", rep)
	if f.PruneCalls != calls {
		t.Errorf("prune ran with the cleanup disabled")
	}
}
