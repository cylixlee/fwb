package srv

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/srv/test"
)

func TestAndroidSDKIsOptional(t *testing.T) {
	f := newDoctorFixture()
	f.android.SDKErr = domain.NewError(consts.ErrorCodeAndroidSDK)

	report := f.collect()
	if !hasCode(report, consts.DoctorAndroidMissing) {
		t.Fatalf("codes = %v, want the informational Android entry", codes(report))
	}
	if hasCode(report, consts.DoctorAndroidNoDevices) || hasCode(report, consts.DoctorAndroidFailure) {
		t.Errorf("codes = %v, want no further Android probes", codes(report))
	}
}

func TestAndroidTargetsAreClassified(t *testing.T) {
	f := newDoctorFixture()
	f.android.Targets = []domain.AndroidTarget{
		{Serial: "R58M12345"},
		{Serial: "emulator-5556", Authorized: true},
	}

	report := f.collect()
	if !hasCode(report, consts.DoctorAndroidUnauthorized) || !hasCode(report, consts.DoctorAndroidOffline) {
		t.Fatalf("codes = %v, want unauthorized and offline warnings", codes(report))
	}

	f.android.Targets = nil
	if report := f.collect(); !hasCode(report, consts.DoctorAndroidNoDevices) {
		t.Fatalf("codes = %v, want the no-devices entry", codes(report))
	}
}

func TestAndroidFailuresAreReported(t *testing.T) {
	f := newDoctorFixture()
	f.android.SDKErr = test.ErrInjected
	if report := f.collect(); !hasCode(report, consts.DoctorAndroidFailure) {
		t.Fatalf("codes = %v, want the toolchain warning", codes(report))
	}

	f = newDoctorFixture()
	f.android.DevicesErr = test.ErrInjected
	if report := f.collect(); !hasCode(report, consts.DoctorAndroidFailure) {
		t.Fatalf("codes = %v, want the device listing warning", codes(report))
	}
}

func TestAndroidNDKIsMatchedAgainstTheProject(t *testing.T) {
	f := newDoctorFixture()
	f.android.SDK.NDKs = []string{"30.0.16248370", "28.2.13676358"}
	f.android.Pinned, f.android.HasPinned = "30.0.16248370", true

	if report := f.collect(); !hasCode(report, consts.DoctorAndroidNDK) {
		t.Fatalf("codes = %v, want the matching NDK entry", codes(report))
	}

	f.android.Pinned = "27.0.12077973"
	report := f.collect()
	if !hasCode(report, consts.DoctorAndroidNDKMissing) {
		t.Fatalf("codes = %v, want the missing NDK warning", codes(report))
	}

	f.android.HasPinned = false
	if report := f.collect(); hasCode(report, consts.DoctorAndroidNDK) || hasCode(report, consts.DoctorAndroidNDKMissing) {
		t.Fatalf("codes = %v, want no NDK entry without a pinned version", codes(report))
	}
}

// androidLaunchFixture is a launcher whose Android target is ready to deploy.
func androidLaunchFixture(t *testing.T) *launchFixture {
	f := newLaunchFixture(androidMirror())
	f.mirror.Log = filepath.Join(t.TempDir(), "android.log")
	f.android.Targets = []domain.AndroidTarget{
		{Serial: "emulator-5554", Model: "Pixel 8", Emulator: true, Authorized: true, Online: true},
	}
	f.android.AppValue = domain.AndroidApp{Package: "com.example.app", Activity: "com.example.app.MainActivity"}
	return f
}

func (f *launchFixture) launchAndroid(options string) error {
	return f.launcher.Launch(context.Background(), consts.TargetAndroid, options, io.Discard, f.rep)
}

