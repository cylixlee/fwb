package mirror

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
)

// writeAPK creates an apk inside the android build output directory.
func writeAPK(t *testing.T, m *projectMirror, name string) string {
	t.Helper()
	dir := filepath.Join(m.Path(), consts.BuildDirectory, consts.FlutterAppBuildDirectory,
		consts.FlutterOutputsDirectory, consts.FlutterAPKDirectory)
	if err := os.MkdirAll(dir, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("apk"), consts.FilePermissions); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestLocatePrefersTheDebugAPK(t *testing.T) {
	m := newMirror(t, consts.TargetAndroid, t.TempDir(), nil)
	writeAPK(t, m, "app-release.apk")
	want := writeAPK(t, m, consts.DebugAPKFileName)

	artifact, err := m.Locate(consts.DebugBuildMode)
	if err != nil {
		t.Fatalf("Locate() error = %v", err)
	}
	if artifact.Path != want {
		t.Fatalf("artifact = %s, want %s", artifact.Path, want)
	}
	if artifact.Dir != filepath.Dir(want) {
		t.Errorf("dir = %s", artifact.Dir)
	}
}

func TestLocateFallsBackToAnyAPK(t *testing.T) {
	m := newMirror(t, consts.TargetAndroid, t.TempDir(), nil)
	want := writeAPK(t, m, "app-arm64-v8a-debug.apk")

	artifact, err := m.Locate(consts.DebugBuildMode)
	if err != nil {
		t.Fatalf("Locate() error = %v", err)
	}
	if artifact.Path != want {
		t.Fatalf("artifact = %s, want %s", artifact.Path, want)
	}
}

func TestLocateFailsWithoutAnAPK(t *testing.T) {
	m := newMirror(t, consts.TargetAndroid, t.TempDir(), nil)

	if _, err := m.Locate(consts.DebugBuildMode); err == nil {
		t.Fatal("Locate() succeeded without a build")
	}
}

func TestLocateFindsTheWindowsRunner(t *testing.T) {
	m := newMirror(t, consts.TargetWindows, t.TempDir(), nil)
	dir := filepath.Join(m.Path(), consts.BuildDirectory, consts.WindowsDirectory, "x64", consts.RunnerDirectory, consts.DebugBuildMode)
	if err := os.MkdirAll(dir, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	exe := filepath.Join(dir, "click"+consts.ExeSuffix)
	if err := os.WriteFile(exe, []byte("exe"), consts.FilePermissions); err != nil {
		t.Fatalf("write exe: %v", err)
	}
	manifest := filepath.Join(m.Path(), consts.WindowsDirectory)
	if err := os.MkdirAll(manifest, consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(manifest, consts.CMakeListsFileName), []byte("set(binary_name \"click\")\n"), consts.FilePermissions); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	artifact, err := m.Locate(consts.DebugBuildMode)
	if err != nil {
		t.Fatalf("Locate() error = %v", err)
	}
	if artifact.Path != exe || artifact.Dir != dir {
		t.Fatalf("artifact = %+v", artifact)
	}
}
