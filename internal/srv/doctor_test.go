package srv

import (
	"context"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/srv/test"
)

// doctorFixture wires Diagnostics over the test ports.
type doctorFixture struct {
	cfg     *test.Config
	host    *test.Host
	flutter *test.Flutter
	mirrors *test.Factory
	sdks    *test.Store
	android *test.Toolchain
	doctor  *Diagnostics
}

func newDoctorFixture(kv ...string) *doctorFixture {
	f := &doctorFixture{
		cfg:     test.NewConfig(kv...),
		host:    test.NewHost(),
		flutter: &test.Flutter{Current: launchVersion},
		mirrors: &test.Factory{RootDir: "/mnt/c/Users/u/AppData/Local/fwb", ProjectDir: "/project"},
		sdks: &test.Store{
			CachedSDK: &domain.WindowsSDK{FlutterRoot: "/mirror/root/sdk/3.35.0-stable/flutter"},
			Hit:       true,
		},
		android: &test.Toolchain{
			SDK:     domain.AndroidSDK{Root: "/mnt/c/Android/Sdk", ADB: "/mnt/c/Android/Sdk/platform-tools/adb.exe"},
			Targets: []domain.AndroidTarget{{Serial: "emulator-5554", Model: "Pixel 8", Emulator: true, Authorized: true, Online: true}},
		},
	}
	f.host.InfoText = "7.4.6 / Windows 11"
	f.host.IsMirrored = true
	f.host.MirrorFile = "/home/u/.wslconfig"
	f.doctor = NewDiagnostics(f.cfg, f.host, f.flutter, f.mirrors, f.sdks, f.android)
	return f
}

func (f *doctorFixture) collect() domain.DoctorReport {
	return f.doctor.Collect(context.Background())
}

// codes lists the entry codes in report order.
func codes(report domain.DoctorReport) []string {
	out := make([]string, 0, len(report.Entries))
	for _, entry := range report.Entries {
		out = append(out, entry.Code)
	}
	return out
}

func hasCode(report domain.DoctorReport, code string) bool {
	for _, entry := range report.Entries {
		if entry.Code == code {
			return true
		}
	}
	return false
}

func TestCollectReportsHealthyEnvironment(t *testing.T) {
	report := newDoctorFixture().collect()

	want := []string{
		consts.DoctorWSLSuccess,
		consts.DoctorPowerShellSuccess,
		consts.DoctorWindowsVersion,
		consts.DoctorLocalAppData,
		consts.DoctorMirroredSuccess,
		consts.DoctorMirrorRoot,
		consts.DoctorSDKCached,
		consts.DoctorAndroidSDK,
		consts.DoctorAndroidTarget,
		consts.DoctorConfigPath,
	}
	got := codes(report)
	if len(got) != len(want) {
		t.Fatalf("codes = %v, want %v", got, want)
	}
	for i, code := range want {
		if got[i] != code {
			t.Errorf("entry %d = %s, want %s", i, got[i], code)
		}
	}
	for _, entry := range report.Entries {
		if entry.Level != consts.DoctorLevelOK && entry.Code != consts.DoctorConfigPath {
			t.Errorf("%s has level %v, want OK", entry.Code, entry.Level)
		}
	}
}

func TestCollectStopsWithoutPowerShell(t *testing.T) {
	f := newDoctorFixture()
	f.host.AvailableErr = test.ErrInjected

	got := codes(f.collect())
	if len(got) != 2 || got[1] != consts.DoctorPowerShellFailure {
		t.Fatalf("codes = %v, want the run to stop after the PowerShell probe", got)
	}
}

func TestCollectWarnsAboutMissingMirroredNetworking(t *testing.T) {
	f := newDoctorFixture()
	f.host.IsMirrored = false

	report := f.collect()
	if !hasCode(report, consts.DoctorMirroredWarning) || !hasCode(report, consts.DoctorMirroredHint) {
		t.Fatalf("codes = %v, want a warning and a hint", codes(report))
	}

	f.host.MirroredErr = test.ErrInjected
	if report := f.collect(); !hasCode(report, consts.DoctorMirroredFailure) {
		t.Fatalf("codes = %v, want the networking error", codes(report))
	}
}

func TestCollectWarnsWhenWindowsEnvIsUnreadable(t *testing.T) {
	f := newDoctorFixture()
	f.host.EnvErr = test.ErrInjected

	report := f.collect()
	if !hasCode(report, consts.DoctorWindowsFailure) {
		t.Fatalf("codes = %v, want the Windows environment error", codes(report))
	}
	if hasCode(report, consts.DoctorLocalAppData) {
		t.Errorf("LOCALAPPDATA was reported without an environment")
	}
}

func TestCollectReportsMissingSDK(t *testing.T) {
	f := newDoctorFixture()
	f.sdks.Hit = false

	if report := f.collect(); !hasCode(report, consts.DoctorSDKMissing) {
		t.Fatalf("codes = %v, want the missing SDK entry", codes(report))
	}

	f.flutter.VersionErr = test.ErrInjected
	report := f.collect()
	if !hasCode(report, consts.DoctorWSLFailure) {
		t.Fatalf("codes = %v, want the WSL failure", codes(report))
	}
	if hasCode(report, consts.DoctorSDKMissing) || hasCode(report, consts.DoctorSDKCached) {
		t.Errorf("the SDK probe ran without a Flutter version: %v", codes(report))
	}
}

func TestCollectReportsSDKOverride(t *testing.T) {
	f := newDoctorFixture(consts.ConfigKeyWindowsFlutter, `C:\flutter`)

	if report := f.collect(); !hasCode(report, consts.DoctorOverride) {
		t.Fatalf("codes = %v, want the override entry", codes(report))
	}

	f = newDoctorFixture()
	if report := f.collect(); hasCode(report, consts.DoctorOverride) {
		t.Errorf("codes = %v, want no override entry", codes(report))
	}
}

func TestCollectWarnsAboutAWSLMirrorRoot(t *testing.T) {
	f := newDoctorFixture()
	f.mirrors.RootDir = "/home/u/.cache/fwb"

	report := f.collect()
	if !hasCode(report, consts.DoctorMirrorRootWSL) {
		t.Fatalf("codes = %v, want the WSL filesystem warning", codes(report))
	}
	if hasCode(report, consts.DoctorMirrorRoot) {
		t.Errorf("codes = %v, want no plain mirror root entry", codes(report))
	}
}
