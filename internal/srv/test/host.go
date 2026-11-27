package test

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// Drive is the prefix ToWindows uses, as if wslpath had run on Windows.
const Drive = "C:"

// Host is an in-memory domain.WindowsHost that never touches Windows.
type Host struct {
	AvailableErr error

	InfoText string
	InfoErr  error

	Environment domain.WindowsEnvironment
	EnvErr      error

	IsMirrored  bool
	MirrorFile  string
	MirroredErr error

	Drive        string
	ToWindowsErr error
	ToWSLErr     error
	ToWSLPath    string

	Reported     domain.FlutterVersion
	VersionErr   error
	VersionReads int

	ExtractErr        error
	Extracts          int
	ExtractCreatesBat bool

	BuildErr error
	Builds   []domain.WindowsBuildRequest

	RunErr  error
	Runs    []domain.WindowsRunRequest
	RunCtxs []error

	StopErr  error
	Stopped  []int
	StopCtxs []error
}

// NewHost returns a Host that translates paths to the C: drive.
func NewHost() *Host { return &Host{Drive: Drive} }

func (h *Host) Available() error { return h.AvailableErr }

func (h *Host) Info(context.Context) (string, error) { return h.InfoText, h.InfoErr }

func (h *Host) Env(context.Context) (domain.WindowsEnvironment, error) {
	return h.Environment, h.EnvErr
}

func (h *Host) Mirrored(context.Context) (bool, string, error) {
	return h.IsMirrored, h.MirrorFile, h.MirroredErr
}

func (h *Host) ToWindows(_ context.Context, path string) (string, error) {
	if h.ToWindowsErr != nil {
		return "", h.ToWindowsErr
	}
	return h.Drive + path, nil
}

func (h *Host) ToWSL(_ context.Context, path string) (string, error) {
	if h.ToWSLErr != nil {
		return "", h.ToWSLErr
	}
	if h.ToWSLPath != "" {
		return h.ToWSLPath, nil
	}
	return path, nil
}

func (h *Host) FlutterVersion(context.Context, string) (domain.FlutterVersion, error) {
	h.VersionReads++
	return h.Reported, h.VersionErr
}

// Extract creates <dest>/flutter/bin/flutter.bat when ExtractCreatesBat is set,
// mimicking what a real archive leaves behind.
func (h *Host) Extract(_ context.Context, zipWSL, destWSL string) error {
	h.Extracts++
	if h.ExtractErr != nil {
		return h.ExtractErr
	}
	if !h.ExtractCreatesBat {
		return nil
	}
	bat := domain.WindowsSDK{
		Root:        destWSL,
		FlutterRoot: filepath.Join(destWSL, consts.FlutterSDKInnerDirName),
	}.FlutterBat()
	if err := os.MkdirAll(filepath.Dir(bat), consts.DirectoryPermissions); err != nil {
		return err
	}
	return os.WriteFile(bat, nil, consts.FilePermissions)
}

func (h *Host) Build(_ context.Context, req domain.WindowsBuildRequest, _, _ io.Writer) error {
	h.Builds = append(h.Builds, req)
	return h.BuildErr
}

func (h *Host) Run(ctx context.Context, req domain.WindowsRunRequest, _, _ io.Writer) error {
	h.Runs = append(h.Runs, req)
	h.RunCtxs = append(h.RunCtxs, ctx.Err())
	return h.RunErr
}

func (h *Host) Stop(ctx context.Context, pid int) error {
	h.Stopped = append(h.Stopped, pid)
	h.StopCtxs = append(h.StopCtxs, ctx.Err())
	return h.StopErr
}
