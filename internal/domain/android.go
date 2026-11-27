package domain

import (
	"context"
	"strconv"
	"strings"

	"github.com/cylixlee/fwb/internal/consts"
)

// AndroidSDK is the Windows-side Android SDK that Android Studio installed.
// Every path is a WSL path, ready to be executed through interop.
type AndroidSDK struct {
	Root     string   // SDK root
	ADB      string   // platform-tools/adb.exe
	Emulator string   // emulator/emulator.exe, empty when absent
	AAPT     string   // newest build-tools/*/aapt.exe, empty when absent
	NDKs     []string // installed ndk/* versions, newest first
}

// AndroidTarget is one endpoint adb reports.
type AndroidTarget struct {
	Serial   string
	Model    string
	Emulator bool
	// Authorized is false until the user accepts the USB debugging prompt.
	Authorized bool
	// Online is false while adb cannot talk to the endpoint.
	Online bool
}

// Usable reports whether an app can be installed on the target.
func (t AndroidTarget) Usable() bool { return t.Authorized && t.Online }

// AndroidApp is the package and launcher activity of a built apk.
type AndroidApp struct {
	Package  string
	Activity string
}

// Component is the `-n` argument of `am start`.
func (a AndroidApp) Component() string {
	return a.Package + consts.IntentComponentSeparator + a.Activity
}

// IntentExtras converts engine switches into `am start` extras. Android reads
// its engine switches from intent extras, so every `key=value` switch becomes
// one --ez/--ei/--es triple.
func IntentExtras(switches []string) []string {
	var extras []string
	for _, sw := range switches {
		key, value, ok := strings.Cut(sw, consts.IntentExtraSeparator)
		if !ok || key == "" || value == "" {
			continue
		}
		flag := consts.IntentExtraStringFlag
		switch value {
		case consts.IntExtraTrue, consts.IntExtraFalse:
			flag = consts.IntentExtraBoolFlag
		default:
			if _, err := strconv.Atoi(value); err == nil {
				flag = consts.IntentExtraIntFlag
			}
		}
		extras = append(extras, flag, key, value)
	}
	return extras
}

// AndroidToolchain is the Android toolchain Android Studio installed on Windows.
type AndroidToolchain interface {
	// Locate reports the Android SDK Flutter would use on Windows.
	Locate(ctx context.Context) (AndroidSDK, error)
	// Devices lists the endpoints adb currently reports.
	Devices(ctx context.Context) ([]AndroidTarget, error)
	// PinnedNDK reports the NDK version the project pins in its Gradle config.
	PinnedNDK(projectRoot string) (string, bool)
	// Install uploads the apk (a Windows path) to target.
	Install(ctx context.Context, target AndroidTarget, apkWindows string) error
	// App reads the package and launcher activity of the apk.
	App(ctx context.Context, apkWindows string) (AndroidApp, error)
	// Start launches app on target; extras are `am start` arguments.
	Start(ctx context.Context, target AndroidTarget, app AndroidApp, extras []string) error
	// Logs reports the device log line by line until ctx is done.
	Logs(ctx context.Context, target AndroidTarget, app AndroidApp, onLine func(string)) error
	// Stop force-stops an app.
	Stop(ctx context.Context, target AndroidTarget, packageName string) error
	// Forward maps a device port to a host port.
	Forward(ctx context.Context, target AndroidTarget, devicePort, hostPort int) error
	// Unforward removes a host port mapping.
	Unforward(ctx context.Context, target AndroidTarget, hostPort int) error
	// Avds lists the emulator images installed on Windows.
	Avds(ctx context.Context) ([]string, error)
	// StartEmulator boots avd and returns once it is usable.
	StartEmulator(ctx context.Context, avd string) (AndroidTarget, error)
}
