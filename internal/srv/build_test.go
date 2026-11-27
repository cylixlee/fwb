package srv

import (
	"context"
	"io"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/srv/test"
)

// apkPath is the Android artifact an android mirror reports.
var apkPath = filepath.Join("/mirror", "project", "build", "app", "outputs", "flutter-apk", "app-debug.apk")

// androidMirror is a mirror whose recorded state matches the current inputs.
func androidMirror() *test.Mirror {
	return &test.Mirror{
		Dir:    "/mirror/project",
		Digest: "fp-1",
		State: domain.BuildState{
			Fingerprint:    "fp-1",
			EngineRevision: launchVersion.EngineRevision,
			Artifact:       apkPath,
		},
		Locations: []test.Location{{Dir: filepath.Dir(apkPath), Exe: apkPath}},
	}
}

func (f *launchFixture) build(target consts.Target) (domain.BuildArtifact, error) {
	return f.launcher.Build(context.Background(), target, io.Discard, f.rep)
}

func TestBuildUsesTheAndroidCommandLine(t *testing.T) {
	m := androidMirror()
	m.State.Fingerprint = "fp-0"
	f := newLaunchFixture(m)

	artifact, err := f.build(consts.TargetAndroid)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if !slices.Equal(f.factory.Targets, []consts.Target{consts.TargetAndroid}) {
		t.Errorf("mirror targets = %v", f.factory.Targets)
	}
	if len(f.host.Builds) != 1 {
		t.Fatalf("built %d times, want 1", len(f.host.Builds))
	}
	want := []string{"build", "apk", "--debug"}
	if !slices.Equal(f.host.Builds[0].Args, want) {
		t.Errorf("args = %q, want %q", f.host.Builds[0].Args, want)
	}
	if artifact.Path != apkPath {
		t.Errorf("artifact = %s, want %s", artifact.Path, apkPath)
	}
	if len(m.Saved) != 1 || m.Saved[0].Artifact != apkPath {
		t.Fatalf("saved = %+v, want the apk recorded", m.Saved)
	}
}

func TestBuildUsesTheWindowsCommandLine(t *testing.T) {
	m := currentMirror()
	m.State.Fingerprint = "fp-0"
	f := newLaunchFixture(m)

	if _, err := f.build(consts.TargetWindows); err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	want := []string{"build", "windows", "--debug"}
	if !slices.Equal(f.host.Builds[0].Args, want) {
		t.Errorf("args = %q, want %q", f.host.Builds[0].Args, want)
	}
}

func TestBuildSkipsWhenTheArtifactIsCurrent(t *testing.T) {
	m := androidMirror()
	f := newLaunchFixture(m)

	artifact, err := f.build(consts.TargetAndroid)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(f.host.Builds) != 0 || m.Syncs != 0 {
		t.Errorf("built %d, synced %d, want nothing", len(f.host.Builds), m.Syncs)
	}
	if artifact.Path != apkPath {
		t.Errorf("artifact = %s", artifact.Path)
	}
}

func TestBuildFailsWhenTheArtifactNeverAppears(t *testing.T) {
	m := androidMirror()
	m.Locations = []test.Location{{Err: test.ErrInjected}}
	f := newLaunchFixture(m)

	if _, err := f.build(consts.TargetAndroid); err == nil {
		t.Fatal("Build() succeeded without an artifact")
	}
	if len(m.Saved) != 0 {
		t.Errorf("state saved without an artifact: %+v", m.Saved)
	}
}

func TestBuildPrunesTheSDKsWSLNoLongerUses(t *testing.T) {
	f := newLaunchFixture(androidMirror())
	f.sdks.StaleSDKs = []string{"/sdk/3.35.0-stable"}

	if _, err := f.build(consts.TargetAndroid); err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if f.sdks.PruneCalls != 1 {
		t.Fatalf("pruned %d times, want 1", f.sdks.PruneCalls)
	}
	if f.sdks.PrunedKeep.Framework != launchVersion.Framework || f.sdks.PrunedKeep.Channel != launchVersion.Channel {
		t.Errorf("kept %+v, want %+v", f.sdks.PrunedKeep, launchVersion)
	}
	if !f.rep.Has(consts.EventSDKPruned) {
		t.Errorf("events = %v, want %s", f.rep.Events, consts.EventSDKPruned)
	}
}
