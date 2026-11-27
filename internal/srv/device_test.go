package srv

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/srv/test"
)

// deviceFixture wires DeviceHooks over the test ports.
type deviceFixture struct {
	cfg     *test.Config
	host    *test.Host
	flutter *test.Flutter
	mirror  *test.Mirror
	factory *test.Factory
	devices *test.Devices
	hooks   *DeviceHooks
}

func newDeviceFixture(kv ...string) *deviceFixture {
	f := &deviceFixture{
		cfg:     test.NewConfig(kv...),
		host:    test.NewHost(),
		flutter: &test.Flutter{},
		mirror:  &test.Mirror{Dir: "/mirror/project"},
		devices: &test.Devices{File: "/config/flutter/custom_devices.json"},
	}
	f.factory = &test.Factory{Mirror: f.mirror}
	f.hooks = NewDeviceHooks(f.cfg, f.host, f.flutter, f.factory, f.devices)
	return f
}

func TestPingChecksBothSides(t *testing.T) {
	ctx := context.Background()

	if err := newDeviceFixture().hooks.Ping(ctx); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}

	f := newDeviceFixture()
	f.host.AvailableErr = test.ErrInjected
	if err := f.hooks.Ping(ctx); err == nil {
		t.Error("Ping() succeeded without PowerShell")
	}

	f = newDeviceFixture()
	f.flutter.AvailableErr = test.ErrInjected
	if err := f.hooks.Ping(ctx); err == nil {
		t.Error("Ping() succeeded without a WSL Flutter SDK")
	}
}

func TestInstallStagesBundle(t *testing.T) {
	f := newDeviceFixture()
	bundle := "/wsl/project/build/flutter_assets"

	if err := f.hooks.Install(context.Background(), bundle); err != nil {
		t.Fatalf("Install() error = %v", err)
	}
	if f.mirror.Staged != bundle {
		t.Errorf("staged %q, want %q", f.mirror.Staged, bundle)
	}

	f.mirror.StageErr = test.ErrInjected
	if err := f.hooks.Install(context.Background(), bundle); err == nil {
		t.Error("Install() swallowed a staging failure")
	}
}

func TestInstallFailsOutsideAProject(t *testing.T) {
	f := newDeviceFixture()
	f.factory.CurrentErr = test.ErrInjected

	if err := f.hooks.Install(context.Background(), "/bundle"); err == nil {
		t.Fatal("Install() succeeded outside a project")
	}
}

func TestUninstallStopsRecordingAndIgnoresBrokenProject(t *testing.T) {
	f := newDeviceFixture()
	f.mirror.PID = 4242
	f.mirror.Session = true

	if err := f.hooks.Uninstall(context.Background()); err != nil {
		t.Fatalf("Uninstall() error = %v", err)
	}
	if len(f.host.Stopped) != 1 || f.host.Stopped[0] != 4242 {
		t.Fatalf("stopped = %v, want [4242]", f.host.Stopped)
	}

	f = newDeviceFixture()
	f.factory.CurrentErr = test.ErrInjected
	if err := f.hooks.Uninstall(context.Background()); err != nil {
		t.Errorf("Uninstall() failed outside a project: %v", err)
	}
}

func TestRegisterWritesCustomDevice(t *testing.T) {
	f := newDeviceFixture(consts.ConfigKeyDeviceID, "custom")

	path, enabled, err := f.hooks.Register(context.Background(), "Windows desktop", "Windows desktop SDK")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if path != f.devices.File || !enabled {
		t.Fatalf("Register() = %q, %v", path, enabled)
	}
	if len(f.devices.Specs) != 1 {
		t.Fatalf("installed %d specs, want 1", len(f.devices.Specs))
	}
	spec := f.devices.Specs[0]
	if spec.ID != "custom" || spec.Platform != consts.DevicePlatformLinuxX64 {
		t.Errorf("spec = %+v", spec)
	}
	if !filepath.IsAbs(spec.Exe) {
		t.Errorf("exe = %q, want an absolute path", spec.Exe)
	}
	if f.flutter.Configured != 1 {
		t.Errorf("custom devices configured %d times, want 1", f.flutter.Configured)
	}
}

func TestRegisterReportsUnenabledCustomDevices(t *testing.T) {
	f := newDeviceFixture()
	f.flutter.ConfigureErr = test.ErrInjected

	_, enabled, err := f.hooks.Register(context.Background(), "label", "sdk")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if enabled {
		t.Error("Register() claimed custom devices were enabled")
	}
}

func TestRegisterFailsWhenTheRepositoryRejects(t *testing.T) {
	f := newDeviceFixture()
	f.devices.InstallErr = test.ErrInjected

	if _, _, err := f.hooks.Register(context.Background(), "label", "sdk"); err == nil {
		t.Fatal("Register() succeeded, want error")
	}
}

func TestUnregisterRemovesDevice(t *testing.T) {
	f := newDeviceFixture(consts.ConfigKeyDeviceID, "custom")

	path, err := f.hooks.Unregister(context.Background())
	if err != nil {
		t.Fatalf("Unregister() error = %v", err)
	}
	if path != f.devices.File || f.devices.RemovedID != "custom" {
		t.Fatalf("removed %q from %q", f.devices.RemovedID, path)
	}

	f.devices.RemoveErr = test.ErrInjected
	if _, err := f.hooks.Unregister(context.Background()); err == nil {
		t.Error("Unregister() swallowed a repository failure")
	}
}
