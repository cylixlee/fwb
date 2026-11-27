package domain

import (
	"context"
	"io"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
)

// BuildArtifact is what a target build produced.
type BuildArtifact struct {
	// Dir is the directory the app runs from; empty when the target has none.
	Dir string
	// Path is the app.exe of a desktop runner or the apk of a mobile target.
	Path string
}

// ConfigStore is the settings store.
type ConfigStore interface {
	Get(key string) string
	Set(key, value string) error
	Unset(key string) error
	All() map[string]string
	Keys() []string
	Source(key string) string
	Path() string
}

// HostEnv is the subset of the Windows environment fwb needs.
type WindowsEnvironment struct {
	LocalAppDataWSL string
	LocalAppDataWin string
	UserProfileWSL  string
	OSVersion       string
}

// BuildRequest describes one `flutter build` invocation on Windows.
type BuildRequest struct {
	// FlutterBat is the Windows path of the SDK's flutter.bat.
	FlutterBat string
	// Mirror is the WSL path of the project copy to build.
	Mirror string
	// Args are the flutter arguments, for example `build apk --debug`.
	Args []string
	Env  map[string]string
}

// RunRequest describes starting the built Windows app.
type RunRequest struct {
	Exe         string
	Dir         string
	SessionFile string
	Switches    []string
}

// WindowsHost is the Windows interop gateway.
type WindowsHost interface {
	Available() error
	Info(ctx context.Context) (string, error)
	Env(ctx context.Context) (WindowsEnvironment, error)
	Mirrored(ctx context.Context) (bool, string, error)
	ToWindows(ctx context.Context, path string) (string, error)
	ToWSL(ctx context.Context, path string) (string, error)
	FlutterVersion(ctx context.Context, flutterBatWindows string) (FlutterVersion, error)
	Extract(ctx context.Context, zipWSL, destWSL string) error
	Build(ctx context.Context, req BuildRequest, stdout, stderr io.Writer) error
	Run(ctx context.Context, req RunRequest, stdout, stderr io.Writer) error
	Stop(ctx context.Context, pid int) error
}

// WSLFlutter is the Flutter SDK on PATH inside WSL.
type WSLFlutterCLI interface {
	Available() error
	Version(ctx context.Context) (FlutterVersion, error)
	ConfigureCustomDevices(ctx context.Context) error
}

// WindowsSDKRelease is one entry of the official Windows release index.
type WindowsSDKRelease struct {
	Version string
	Channel string
	Archive string
	SHA256  string
}

// WindowsSDKReleaseSource resolves official Windows portable SDK archives.
type WindowsSDKReleaseSource interface {
	Find(ctx context.Context, v FlutterVersion, storageBase string) (WindowsSDKRelease, error)
}

// Downloader fetches HTTP resources.
type Downloader interface {
	Bytes(ctx context.Context, url string) ([]byte, error)
	File(ctx context.Context, url, dest string, progress func(done, total int64)) error
}

// SDKStore manages the downloaded Windows SDK cache.
type SDKStore interface {
	Root(ctx context.Context) (string, error)
	Cached(ctx context.Context, v FlutterVersion) (*WindowsSDK, bool)
	Prepare(ctx context.Context, v FlutterVersion) (*WindowsSDK, error)
	MarkReady(ctx context.Context, v FlutterVersion) error
	Checksum(path string) (string, error)
	// Installed lists the cached SDKs, newest name first.
	Installed(ctx context.Context) ([]SDKEntry, error)
	// Prune removes the cached SDKs that are not keep, and returns their paths.
	Prune(ctx context.Context, keep FlutterVersion) ([]string, error)
}

// SDKProvider provisions the Windows SDK that matches a WSL Flutter version.
type SDKProvider interface {
	Ensure(ctx context.Context, want FlutterVersion, rep EventReporter) (*WindowsSDK, error)
	// Installed lists the cached SDKs, newest name first.
	Installed(ctx context.Context) ([]SDKEntry, error)
	// Prune removes the cached SDKs that do not match keep.
	Prune(ctx context.Context, keep FlutterVersion) ([]string, error)
}

// ProjectMirror is the Windows-side project mirror of one target.
type ProjectMirror interface {
	Path() string
	SessionFile() string
	// LogFile is where the device log of a session is written.
	LogFile() string
	SessionPID() (int, bool)
	ClearSession()
	// Touch records that the mirror was used just now, so pruning can tell an
	// active project from an abandoned one.
	Touch() error
	Stage(localPath string) error
	Sync() error
	Fingerprint(engineRevision string) (string, error)
	// Locate returns the build output of this target, in the given build mode.
	Locate(mode string) (BuildArtifact, error)
	// Merge copies the staged asset bundle into a desktop build directory.
	Merge(buildDir string) error
	LoadState() (BuildState, error)
	SaveState(BuildState) error
	Remove() error
}

// ProjectMirrorFactory resolves the current project and its mirrors.
type ProjectMirrorFactory interface {
	// Project opens the project in the working directory.
	Project(ctx context.Context) (Project, error)
	// For returns the mirror of target for p; it does not inspect p.
	For(ctx context.Context, p Project, target consts.Target) (ProjectMirror, error)
	// Current opens the project in the working directory and returns the mirror
	// of target.
	Current(ctx context.Context, target consts.Target) (ProjectMirror, error)
	Root(ctx context.Context) (string, error)
	// RemoveAll deletes every project mirror and returns their paths.
	RemoveAll(ctx context.Context) ([]string, error)
	// Mirrors lists the project mirrors, newest use first.
	Mirrors(ctx context.Context) ([]MirrorEntry, error)
	// Prune deletes the mirrors that were not used within keep, skipping the one
	// at except. It returns the paths it removed.
	Prune(ctx context.Context, keep time.Duration, except string) ([]string, error)
}

// DeviceRepository persists custom-device definitions.
type DeviceRepository interface {
	// Existing reports the custom devices already configured.
	Existing() ([]DeviceEntry, error)
	Install(DeviceSpec) (string, error)
	Remove(id string) (string, error)
}

// Reporter receives application-level events. The interface layer localizes
// the codes; the service layer never formats user-facing text itself.
type EventReporter interface {
	Event(code string, args ...any)
	StartProgress(code string, args ...any) OperationProgress
}

// Progress tracks a long-running operation.
type OperationProgress interface {
	Update(done, total int64)
	// Done marks the operation as complete.
	Done()
	// Abort drops the progress without signalling completion.
	Abort()
}
