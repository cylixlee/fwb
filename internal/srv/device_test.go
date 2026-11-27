package srv

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/srv/test"
)

// deviceFixture wires DeviceHooks over the test ports.
type deviceFixture struct {
	host    *test.Host
	flutter *test.Flutter
	mirror  *test.Mirror
	factory *test.Factory
	devices *test.Devices
	android *test.Toolchain
	hooks   *DeviceHooks
}

func newDeviceFixture() *deviceFixture {
	f := &deviceFixture{
		host:    test.NewHost(),
		flutter: &test.Flutter{},
		mirror:  &test.Mirror{Dir: "/mirror/project"},
		devices: &test.Devices{File: "/config/flutter/custom_devices.json"},
		android: &test.Toolchain{},
	}
	f.factory = &test.Factory{Mirror: f.mirror}
	f.hooks = NewDeviceHooks(test.NewConfig(), f.host, f.flutter, f.factory, f.devices, f.android)
	return f
}

// windowsNaming is the localized name the interface layer passes in.
func windowsNaming() []domain.DeviceNaming {
	return []domain.DeviceNaming{{
		Target: consts.TargetWindows, Label: "Windows desktop", SDKName: "Windows desktop",
	}}
}

func TestPingChecksBothSides(t *testing.T) {
	ctx := context.Background()

	if err := newDeviceFixture().hooks.Ping(ctx, consts.TargetWindows); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}

	f := newDeviceFixture()
	f.host.AvailableErr = test.ErrInjected
	if err := f.hooks.Ping(ctx, consts.TargetWindows); err == nil {
		t.Error("Ping() succeeded without PowerShell")
	}

	f = newDeviceFixture()
	f.flutter.AvailableErr = test.ErrInjected
	if err := f.hooks.Ping(ctx, consts.TargetWindows); err == nil {
		t.Error("Ping() succeeded without a WSL Flutter SDK")
	}
}

func TestPingRejectsUnknownTarget(t *testing.T) {
	err := newDeviceFixture().hooks.Ping(context.Background(), "symbian")
	if got := test.CodeOf(t, err); got != consts.ErrorCodeTargetUnsupported {
		t.Fatalf("code = %s, want %s", got, consts.ErrorCodeTargetUnsupported)
	}
}

func TestInstallStagesBundle(t *testing.T) {
	f := newDeviceFixture()
	bundle := "/wsl/project/build/flutter_assets"

	if err := f.hooks.Install(context.Background(), consts.TargetWindows, bundle); err != nil {
		t.Fatalf("Install() error = %v", err)
	}
	if f.mirror.Staged != bundle {
		t.Errorf("staged %q, want %q", f.mirror.Staged, bundle)
	}

	f.mirror.StageErr = test.ErrInjected
	if err := f.hooks.Install(context.Background(), consts.TargetWindows, bundle); err == nil {
		t.Error("Install() swallowed a staging failure")
	}
}
func TestUninstallStopsRecordingAndIgnoresBrokenProject(t *testing.T) {
	f := newDeviceFixture()
	f.mirror.PID = 4242
	f.mirror.Session = true

	if err := f.hooks.Uninstall(context.Background(), consts.TargetWindows); err != nil {
		t.Fatalf("Uninstall() error = %v", err)
	}
	if len(f.host.Stopped) != 1 || f.host.Stopped[0] != 4242 {
		t.Fatalf("stopped = %v, want [4242]", f.host.Stopped)
	}

	f = newDeviceFixture()
	f.factory.CurrentErr = test.ErrInjected
	if err := f.hooks.Uninstall(context.Background(), consts.TargetWindows); err != nil {
		t.Errorf("Uninstall() failed outside a project: %v", err)
	}
}

func TestRegisterWritesOneDevicePerTarget(t *testing.T) {
	f := newDeviceFixture()

	reg, err := f.hooks.Register(context.Background(), windowsNaming())
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if reg.Path != f.devices.File || !reg.Enabled {
		t.Fatalf("Register() = %+v", reg)
	}
	if len(reg.Written) != 1 || reg.Written[0] != consts.TargetWindows {
		t.Fatalf("written = %v, want [windows]", reg.Written)
	}
	if len(f.devices.Specs) != 1 {
		t.Fatalf("installed %d specs, want 1", len(f.devices.Specs))
	}
	spec := f.devices.Specs[0]
	if spec.ID() != "windows" || spec.Platform != consts.DevicePlatformLinuxX64 {
		t.Errorf("spec = %+v", spec)
	}
	if !filepath.IsAbs(spec.Exe) {
		t.Errorf("exe = %q, want an absolute path", spec.Exe)
	}
	if f.flutter.Configured != 1 {
		t.Errorf("custom devices configured %d times, want 1", f.flutter.Configured)
	}
}

func TestRegisterPrunesDevicesLeftByOlderReleases(t *testing.T) {
	f := newDeviceFixture()
	exe := test.CurrentExe(t)
	f.devices.Entries = []domain.DeviceEntry{
		{ID: "fwb", Exe: exe},
		{ID: "pi", Exe: "/usr/bin/other"},
	}
	// The installed spec carries the same executable as the stale entry.
	_, err := f.hooks.Register(context.Background(), windowsNaming())
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if len(f.devices.Specs) != 1 || f.devices.Specs[0].Exe != exe {
		t.Fatalf("spec exe = %q, want %q", f.devices.Specs[0].Exe, exe)
	}
	if len(f.devices.RemovedIDs) != 1 || f.devices.RemovedIDs[0] != "fwb" {
		t.Fatalf("removed = %v, want [fwb]", f.devices.RemovedIDs)
	}
}

func TestRegisterReportsUnenabledCustomDevices(t *testing.T) {
	f := newDeviceFixture()
	f.flutter.ConfigureErr = test.ErrInjected

	reg, err := f.hooks.Register(context.Background(), windowsNaming())
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if reg.Enabled {
		t.Error("Register() claimed custom devices were enabled")
	}
}

func TestRegisterFailsWhenTheRepositoryRejects(t *testing.T) {
	f := newDeviceFixture()
	f.devices.InstallErr = test.ErrInjected

	if _, err := f.hooks.Register(context.Background(), windowsNaming()); err == nil {
		t.Fatal("Register() succeeded, want error")
	}
}

func TestUnregisterRemovesEveryTarget(t *testing.T) {
	f := newDeviceFixture()

	path, removed, err := f.hooks.Unregister()
	if err != nil {
		t.Fatalf("Unregister() error = %v", err)
	}
	if path != f.devices.File {
		t.Errorf("path = %q, want %q", path, f.devices.File)
	}
	if len(removed) != len(consts.SupportedTargets) || removed[0] != consts.TargetWindows {
		t.Fatalf("removed = %v", removed)
	}
	if len(f.devices.RemovedIDs) != len(consts.SupportedTargets) {
		t.Fatalf("removed %v from the repository", f.devices.RemovedIDs)
	}

	f.devices.RemoveErr = test.ErrInjected
	if _, _, err := f.hooks.Unregister(); err == nil {
		t.Error("Unregister() swallowed a repository failure")
	}
}