func TestLaunchAndroidInstallsStartsAndStreams(t *testing.T) {
	f := androidLaunchFixture(t)
	banner := "11-27 17:00:00.100 I/flutter ( 1234): " + consts.VMServiceBanner + " http://127.0.0.1:4567/token=/"
	f.android.LogLines = []string{
		"11-27 17:00:00.000 I/flutter ( 1234): startup noise",
		banner,
		"11-27 17:00:00.200 E/System ( 1234): more noise",
	}

	var out bytes.Buffer
	if err := f.launcher.Launch(context.Background(), consts.TargetAndroid, "--enable-software-rendering=true --dart-flags=--foo", &out, f.rep); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	if len(f.android.Installed) != 1 || len(f.android.Started) != 1 {
		t.Fatalf("installed %d, started %d", len(f.android.Installed), len(f.android.Started))
	}
	want := []string{"--ez", "enable-software-rendering", "true", "--es", "dart-flags", "--foo"}
	if !slices.Equal(f.android.Extras, want) {
		t.Fatalf("extras = %q, want %q", f.android.Extras, want)
	}
	if len(f.android.Stopped) != 1 || f.android.Stopped[0] != "com.example.app" {
		t.Errorf("stopped = %v, want the app force-stopped on exit", f.android.Stopped)
	}
	for _, code := range []string{consts.EventAndroidInstalling, consts.EventAndroidStarting, consts.EventAndroidLog} {
		if !f.rep.Has(code) {
			t.Errorf("missing event %s in %v", code, f.rep.Events)
		}
	}

	// Only the banner may reach the Flutter tool; everything else is noise.
	if got := out.String(); got != banner+consts.LineFeed {
		t.Fatalf("stdout = %q, want only the banner line", got)
	}
	log, err := os.ReadFile(f.mirror.Log)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if lines := strings.Count(string(log), consts.LineFeed); lines != len(f.android.LogLines) {
		t.Fatalf("log lines = %d, want the whole stream (%d)", lines, len(f.android.LogLines))
	}
	if !strings.Contains(string(log), "more noise") {
		t.Errorf("log = %q, want every line", log)
	}
}

func TestLaunchAndroidBootsTheOnlyAVD(t *testing.T) {
	f := androidLaunchFixture(t)
	f.android.Targets = nil
	f.android.AvdsList = []string{"Medium_Phone"}
	f.android.Booted = domain.AndroidTarget{Serial: "emulator-5554", Authorized: true, Online: true}

	if err := f.launchAndroid(""); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	if f.android.BootAvd != "Medium_Phone" {
		t.Fatalf("booted %q, want Medium_Phone", f.android.BootAvd)
	}
	if len(f.android.Installed) != 1 || f.android.Installed[0].Serial != "emulator-5554" {
		t.Fatalf("installed on %v", f.android.Installed)
	}
	if !f.rep.Has(consts.EventAndroidEmulator) || !f.rep.Has(consts.EventAndroidLog) {
		t.Errorf("events = %v, want the emulator and log events", f.rep.Events)
	}
}

func TestLaunchAndroidSelectsTheConfiguredDevice(t *testing.T) {
	f := androidLaunchFixture(t)
	f.cfg.Set(consts.ConfigKeyAndroidDevice, "R58M12345")
	f.android.Targets = []domain.AndroidTarget{
		{Serial: "emulator-5554", Authorized: true, Online: true}, {Serial: "R58M12345", Authorized: true, Online: true},
	}

	if err := f.launchAndroid(""); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	if len(f.android.Installed) != 1 || f.android.Installed[0].Serial != "R58M12345" {
		t.Fatalf("installed on %v, want the configured device", f.android.Installed)
	}
}

func TestLaunchAndroidRejectsAmbiguousTargets(t *testing.T) {
	f := androidLaunchFixture(t)
	f.android.Targets = []domain.AndroidTarget{
		{Serial: "emulator-5554", Authorized: true, Online: true}, {Serial: "R58M12345", Authorized: true, Online: true},
	}
	err := f.launchAndroid("")
	if got := test.CodeOf(t, err); got != consts.ErrorCodeAndroidAmbiguous {
		t.Fatalf("code = %s, want %s", got, consts.ErrorCodeAndroidAmbiguous)
	}
}

func TestLaunchAndroidFailsWhenTheAppIsUnreadable(t *testing.T) {
	f := androidLaunchFixture(t)
	f.android.AppErr = test.ErrInjected
	if err := f.launchAndroid(""); err == nil {
		t.Fatal("Launch() succeeded without a package name")
	}
	if len(f.android.Installed) != 0 {
		t.Errorf("installed an unknown package")
	}
}
