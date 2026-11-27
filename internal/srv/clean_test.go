package srv

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/srv/test"
)

func TestCleanRemovesProjectMirror(t *testing.T) {
	m := &test.Mirror{Dir: "/mirror/project"}
	cleaner := NewCleaner(&test.Factory{Mirror: m, RootDir: "/mirror"})

	removed, err := cleaner.Clean(context.Background(), false)
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}
	if !m.Removed {
		t.Error("the mirror was not removed")
	}
	if len(removed) != 1 || removed[0] != m.Path() {
		t.Fatalf("removed = %v, want only the mirror", removed)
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

	removed, err := cleaner.Clean(context.Background(), true)
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}
	if len(removed) != 2 || removed[1] != sdkDir {
		t.Fatalf("removed = %v, want the mirror and %s", removed, sdkDir)
	}
	if _, err := os.Stat(sdkDir); !os.IsNotExist(err) {
		t.Errorf("the SDK cache survived: %v", err)
	}
}

func TestCleanFailsOutsideAProject(t *testing.T) {
	cleaner := NewCleaner(&test.Factory{ProjectErr: test.ErrInjected})

	removed, err := cleaner.Clean(context.Background(), false)
	if err == nil {
		t.Fatal("Clean() succeeded outside a project")
	}
	if len(removed) != 0 {
		t.Errorf("removed = %v, want nothing", removed)
	}
}

func TestCleanFailsWhenTheMirrorCannotBeRemoved(t *testing.T) {
	m := &test.Mirror{Dir: "/mirror/project", RemoveErr: test.ErrInjected}
	cleaner := NewCleaner(&test.Factory{Mirror: m, RootDir: "/mirror"})

	if _, err := cleaner.Clean(context.Background(), false); err == nil {
		t.Fatal("Clean() swallowed a removal failure")
	}
}

func TestCleanReportsMirrorRemovedWhenRootFails(t *testing.T) {
	m := &test.Mirror{Dir: "/mirror/project"}
	cleaner := NewCleaner(&test.Factory{Mirror: m, RootErr: test.ErrInjected})

	removed, err := cleaner.Clean(context.Background(), true)
	if err == nil {
		t.Fatal("Clean() ignored the unresolved mirror root")
	}
	if len(removed) != 1 || removed[0] != m.Path() {
		t.Fatalf("removed = %v, want the mirror that was already deleted", removed)
	}
}
