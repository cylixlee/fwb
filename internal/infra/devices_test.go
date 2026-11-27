package infra

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// errCode reports the domain error code carried by err.
func errCode(t *testing.T, err error) consts.ErrorCode {
	t.Helper()
	var domainErr *domain.Error
	if !errors.As(err, &domainErr) {
		t.Fatalf("error %v is not a domain error", err)
	}
	return domainErr.Code
}

// configDir points Flutter's config directory at a temporary directory and
// returns the custom-devices file inside it.
func configDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(consts.EnvXDGConfigHome, dir)
	return filepath.Join(dir, consts.CustomDevicesFileName)
}

func TestCustomDevicesPathFollowsFlutter(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(consts.EnvXDGConfigHome, "")
	got, err := customDevicesPath()
	if err != nil {
		t.Fatalf("customDevicesPath() error = %v", err)
	}
	want := filepath.Join(home, ".config", consts.FlutterConfigDirName, consts.CustomDevicesFileName)
	if got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}

	xdg := t.TempDir()
	t.Setenv(consts.EnvXDGConfigHome, xdg)
	if got, err = customDevicesPath(); err != nil || got != filepath.Join(xdg, consts.CustomDevicesFileName) {
		t.Fatalf("path = %q, err = %v; want it directly under XDG_CONFIG_HOME", got, err)
	}
}

// writeCustomDevices seeds the config file with raw JSON.
func writeCustomDevices(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), consts.DirectoryPermissions); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), consts.FilePermissions); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func readDeviceEntries(t *testing.T, path string) []map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var doc struct {
		Devices []map[string]any `json:"custom-devices"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse %s: %v", data, err)
	}
	return doc.Devices
}

func TestInstallWritesACompleteCustomDevice(t *testing.T) {
	path := configDir(t)
	repo := NewDeviceRepository()

	got, err := repo.Install(domain.DeviceSpec{
		Target: consts.TargetWindows, Label: "Windows", SDKName: "Windows desktop",
		Platform: consts.DevicePlatformLinuxX64, Exe: "/usr/bin/fwb",
	})
	if err != nil {
		t.Fatalf("Install() error = %v", err)
	}
	if got != path {
		t.Fatalf("path = %q, want %q", got, path)
	}
	devices := readDeviceEntries(t, path)
	if len(devices) != 1 {
		t.Fatalf("wrote %d devices, want 1", len(devices))
	}
	entry := devices[0]
	if entry[consts.JSONID] != "windows" || entry[consts.JSONPlatform] != consts.DevicePlatformLinuxX64 {
		t.Errorf("entry = %v", entry)
	}
	if entry[consts.JSONEnabled] != true {
		t.Errorf("entry is not enabled: %v", entry[consts.JSONEnabled])
	}
	runDebug, ok := entry[consts.HookRunDebug].([]any)
	if !ok || len(runDebug) < 3 || runDebug[2] != "windows" {
		t.Errorf("runDebug = %v", entry[consts.HookRunDebug])
	}
}

func TestInstallReplacesTheEntryWithTheSameID(t *testing.T) {
	path := configDir(t)
	repo := NewDeviceRepository()
	spec := domain.DeviceSpec{Target: consts.TargetWindows, Platform: consts.DevicePlatformLinuxX64, Exe: "/usr/bin/fwb"}

	for _, exe := range []string{"/usr/bin/fwb", "/opt/fwb"} {
		spec.Exe = exe
		if _, err := repo.Install(spec); err != nil {
			t.Fatalf("Install() error = %v", err)
		}
	}
	devices := readDeviceEntries(t, path)
	if len(devices) != 1 {
		t.Fatalf("wrote %d devices, want 1", len(devices))
	}
	ping, _ := devices[0][consts.HookPing].([]any)
	if len(ping) == 0 || ping[0] != "/opt/fwb" {
		t.Errorf("ping = %v, want the newest executable", ping)
	}
}

func TestExistingReportsTheHookExecutable(t *testing.T) {
	path := configDir(t)
	writeCustomDevices(t, path, `{"custom-devices":[
		{"id":"windows","sdkNameAndVersion":"x","enabled":true,
		 "ping":["/usr/bin/fwb","ping","windows"],
		 "runDebug":["/usr/bin/fwb","launch","windows","${appName}","${engineOptions}"]},
		{"id":"pi","ping":["/usr/bin/ssh","pi"],"install":["/usr/bin/ssh","scp"]},
		{"id":"mixed","ping":["/a","x"],"install":["/b","y"]}
	]}`)

	entries, err := NewDeviceRepository().Existing()
	if err != nil {
		t.Fatalf("Existing() error = %v", err)
	}
	want := map[string]string{
		"windows": "/usr/bin/fwb",
		"pi":      "/usr/bin/ssh",
		"mixed":   "",
	}
	if len(entries) != len(want) {
		t.Fatalf("entries = %+v", entries)
	}
	for _, entry := range entries {
		if entry.Exe != want[entry.ID] {
			t.Errorf("%s exe = %q, want %q", entry.ID, entry.Exe, want[entry.ID])
		}
	}
}

func TestExistingToleratesAMissingFile(t *testing.T) {
	configDir(t)

	entries, err := NewDeviceRepository().Existing()
	if err != nil {
		t.Fatalf("Existing() error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries = %+v, want none", entries)
	}
}

func TestRemoveKeepsForeignDevices(t *testing.T) {
	path := configDir(t)
	writeCustomDevices(t, path, `{"custom-devices":[{"id":"windows"},{"id":"pi"}]}`)

	if _, err := NewDeviceRepository().Remove("windows"); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	devices := readDeviceEntries(t, path)
	if len(devices) != 1 || devices[0][consts.JSONID] != "pi" {
		t.Fatalf("devices = %v, want only pi", devices)
	}
}

func TestCustomDevicesParseFailureIsReported(t *testing.T) {
	path := configDir(t)
	writeCustomDevices(t, path, "{")

	_, err := NewDeviceRepository().Existing()
	if got := errCode(t, err); got != consts.ErrorCodeDeviceParse {
		t.Fatalf("code = %s, want %s", got, consts.ErrorCodeDeviceParse)
	}
}
