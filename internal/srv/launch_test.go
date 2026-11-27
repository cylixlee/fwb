package srv

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/srv/test"
)

var (
	launchVersion = domain.FlutterVersion{Framework: "3.35.0", Channel: "stable", EngineRevision: "engine-1"}
	launchExe     = filepath.Join("/mirror", "project", "build", "windows", "x64", "runner", "Debug", "app.exe")
	launchDir     = filepath.Dir(launchExe)
)

// launchFixture wires a Launcher over the test ports.
type launchFixture struct {
	cfg      *test.Config
	host     *test.Host
	flutter  *test.Flutter
	mirror   *test.Mirror
	factory  *test.Factory
	sdks     *test.Provider
	android  *test.Toolchain
	rep      *test.Reporter
	launcher *Launcher
}

func newLaunchFixture(m *test.Mirror, kv ...string) *launchFixture {
	f := &launchFixture{
		cfg:     test.NewConfig(kv...),
		host:    test.NewHost(),
		flutter: &test.Flutter{Current: launchVersion},
		mirror:  m,
		sdks: &test.Provider{SDK: &domain.WindowsSDK{
			Version: launchVersion, Root: "/sdk", FlutterRoot: "/sdk/flutter",
		}},
		rep:     &test.Reporter{},
		android: &test.Toolchain{},
	}
	f.factory = &test.Factory{Mirror: m, RootDir: "/mirror"}
	f.launcher = NewLauncher(f.cfg, f.host, f.flutter, f.factory, f.sdks, f.android)
	return f
}

func (f *launchFixture) launch(options string) error {
	return f.launcher.Launch(context.Background(), consts.TargetWindows, options, io.Discard, f.rep)
}

// currentMirror builds a mirror whose state matches the current fingerprint, so
// only the field a test mutates can force a rebuild.
func currentMirror() *test.Mirror {
	return &test.Mirror{
		Dir:    "/mirror/project",
		Digest: "fp-1",
		State: domain.BuildState{
			Fingerprint:    "fp-1",
			EngineRevision: launchVersion.EngineRevision,
			Artifact:       launchExe,
		},
		Locations: []test.Location{{Dir: launchDir, Exe: launchExe}},
	}
}

func TestLaunchSkipsBuildWhenStateIsCurrent(t *testing.T) {
	f := newLaunchFixture(currentMirror())

	if err := f.launch(""); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	if f.mirror.Syncs != 0 || len(f.host.Builds) != 0 {
		t.Errorf("synced %d, built %d, want no build", f.mirror.Syncs, len(f.host.Builds))
	}
	if f.mirror.Merges != 1 || f.mirror.Clears != 1 {
		t.Errorf("merged %d, cleared %d sessions, want 1 of each", f.mirror.Merges, f.mirror.Clears)
	}
	if len(f.host.Runs) != 1 || f.host.Runs[0].Exe != launchExe {
		t.Fatalf("runs = %+v, want one run of %s", f.host.Runs, launchExe)
	}
	if !f.rep.Has(consts.EventLaunchStarting) || f.rep.Has(consts.EventLaunchPreparingBuild) {
		t.Errorf("events = %v", f.rep.Events)
	}
}

func TestLaunchBuildsWhenNativeInputsChanged(t *testing.T) {
	m := currentMirror()
	m.State.Fingerprint = "fp-0"
	f := newLaunchFixture(m)

	if err := f.launch(""); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	if f.mirror.Syncs != 1 || len(f.host.Builds) != 1 {
		t.Fatalf("synced %d, built %d, want 1 of each", f.mirror.Syncs, len(f.host.Builds))
	}
	if got := f.host.Builds[0].Mirror; got != "/mirror/project" {
		t.Errorf("build mirror = %q", got)
	}
	if got := f.host.Builds[0].Env[consts.EnvPubCache]; got != test.Drive+"/mirror/pub-cache" {
		t.Errorf("PUB_CACHE = %q", got)
	}
	if len(f.mirror.Saved) != 1 || f.mirror.Saved[0].Fingerprint != "fp-1" {
		t.Fatalf("saved = %+v, want fingerprint fp-1", f.mirror.Saved)
	}
	if !f.rep.Has(consts.EventLaunchPreparingBuild) {
		t.Errorf("events = %v, want %s", f.rep.Events, consts.EventLaunchPreparingBuild)
	}
}

func TestLaunchBuildsWhenBuildOutputIsGone(t *testing.T) {
	m := currentMirror()
	m.Locations = []test.Location{{Err: test.ErrInjected}, {Dir: launchDir, Exe: launchExe}}
	f := newLaunchFixture(m)

	if err := f.launch(""); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	if len(f.host.Builds) != 1 {
		t.Fatalf("built %d times, want 1", len(f.host.Builds))
	}
}

func TestLaunchUsesPubCacheOverride(t *testing.T) {
	for _, tc := range []struct{ value, expect string }{
		{"/opt/pub", test.Drive + "/opt/pub"},
		{`D:\pub`, `D:\pub`},
	} {
		m := currentMirror()
		m.State.Fingerprint = "fp-0"
		f := newLaunchFixture(m, consts.ConfigKeyWindowsPubCache, tc.value)
		if err := f.launch(""); err != nil {
			t.Fatalf("Launch() error = %v", err)
		}
		if got := f.host.Builds[0].Env[consts.EnvPubCache]; got != tc.expect {
			t.Errorf("PUB_CACHE for %q = %q, want %q", tc.value, got, tc.expect)
		}
	}
}

func TestLaunchPassesEngineSwitchesToRun(t *testing.T) {
	f := newLaunchFixture(currentMirror())

	if err := f.launch("--enable-software-rendering --dart-flags=--foo"); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	got := f.host.Runs[0].Switches
	if len(got) != 2 || got[0] != "enable-software-rendering" || got[1] != "dart-flags=--foo" {
		t.Fatalf("switches = %q", got)
	}
	if f.host.Runs[0].SessionFile != f.mirror.SessionFile() {
		t.Errorf("session file = %q", f.host.Runs[0].SessionFile)
	}
}

func TestLaunchPropagatesFailures(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*launchFixture)
		code  consts.ErrorCode
	}{
		{"flutter version", func(f *launchFixture) { f.flutter.VersionErr = test.ErrInjected }, ""},
		{"sdk", func(f *launchFixture) { f.sdks.Err = test.ErrInjected }, ""},
		{"fingerprint", func(f *launchFixture) { f.mirror.FingerprintErr = test.ErrInjected }, ""},
		{"merge", func(f *launchFixture) { f.mirror.MergeErr = test.ErrInjected }, ""},
		{"locate", func(f *launchFixture) {
			f.mirror.Locations = []test.Location{{Err: test.ErrInjected}}
		}, ""},
		{"build", func(f *launchFixture) {
			f.mirror.State.Fingerprint = "fp-0"
			f.host.BuildErr = test.ErrInjected
		}, consts.ErrorCodeBuildFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLaunchFixture(currentMirror())
			tc.setup(f)

			err := f.launch("")
			if !errors.Is(err, test.ErrInjected) {
				t.Fatalf("Launch() error = %v, want the injected failure", err)
			}
			if tc.code != "" {
				if got := test.CodeOf(t, err); got != tc.code {
					t.Errorf("code = %s, want %s", got, tc.code)
				}
			}
			if len(f.host.Runs) != 0 {
				t.Errorf("app started despite the failure")
			}
			if len(f.mirror.Saved) != 0 {
				t.Errorf("build state saved after a failure")
			}
		})
	}
}
