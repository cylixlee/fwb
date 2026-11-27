package android

import (
	"context"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// streamCommand runs a command and copies its output to out until ctx is done.
func streamCommand(ctx context.Context, exe string, out io.Writer, args ...string) error {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return domain.WrapError(consts.ErrorCodeAndroidCommand, err, consts.ADBLogcatCommand)
	}
	return nil
}

// Avds lists the emulator images installed on Windows.
func (t *toolchain) Avds(ctx context.Context) ([]string, error) {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return nil, err
	}
	if sdk.Emulator == "" {
		return nil, nil
	}
	out, err := t.run(ctx, sdk.Emulator, consts.EmulatorAvdListFlag)
	if err != nil {
		return nil, domain.WrapError(consts.ErrorCodeAndroidCommand, err, consts.EmulatorAvdListFlag)
	}
	return parseLines(out), nil
}

// StartEmulator starts avd detached and waits until adb reports it booted.
func (t *toolchain) StartEmulator(ctx context.Context, avd string) (domain.AndroidTarget, error) {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return domain.AndroidTarget{}, err
	}
	if sdk.Emulator == "" {
		return domain.AndroidTarget{}, domain.NewError(consts.ErrorCodeAndroidEmulator)
	}
	// The emulator outlives this process, so it is started without our context.
	cmd := exec.Command(sdk.Emulator, consts.EmulatorAvdFlag, avd)
	if err := cmd.Start(); err != nil {
		return domain.AndroidTarget{}, domain.WrapError(consts.ErrorCodeAndroidEmulator, err)
	}
	if err := cmd.Process.Release(); err != nil {
		return domain.AndroidTarget{}, domain.WrapError(consts.ErrorCodeAndroidEmulator, err)
	}
	return t.waitForBoot(ctx)
}

// waitForBoot polls adb until an endpoint reports that booting finished.
func (t *toolchain) waitForBoot(ctx context.Context) (domain.AndroidTarget, error) {
	timer := time.NewTimer(consts.EmulatorBootTimeout)
	defer timer.Stop()
	for {
		if target, ok := t.bootedTarget(ctx); ok {
			return target, nil
		}
		select {
		case <-ctx.Done():
			return domain.AndroidTarget{}, ctx.Err()
		case <-timer.C:
			return domain.AndroidTarget{}, domain.NewError(consts.ErrorCodeAndroidEmulator)
		case <-time.After(consts.EmulatorBootPoll):
		}
	}
}

func (t *toolchain) bootedTarget(ctx context.Context) (domain.AndroidTarget, bool) {
	targets, err := t.Devices(ctx)
	if err != nil {
		return domain.AndroidTarget{}, false
	}
	for _, target := range targets {
		if target.Usable() && t.booted(ctx, target) {
			return target, true
		}
	}
	return domain.AndroidTarget{}, false
}

func (t *toolchain) booted(ctx context.Context, target domain.AndroidTarget) bool {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return false
	}
	out, err := t.adb(ctx, sdk, target, consts.ADBShellCommand, consts.ADBGetPropCommand, consts.ADBBootProperty)
	if err != nil {
		return false
	}
	return strings.TrimSpace(out) == consts.ADBBootDone
}
