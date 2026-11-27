package srv

import (
	"context"
	"io"
	"os"
	"strings"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// preparation is one target ready to run: its mirror, its build output and the
// Flutter version it was built for.
type preparation struct {
	mirror   domain.ProjectMirror
	artifact domain.BuildArtifact
	version  domain.FlutterVersion
}

// Build prepares target and returns its build output, building when the native
// inputs changed. It is what `fwb build` exposes.
func (l *Launcher) Build(ctx context.Context, target consts.Target, out io.Writer, rep domain.EventReporter) (domain.BuildArtifact, error) {
	p, err := l.prepare(ctx, target, out, rep)
	if err != nil {
		return domain.BuildArtifact{}, err
	}
	return p.artifact, nil
}

// prepare resolves the Windows SDK matching WSL, compares the fingerprint with
// the last build and rebuilds when the native inputs moved.
func (l *Launcher) prepare(ctx context.Context, target consts.Target, out io.Writer, rep domain.EventReporter) (*preparation, error) {
	m, err := l.mirrors.Current(ctx, target)
	if err != nil {
		return nil, err
	}
	// Bookkeeping: mark this project as used and drop the mirrors of projects
	// nobody touched for a while. Neither failure may break the launch.
	_ = m.Touch()
	pruneStale(ctx, l.cfg, l.mirrors, m.Path(), rep)
	want, err := l.flutter.Version(ctx)
	if err != nil {
		return nil, err
	}
	rep.Event(consts.EventLaunchWSLVersion, want.Framework, want.ShortEngine())

	windowsSDK, err := l.sdks.Ensure(ctx, want, rep)
	if err != nil {
		return nil, err
	}
	// Keep the SDK that WSL is using and drop the ones left by earlier versions.
	if removed, err := l.sdks.Prune(ctx, want); err == nil && len(removed) > 0 {
		rep.Event(consts.EventSDKPruned, len(removed))
	}
	fingerprint, err := m.Fingerprint(want.EngineRevision)
	if err != nil {
		return nil, err
	}
	state, err := m.LoadState()
	if err != nil {
		return nil, err
	}
	artifact, locateErr := m.Locate(buildMode)
	needsBuild := locateErr != nil ||
		state.Fingerprint != fingerprint ||
		state.EngineRevision != want.EngineRevision ||
		state.Artifact != artifact.Path
	if !needsBuild {
		return &preparation{mirror: m, artifact: artifact, version: want}, nil
	}

	rep.Event(consts.EventLaunchPreparingBuild)
	if err := m.Sync(); err != nil {
		return nil, err
	}
	req, err := l.buildRequest(ctx, target, windowsSDK, m)
	if err != nil {
		return nil, err
	}
	if err := l.host.Build(ctx, req, out, out); err != nil {
		return nil, domain.WrapError(consts.ErrorCodeBuildFailed, err, string(target))
	}
	if artifact, err = m.Locate(buildMode); err != nil {
		return nil, err
	}
	state = domain.BuildState{
		Fingerprint:    fingerprint,
		EngineRevision: want.EngineRevision,
		BuildDir:       artifact.Dir,
		Artifact:       artifact.Path,
		BuiltAt:        time.Now(),
	}
	if err := m.SaveState(state); err != nil {
		return nil, err
	}
	return &preparation{mirror: m, artifact: artifact, version: want}, nil
}

// buildMode is the mode fwb always builds and runs.
const buildMode = consts.DebugBuildMode

// buildRequest assembles the flutter command line for one target.
func (l *Launcher) buildRequest(ctx context.Context, target consts.Target, windowsSDK *domain.WindowsSDK, m domain.ProjectMirror) (domain.BuildRequest, error) {
	bat, err := l.host.ToWindows(ctx, windowsSDK.FlutterBat())
	if err != nil {
		return domain.BuildRequest{}, err
	}
	pubCache, err := l.pubCache(ctx)
	if err != nil {
		return domain.BuildRequest{}, err
	}
	env := map[string]string{
		consts.EnvPubCache:              pubCache,
		consts.EnvPubHostedURL:          os.Getenv(consts.EnvPubHostedURL),
		consts.EnvFlutterStorageBaseURL: os.Getenv(consts.EnvFlutterStorageBaseURL),
	}
	return domain.BuildRequest{
		FlutterBat: bat,
		Mirror:     m.Path(),
		Args:       buildArgs(target),
		Env:        env,
	}, nil
}

// buildArgs is the flutter command line of one target.
func buildArgs(target consts.Target) []string {
	command := consts.FlutterWindowsBuildArgs
	if target == consts.TargetAndroid {
		command = consts.FlutterAndroidBuildArgs
	}
	return strings.Fields(command)
}
