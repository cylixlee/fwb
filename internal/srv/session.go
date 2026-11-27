package srv

import (
	"context"
	"io"
	"os"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// stopSession terminates the app whose pid the runner recorded in m, then
// clears the session file. Failures are ignored: the process may be gone.
func stopSession(ctx context.Context, host domain.WindowsHost, m domain.ProjectMirror) {
	pid, ok := m.SessionPID()
	if !ok {
		return
	}
	defer m.ClearSession()
	// The launch context is already canceled when Flutter quits the hook.
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), consts.StopTimeout)
	defer cancel()
	host.Stop(stopCtx, pid)
}

// stopAndroid force-stops the app once the session ends. The launch context is
// already canceled at that point, so the call keeps its own deadline.
func stopAndroid(ctx context.Context, toolchain domain.AndroidToolchain, target domain.AndroidTarget, pkg string) {
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), consts.StopTimeout)
	defer cancel()
	_ = toolchain.Stop(stopCtx, target, pkg)
}

// hookContext cancels when the Flutter tool that started this hook dies. The
// tool keeps the hook's stdin open for the whole session, so EOF means the
// session is over and work must stop. A terminal or /dev/null stdin is ignored,
// because then this binary was started by hand.
func hookContext(ctx context.Context) (context.Context, context.CancelFunc) {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return context.WithCancel(ctx)
	}
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		cancel()
	}()
	return ctx, cancel
}
