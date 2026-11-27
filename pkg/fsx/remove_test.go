package fsx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveTreeRemovesEverything(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nested, "f.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	if err := RemoveTree(root); err != nil {
		t.Fatalf("RemoveTree() error = %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("path survived: %v", err)
	}
}

func TestRemoveTreeIgnoresMissingPaths(t *testing.T) {
	if err := RemoveTree(filepath.Join(t.TempDir(), "absent")); err != nil {
		t.Fatalf("RemoveTree() error = %v", err)
	}
}
