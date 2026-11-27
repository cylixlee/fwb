package srv

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// DeviceHooks serves the ping, install, uninstall, install-device and
// uninstall-device hooks Flutter calls.
type DeviceHooks struct {
	cfg     domain.ConfigStore
	host    domain.WindowsHost
	flutter domain.WSLFlutterCLI
	mirrors domain.ProjectMirrorFactory
	devices domain.DeviceRepository
	android domain.AndroidToolchain
}

// NewDeviceHooks wires the device hooks.
func NewDeviceHooks(
	cfg domain.ConfigStore,
	host domain.WindowsHost,
	flutter domain.WSLFlutterCLI,
	mirrors domain.ProjectMirrorFactory,
	devices domain.DeviceRepository,
	android domain.AndroidToolchain,
) *DeviceHooks {
	return &DeviceHooks{
		cfg: cfg, host: host, flutter: flutter, mirrors: mirrors, devices: devices, android: android,
	}
}

// unsupportedTarget reports a target this build does not bridge.
func unsupportedTarget(target consts.Target) error {
	return domain.NewError(consts.ErrorCodeTargetUnsupported, string(target))
}

// Ping is the custom-device ping hook; it must not spawn Windows processes.
func (h *DeviceHooks) Ping(ctx context.Context, target consts.Target) error {
	switch target {
	case consts.TargetWindows:
		if err := h.host.Available(); err != nil {
			return err
		}
		return h.flutter.Available()
	case consts.TargetAndroid:
		// Only the toolchain matters: a ping must fail when adb is unusable and
		// succeed when it is, even with no emulator running, so `flutter run -d
		// android` can start one itself.
		_, err := h.android.Locate(ctx)
		return err
	default:
		return unsupportedTarget(target)
	}
}

// Install snapshots the WSL asset bundle. Flutter does not stream this hook's
// output, so it must stay fast.
func (h *DeviceHooks) Install(ctx context.Context, target consts.Target, localPath string) error {
	if !target.Supported() {
		return unsupportedTarget(target)
	}
	m, err := h.mirrors.Current(ctx, target)
	if err != nil {
		return err
	}
	_ = m.Touch()
	return m.Stage(localPath)
}

// Uninstall stops a previous app instance; failures are not fatal because
// Flutter calls this before every install. Android needs nothing here: the
// launch hook force-stops the app when its session ends.
func (h *DeviceHooks) Uninstall(ctx context.Context, target consts.Target) error {
	if !target.Supported() {
		return unsupportedTarget(target)
	}
	if target == consts.TargetAndroid {
		return nil
	}
	m, err := h.mirrors.Current(ctx, target)
	if err != nil {
		return nil
	}
	stopSession(ctx, h.host, m)
	return nil
}

// Register writes one custom device per naming and drops the entries that still
// point at this binary but are no longer produced, such as the single "fwb"
// device of earlier releases.
func (h *DeviceHooks) Register(ctx context.Context, namings []domain.DeviceNaming) (domain.DeviceRegistration, error) {
	exe, err := os.Executable()
	if err != nil {
		return domain.DeviceRegistration{}, err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}

	var reg domain.DeviceRegistration
	for _, naming := range namings {
		path, err := h.devices.Install(domain.DeviceSpec{
			Target:   naming.Target,
			Label:    naming.Label,
			SDKName:  naming.SDKName,
			Platform: consts.DevicePlatformLinuxX64,
			Exe:      exe,
		})
		if err != nil {
			return domain.DeviceRegistration{}, err
		}
		reg.Path = path
		reg.Written = append(reg.Written, naming.Target)
	}
	if reg.Pruned, err = h.prune(exe); err != nil {
		return reg, err
	}
	reg.Enabled = h.flutter.ConfigureCustomDevices(ctx) == nil
	return reg, nil
}

// prune removes custom devices that invoke exe but are no longer written.
func (h *DeviceHooks) prune(exe string) ([]string, error) {
	existing, err := h.devices.Existing()
	if err != nil {
		return nil, err
	}
	var pruned []string
	for _, entry := range existing {
		if entry.Exe != exe || consts.Target(entry.ID).Supported() {
			continue
		}
		if _, err := h.devices.Remove(entry.ID); err != nil {
			return pruned, err
		}
		pruned = append(pruned, entry.ID)
	}
	return pruned, nil
}

// Unregister removes every custom device fwb wrote.
func (h *DeviceHooks) Unregister() (string, []consts.Target, error) {
	var path string
	var removed []consts.Target
	for _, target := range consts.SupportedTargets {
		p, err := h.devices.Remove(string(target))
		if err != nil {
			return path, removed, err
		}
		path = p
		removed = append(removed, target)
	}
	return path, removed, nil
}

// Forward serves the custom-device forward hook. Flutter calls it with the VM
// service port it read from the device log, expects the success line on stdout,
// and kills the process when the session ends, which drops the adb mapping.
func (h *DeviceHooks) Forward(ctx context.Context, target consts.Target, devicePort, hostPort int) error {
	ctx, cancel := hookContext(ctx)
	defer cancel()

	if target != consts.TargetAndroid {
		return unsupportedTarget(target)
	}
	androidTarget, err := pickAndroidTarget(ctx, h.cfg, h.android, nil)
	if err != nil {
		return err
	}
	if err := h.android.Forward(ctx, androidTarget, devicePort, hostPort); err != nil {
		return err
	}
	defer func() {
		// The launch context is already canceled here.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), consts.StopTimeout)
		defer cancel()
		_ = h.android.Unforward(cleanup, androidTarget, hostPort)
	}()
	// Part of the custom-device protocol (forwardPortSuccessRegex), not
	// user-facing text.
	fmt.Println(consts.ForwardSuccessMessage)
	<-ctx.Done()
	return nil
}
