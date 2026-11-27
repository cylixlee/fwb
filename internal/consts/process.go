package consts

import "time"

// Reaping the process tree of an aborted Windows command.
const (
	TaskKillExecutable  = "taskkill.exe"
	TaskKillTreeFlag    = "/T"
	TaskKillForceFlag   = "/F"
	TaskKillProcessFlag = "/PID"

	FallbackTaskKillPath = "/mnt/c/Windows/System32/taskkill.exe"
	ProcessWaitDelay     = 10 * time.Second
)
