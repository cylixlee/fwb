package mirror

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

func TestStateFileIsPerTarget(t *testing.T) {
	project := t.TempDir()
	windows := newMirror(t, consts.TargetWindows, project, nil)
	android := newMirror(t, consts.TargetAndroid, project, nil)

	if windows.stateFile() == android.stateFile() {
		t.Fatalf("both targets share %s", windows.stateFile())
	}
	if !strings.Contains(filepath.Base(windows.stateFile()), string(consts.TargetWindows)) {
		t.Errorf("windows state file = %s", windows.stateFile())
	}
	if !strings.Contains(filepath.Base(android.stateFile()), string(consts.TargetAndroid)) {
		t.Errorf("android state file = %s", android.stateFile())
	}
}

func TestStateRoundTrip(t *testing.T) {
	m := newMirror(t, consts.TargetAndroid, t.TempDir(), nil)

	st, err := m.LoadState()
	if err != nil {
		t.Fatalf("LoadState() error = %v", err)
	}
	if st != (domain.BuildState{}) {
		t.Fatalf("fresh mirror has state %+v", st)
	}

	want := domain.BuildState{
		Fingerprint:    "fp-1",
		EngineRevision: "engine-1",
		BuildDir:       "/mirror/build/app/outputs/flutter-apk",
		Artifact:       "/mirror/build/app/outputs/flutter-apk/app-debug.apk",
	}
	if err := m.SaveState(want); err != nil {
		t.Fatalf("SaveState() error = %v", err)
	}
	got, err := m.LoadState()
	if err != nil {
		t.Fatalf("LoadState() error = %v", err)
	}
	if got.Fingerprint != want.Fingerprint || got.EngineRevision != want.EngineRevision ||
		got.BuildDir != want.BuildDir || got.Artifact != want.Artifact {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
}
