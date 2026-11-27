package test

import (
	"context"

	"github.com/cylixlee/fwb/internal/domain"
)

// Toolchain is an in-memory domain.AndroidToolchain.
type Toolchain struct {
	SDK        domain.AndroidSDK
	SDKErr     error
	Targets    []domain.AndroidTarget
	DevicesErr error
	Pinned     string
	HasPinned  bool

	AppValue domain.AndroidApp
	AppErr   error

	InstallErr error
	StartErr   error
	LogsErr    error
	LogLines   []string
	StopErr    error
	ForwardErr error
	AvdsList   []string
	AvdsErr    error
	Booted     domain.AndroidTarget
	BootErr    error

	Installed   []domain.AndroidTarget
	Started     []domain.AndroidTarget
	StartedApp  []domain.AndroidApp
	Extras      []string
	Stopped     []string
	Forwarded   [][2]int
	Unforwarded []int
	AvdsCalled  int
	BootAvd     string
}

func (t *Toolchain) Locate(context.Context) (domain.AndroidSDK, error) {
	return t.SDK, t.SDKErr
}

func (t *Toolchain) Devices(context.Context) ([]domain.AndroidTarget, error) {
	return t.Targets, t.DevicesErr
}

func (t *Toolchain) PinnedNDK(string) (string, bool) { return t.Pinned, t.HasPinned }

func (t *Toolchain) Install(_ context.Context, target domain.AndroidTarget, _ string) error {
	t.Installed = append(t.Installed, target)
	return t.InstallErr
}

func (t *Toolchain) App(context.Context, string) (domain.AndroidApp, error) {
	return t.AppValue, t.AppErr
}

func (t *Toolchain) Start(_ context.Context, target domain.AndroidTarget, app domain.AndroidApp, extras []string) error {
	t.Started = append(t.Started, target)
	t.StartedApp = append(t.StartedApp, app)
	t.Extras = extras
	return t.StartErr
}

func (t *Toolchain) Logs(_ context.Context, _ domain.AndroidTarget, _ domain.AndroidApp, onLine func(string)) error {
	for _, line := range t.LogLines {
		onLine(line)
	}
	return t.LogsErr
}

func (t *Toolchain) Stop(_ context.Context, _ domain.AndroidTarget, packageName string) error {
	t.Stopped = append(t.Stopped, packageName)
	return t.StopErr
}

func (t *Toolchain) Forward(_ context.Context, _ domain.AndroidTarget, devicePort, hostPort int) error {
	t.Forwarded = append(t.Forwarded, [2]int{devicePort, hostPort})
	return t.ForwardErr
}

func (t *Toolchain) Unforward(_ context.Context, _ domain.AndroidTarget, hostPort int) error {
	t.Unforwarded = append(t.Unforwarded, hostPort)
	return nil
}

func (t *Toolchain) Avds(context.Context) ([]string, error) {
	t.AvdsCalled++
	return t.AvdsList, t.AvdsErr
}

func (t *Toolchain) StartEmulator(_ context.Context, avd string) (domain.AndroidTarget, error) {
	t.BootAvd = avd
	return t.Booted, t.BootErr
}
