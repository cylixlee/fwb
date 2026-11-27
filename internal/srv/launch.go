package srv

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// Launcher builds a target when its native inputs changed and streams the app.
type Launcher struct {
	cfg     domain.ConfigStore
	host    domain.WindowsHost
	flutter domain.WSLFlutterCLI
	mirrors domain.ProjectMirrorFactory
	sdks    domain.SDKProvider
	android domain.AndroidToolchain
}

// NewLauncher wires the launch use case.
func NewLauncher(
	cfg domain.ConfigStore,
	host domain.WindowsHost,
	flutter domain.WSLFlutterCLI,
	mirrors domain.ProjectMirrorFactory,
	sdks domain.SDKProvider,
	android domain.AndroidToolchain,
) *Launcher {
	return &Launcher{cfg: cfg, host: host, flutter: flutter, mirrors: mirrors, sdks: sdks, android: android}
}

// Launch deploys the prepared target, starts the app and streams its logs.
func (l *Launcher) Launch(ctx context.Context, target consts.Target, engineOptions string, out io.Writer, rep domain.EventReporter) error {
	ctx, cancel := hookContext(ctx)
	defer cancel()

	switch target {
	case consts.TargetWindows:
		return l.launchWindows(ctx, engineOptions, out, rep)
	case consts.TargetAndroid:
		return l.launchAndroid(ctx, engineOptions, out, rep)
	default:
		return unsupportedTarget(target)
	}
}

// launchWindows merges the staged bundle, then starts the native runner.
func (l *Launcher) launchWindows(ctx context.Context, engineOptions string, out io.Writer, rep domain.EventReporter) (err error) {
	p, err := l.prepare(ctx, consts.TargetWindows, out, rep)
	if err != nil {
		return err
	}
	if err := p.mirror.Merge(p.artifact.Dir); err != nil {
		return err
	}
	stopSession(ctx, l.host, p.mirror)

	rep.Event(consts.EventLaunchStarting, filepath.Base(p.artifact.Path))
	// The runner records its pid in the session file: stop the app when the log
	// stream fails, otherwise drop the stale session.
	defer func() {
		if err != nil {
			stopSession(ctx, l.host, p.mirror)
			return
		}
		p.mirror.ClearSession()
	}()
	return l.host.Run(ctx, domain.RunRequest{
		Exe:         p.artifact.Path,
		Dir:         p.artifact.Dir,
		SessionFile: p.mirror.SessionFile(),
		Switches:    domain.ParseEngineSwitches(engineOptions),
	}, out, out)
}

// pubCache is the Windows pub cache used by the native build.
func (l *Launcher) pubCache(ctx context.Context) (string, error) {
	if v := strings.TrimSpace(l.cfg.Get(consts.ConfigKeyWindowsPubCache)); v != "" {
		if strings.HasPrefix(v, consts.WSLPathPrefix) {
			return l.host.ToWindows(ctx, v)
		}
		return v, nil
	}
	root, err := l.mirrors.Root(ctx)
	if err != nil {
		return "", err
	}
	return l.host.ToWindows(ctx, filepath.Join(root, consts.PubCacheDirectoryName))
}

// launchAndroid installs the apk, starts it with the engine switches as intent
// extras and streams the device log. The Flutter tool finds the VM service in
// that stream and forwards the port through the forward hook.
func (l *Launcher) launchAndroid(ctx context.Context, engineOptions string, out io.Writer, rep domain.EventReporter) error {
	p, err := l.prepare(ctx, consts.TargetAndroid, out, rep)
	if err != nil {
		return err
	}
	apk, err := l.host.ToWindows(ctx, p.artifact.Path)
	if err != nil {
		return err
	}
	target, err := pickAndroidTarget(ctx, l.cfg, l.android, rep)
	if err != nil {
		return err
	}
	app, err := l.android.App(ctx, apk)
	if err != nil {
		return err
	}
	rep.Event(consts.EventAndroidInstalling, app.Package)
	if err := l.android.Install(ctx, target, apk); err != nil {
		return err
	}
	extras := domain.IntentExtras(domain.ParseEngineSwitches(engineOptions))
	rep.Event(consts.EventAndroidStarting, target.Serial)
	if err := l.android.Start(ctx, target, app, extras); err != nil {
		return err
	}
	defer stopAndroid(ctx, l.android, target, app.Package)

	// The whole device log is noise for the Flutter tool, so it goes to a file and
	// only the VM service banner is forwarded: the tool needs that line to attach
	// and to hand the port to the forward hook.
	logPath := p.mirror.LogFile()
	logFile, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer func() { _ = logFile.Close() }()
	rep.Event(consts.EventAndroidLog, logPath)

	return l.android.Logs(ctx, target, app, func(line string) {
		_, _ = fmt.Fprintln(logFile, line)
		if strings.Contains(line, consts.VMServiceBanner) {
			fmt.Fprintln(out, line)
		}
	})
}
