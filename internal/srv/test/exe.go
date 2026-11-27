package test

import (
	"os"
	"path/filepath"
	"testing"
)

// CurrentExe is the executable the code under test registers, resolved the same
// way the application resolves it.
func CurrentExe(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return exe
}
