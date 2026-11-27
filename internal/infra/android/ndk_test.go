package android

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
)

// writeGradle lays out android/app/<name> inside a temporary project.
func writeGradle(t *testing.T, name, body string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, consts.AndroidDirectory, consts.AndroidAppDirectory)
	if err := os.MkdirAll(dir, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), consts.FilePermissions); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return root
}

func TestPinnedNDKReadsTheKotlinDSL(t *testing.T) {
	root := writeGradle(t, consts.AndroidGradleKtsFileName, "android {\n    ndkVersion = \"30.0.16248370\"\n}\n")

	got, ok := PinnedNDK(root)
	if !ok || got != "30.0.16248370" {
		t.Fatalf("PinnedNDK() = %q, %v", got, ok)
	}
}

func TestPinnedNDKReadsTheGroovyDSL(t *testing.T) {
	root := writeGradle(t, consts.AndroidGradleFileName, "android {\n    ndkVersion '28.2.13676358'\n}\n")

	got, ok := PinnedNDK(root)
	if !ok || got != "28.2.13676358" {
		t.Fatalf("PinnedNDK() = %q, %v", got, ok)
	}
}

func TestPinnedNDKIgnoresTheFlutterDefault(t *testing.T) {
	root := writeGradle(t, consts.AndroidGradleKtsFileName, "android {\n    ndkVersion = flutter.ndkVersion\n}\n")

	if got, ok := PinnedNDK(root); ok {
		t.Fatalf("PinnedNDK() = %q, want no literal pin", got)
	}
}

func TestPinnedNDKWithoutAGradleFile(t *testing.T) {
	if got, ok := PinnedNDK(t.TempDir()); ok {
		t.Fatalf("PinnedNDK() = %q, want nothing", got)
	}
}
