package powershell

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"sync"

	"github.com/cylixlee/fwb/internal/consts"
)

var (
	taskKillOnce sync.Once
	taskKillPath string
)

// lookTaskKill finds taskkill.exe, which lives next to PowerShell.
func lookTaskKill() string {
	taskKillOnce.Do(func() {
		if p, err := exec.LookPath(consts.TaskKillExecutable); err == nil {
			taskKillPath = p
			return
		}
		if st, err := os.Stat(consts.FallbackTaskKillPath); err == nil && !st.IsDir() {
			taskKillPath = consts.FallbackTaskKillPath
		}
	})
	return taskKillPath
}

// commandContext runs exe so that cancelling ctx also terminates the Windows
// processes it started. An aborted `flutter build` otherwise leaves flutter,
// dart and gradle running, and those keep mirror files locked.
func commandContext(ctx context.Context, exe string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.WaitDelay = consts.ProcessWaitDelay
	cmd.Cancel = func() error {
		if taskKill := lookTaskKill(); taskKill != "" {
			kill := exec.Command(taskKill,
				consts.TaskKillTreeFlag,
				consts.TaskKillForceFlag,
				consts.TaskKillProcessFlag,
				strconv.Itoa(cmd.Process.Pid),
			)
			if err := kill.Run(); err == nil {
				return nil
			}
		}
		return cmd.Process.Kill()
	}
	return cmd
}
