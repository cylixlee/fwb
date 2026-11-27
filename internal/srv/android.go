package srv

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// androidSDK reports the Windows-side Android SDK Android Studio installed. A
// missing SDK is informational: fwb bridges Windows desktop without it.
func (p *probes) androidSDK() ([]domain.DoctorEntry, bool) {
	var e entries
	sdk, err := p.diagnostics.android.Locate(p.ctx)
	switch {
	case err == nil:
		p.android = sdk
		p.androidFound = true
		e.ok(consts.DoctorAndroidSDK, sdk.Root)
	case isAndroidSDKMissing(err):
		e.info(consts.DoctorAndroidMissing)
	default:
		e.warn(consts.DoctorAndroidFailure, err)
	}
	return e.list, false
}

// androidDevices lists what adb can reach right now.
func (p *probes) androidDevices() ([]domain.DoctorEntry, bool) {
	var e entries
	if !p.androidFound {
		return e.list, false
	}
	targets, err := p.diagnostics.android.Devices(p.ctx)
	if err != nil {
		e.warn(consts.DoctorAndroidFailure, err)
		return e.list, false
	}
	if len(targets) == 0 {
		e.info(consts.DoctorAndroidNoDevices)
		return e.list, false
	}
	for _, target := range targets {
		switch {
		case !target.Authorized:
			e.warn(consts.DoctorAndroidUnauthorized, target.Serial)
		case !target.Online:
			e.warn(consts.DoctorAndroidOffline, target.Serial)
		default:
			e.ok(consts.DoctorAndroidTarget, target.Serial)
		}
	}
	return e.list, false
}

// androidNDK checks the NDK version the project pins against the ones Android
// Studio installed. Flutter's Gradle plugin asks the SDK manager for a matching
// NDK, and that fails when it was never installed.
func (p *probes) androidNDK() ([]domain.DoctorEntry, bool) {
	var e entries
	if !p.androidFound {
		return e.list, false
	}
	project, err := p.diagnostics.mirrors.Project(p.ctx)
	if err != nil {
		return e.list, false
	}
	pinned, ok := p.diagnostics.android.PinnedNDK(project.Root)
	if !ok {
		return e.list, false
	}
	if slices.Contains(p.android.NDKs, pinned) {
		e.ok(consts.DoctorAndroidNDK, pinned)
	} else {
		e.warn(consts.DoctorAndroidNDKMissing, pinned, strings.Join(p.android.NDKs, consts.PathListSeparator))
	}
	return e.list, false
}

// isAndroidSDKMissing reports whether err only means "Android Studio is not
// set up on this machine".
func isAndroidSDKMissing(err error) bool {
	var domainErr *domain.Error
	return errors.As(err, &domainErr) && domainErr.Code == consts.ErrorCodeAndroidSDK
}

// pickAndroidTarget chooses the endpoint to deploy to. With nothing connected
// it starts the configured or the only AVD, so `flutter run -d android` works
// from a cold machine.
func pickAndroidTarget(
	ctx context.Context,
	cfg domain.ConfigStore,
	toolchain domain.AndroidToolchain,
	rep domain.EventReporter,
) (domain.AndroidTarget, error) {
	targets, err := toolchain.Devices(ctx)
	if err != nil {
		return domain.AndroidTarget{}, err
	}
	var usable []domain.AndroidTarget
	for _, target := range targets {
		if target.Usable() {
			usable = append(usable, target)
		}
	}
	if want := strings.TrimSpace(cfg.Get(consts.ConfigKeyAndroidDevice)); want != "" {
		for _, target := range usable {
			if target.Serial == want {
				return target, nil
			}
		}
		return domain.AndroidTarget{}, domain.NewError(consts.ErrorCodeAndroidDeviceMissing, want)
	}
	switch len(usable) {
	case 1:
		return usable[0], nil
	case 0:
		return startAndroidEmulator(ctx, cfg, toolchain, rep)
	}
	serials := make([]string, 0, len(usable))
	for _, target := range usable {
		serials = append(serials, target.Serial)
	}
	return domain.AndroidTarget{}, domain.NewError(consts.ErrorCodeAndroidAmbiguous,
		strings.Join(serials, consts.PathListSeparator))
}

// startAndroidEmulator boots the configured AVD, or the only one installed.
func startAndroidEmulator(
	ctx context.Context,
	cfg domain.ConfigStore,
	toolchain domain.AndroidToolchain,
	rep domain.EventReporter,
) (domain.AndroidTarget, error) {
	avds, err := toolchain.Avds(ctx)
	if err != nil {
		return domain.AndroidTarget{}, err
	}
	avd := strings.TrimSpace(cfg.Get(consts.ConfigKeyAndroidAvd))
	if avd == "" {
		if len(avds) != 1 {
			return domain.AndroidTarget{}, domain.NewError(consts.ErrorCodeAndroidNoTarget,
				strings.Join(avds, consts.PathListSeparator))
		}
		avd = avds[0]
	}
	if rep != nil {
		rep.Event(consts.EventAndroidEmulator, avd)
	}
	return toolchain.StartEmulator(ctx, avd)
}
