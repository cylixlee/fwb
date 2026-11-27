package android

import (
	"context"
	"strconv"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// adb runs one adb command against target.
func (t *toolchain) adb(ctx context.Context, sdk domain.AndroidSDK, target domain.AndroidTarget, args ...string) (string, error) {
	full := append([]string{consts.ADBDeviceFlag, target.Serial}, args...)
	return t.run(ctx, sdk.ADB, full...)
}

func (t *toolchain) Install(ctx context.Context, target domain.AndroidTarget, apkWindows string) error {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return err
	}
	_, err = t.adb(ctx, sdk, target,
		consts.ADBInstallCommand,
		consts.ADBInstallTestFlag,
		consts.ADBInstallReplaceFlag,
		apkWindows,
	)
	if err != nil {
		return domain.WrapError(consts.ErrorCodeAndroidCommand, err, consts.ADBInstallCommand)
	}
	return nil
}

func (t *toolchain) Start(ctx context.Context, target domain.AndroidTarget, app domain.AndroidApp, extras []string) error {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return err
	}
	args := []string{
		consts.ADBShellCommand, consts.ADBForceStopCommand, consts.IntentStartCommand,
		consts.IntentActionFlag, consts.IntentActionMain,
		consts.IntentCategoryFlag, consts.IntentCategoryLauncher,
		consts.IntentFlagFlag, consts.IntentSingleTop,
	}
	args = append(args, extras...)
	args = append(args, consts.IntentComponentFlag, app.Component())

	if _, err := t.adb(ctx, sdk, target, args...); err != nil {
		return domain.WrapError(consts.ErrorCodeAndroidCommand, err, consts.IntentStartCommand)
	}
	return nil
}

func (t *toolchain) Stop(ctx context.Context, target domain.AndroidTarget, packageName string) error {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return err
	}
	_, err = t.adb(ctx, sdk, target,
		consts.ADBShellCommand, consts.ADBForceStopCommand, consts.ADBForceStopSubcommand, packageName)
	if err != nil {
		return domain.WrapError(consts.ErrorCodeAndroidCommand, err, consts.ADBForceStopSubcommand)
	}
	return nil
}

func (t *toolchain) Forward(ctx context.Context, target domain.AndroidTarget, devicePort, hostPort int) error {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return err
	}
	host := consts.ADBForwardPrefix + strconv.Itoa(hostPort)
	device := consts.ADBForwardPrefix + strconv.Itoa(devicePort)
	if _, err := t.adb(ctx, sdk, target, consts.ADBForwardCommand, host, device); err != nil {
		return domain.WrapError(consts.ErrorCodeAndroidCommand, err, consts.ADBForwardCommand)
	}
	return nil
}

func (t *toolchain) Unforward(ctx context.Context, target domain.AndroidTarget, hostPort int) error {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return err
	}
	host := consts.ADBForwardPrefix + strconv.Itoa(hostPort)
	_, err = t.adb(ctx, sdk, target, consts.ADBForwardCommand, consts.ADBForwardRemoveFlag, host)
	if err != nil {
		return domain.WrapError(consts.ErrorCodeAndroidCommand, err, consts.ADBForwardCommand)
	}
	return nil
}

// lastTimestamp returns the timestamp logcat should resume from.
func (t *toolchain) lastTimestamp(ctx context.Context, sdk domain.AndroidSDK, target domain.AndroidTarget) string {
	out, err := t.adb(ctx, sdk, target,
		consts.ADBLogcatCommand, consts.LogcatFormatFlag, consts.LogcatFormatTime,
		consts.LogcatCountFlag, consts.LogcatCountLast)
	if err != nil {
		return consts.LogcatCountLast
	}
	if since := parseTimestamp(out); since != "" {
		return since
	}
	return consts.LogcatCountLast
}
