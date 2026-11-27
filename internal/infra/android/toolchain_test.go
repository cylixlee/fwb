package android

import (
	"context"
	"errors"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// fakeADB records the command it was asked to run.
type fakeADB struct {
	out  string
	err  error
	exe  string
	args []string
}

func (f *fakeADB) run(_ context.Context, exe string, args ...string) (string, error) {
	f.exe, f.args = exe, args
	return f.out, f.err
}

func newToolchain(sdk domain.AndroidSDK, sdkErr error, adb *fakeADB) *toolchain {
	return &toolchain{
		locate:  func(context.Context) (domain.AndroidSDK, error) { return sdk, sdkErr },
		run:     adb.run,
		stream:  streamCommand,
		pidWait: consts.PidTimeout,
	}
}

func TestDevicesUsesTheLocatedADB(t *testing.T) {
	adb := &fakeADB{out: "List of devices attached\nemulator-5554\tdevice model:Pixel_8\n"}
	sdk := domain.AndroidSDK{Root: "/mnt/c/Sdk", ADB: "/mnt/c/Sdk/platform-tools/adb.exe"}

	targets, err := newToolchain(sdk, nil, adb).Devices(context.Background())
	if err != nil {
		t.Fatalf("Devices() error = %v", err)
	}
	if adb.exe != sdk.ADB {
		t.Errorf("ran %q, want the located adb", adb.exe)
	}
	if len(adb.args) != 2 || adb.args[0] != consts.ADBDevicesCommand || adb.args[1] != consts.ADBListFlag {
		t.Errorf("args = %q", adb.args)
	}
	if len(targets) != 1 || targets[0].Model != "Pixel_8" {
		t.Fatalf("targets = %+v", targets)
	}
}

func TestDevicesFailsWithoutAnSDK(t *testing.T) {
	adb := &fakeADB{}
	_, err := newToolchain(domain.AndroidSDK{}, domain.NewError(consts.ErrorCodeAndroidSDK), adb).Devices(context.Background())
	if !isCode(t, err, consts.ErrorCodeAndroidSDK) {
		t.Fatalf("error = %v, want %s", err, consts.ErrorCodeAndroidSDK)
	}
	if adb.exe != "" {
		t.Errorf("ran %q without an SDK", adb.exe)
	}
}

func TestDevicesWrapsADBFailures(t *testing.T) {
	adb := &fakeADB{err: errFake}
	_, err := newToolchain(domain.AndroidSDK{ADB: "/adb"}, nil, adb).Devices(context.Background())

	if !isCode(t, err, consts.ErrorCodeAndroidDevices) {
		t.Fatalf("error = %v, want %s", err, consts.ErrorCodeAndroidDevices)
	}
	if !errors.Is(err, errFake) {
		t.Errorf("the adb error is not wrapped: %v", err)
	}
}

var errFake = errors.New("adb broke")

func isCode(t *testing.T, err error, code consts.ErrorCode) bool {
	t.Helper()
	var domainErr *domain.Error
	return errors.As(err, &domainErr) && domainErr.Code == code
}

func TestBootedChecksTheBootProperty(t *testing.T) {
	adb := &fakeADB{out: "1\n"}
	tool := newToolchain(domain.AndroidSDK{ADB: "/adb"}, nil, adb)
	target := domain.AndroidTarget{Serial: "emulator-5554", Authorized: true, Online: true}

	if !tool.booted(context.Background(), target) {
		t.Fatal("booted() = false, want true")
	}
	want := []string{"-s", "emulator-5554", consts.ADBShellCommand, consts.ADBGetPropCommand, consts.ADBBootProperty}
	if len(adb.args) != len(want) {
		t.Fatalf("args = %q, want %q", adb.args, want)
	}
	for i := range want {
		if adb.args[i] != want[i] {
			t.Fatalf("args = %q, want %q", adb.args, want)
		}
	}

	adb.out = "0\n"
	if tool.booted(context.Background(), target) {
		t.Fatal("booted() reported an unfinished boot")
	}
}
