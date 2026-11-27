// Package android drives the Android toolchain Android Studio installed on
// Windows: it locates the SDK and talks to adb.
package android

import (
	"context"
	"io"
	"os/exec"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/infra/powershell"
)

// toolchain implements domain.AndroidToolchain.
type toolchain struct {
	locate  func(context.Context) (domain.AndroidSDK, error)
	run     func(context.Context, string, ...string) (string, error)
	stream  func(context.Context, string, io.Writer, ...string) error
	pidWait time.Duration
}

// NewToolchain returns the Android toolchain adapter.
func NewToolchain() domain.AndroidToolchain {
	return &toolchain{
		locate:  powershell.AndroidSDK,
		run:     runADB,
		stream:  streamCommand,
		pidWait: consts.PidTimeout,
	}
}

func (t *toolchain) Locate(ctx context.Context) (domain.AndroidSDK, error) {
	return t.locate(ctx)
}

func (t *toolchain) PinnedNDK(projectRoot string) (string, bool) {
	return PinnedNDK(projectRoot)
}

// Devices lists the endpoints adb reports. It works without a connected
// device, but it does start the Windows adb server.
func (t *toolchain) Devices(ctx context.Context) ([]domain.AndroidTarget, error) {
	sdk, err := t.locate(ctx)
	if err != nil {
		return nil, err
	}
	out, err := t.run(ctx, sdk.ADB, consts.ADBDevicesCommand, consts.ADBListFlag)
	if err != nil {
		return nil, domain.WrapError(consts.ErrorCodeAndroidDevices, err)
	}
	return parseDevices(out), nil
}

func runADB(ctx context.Context, exe string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, exe, args...).Output()
	return string(out), err
}
