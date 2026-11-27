package android

import (
	"bytes"
	"context"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// Logs reports the log of the app process line by line. The Flutter tool shows
// whatever reaches stdout, so the caller decides what to do with each line: the
// whole log belongs in a file, only the VM service banner goes to the tool.
func (t *toolchain) Logs(ctx context.Context, target domain.AndroidTarget, app domain.AndroidApp, onLine func(string)) error {
	sdk, err := t.Locate(ctx)
	if err != nil {
		return err
	}
	lines := &lineWriter{onLine: onLine}
	prefix := []string{consts.ADBDeviceFlag, target.Serial}
	format := []string{consts.ADBLogcatCommand, consts.LogcatFormatFlag, consts.LogcatFormatTime}

	if pid := t.pidOf(ctx, sdk, target, app.Package); pid != "" {
		args := append(append(prefix, format...), consts.LogcatPidFlag+pid)
		if err := t.stream(ctx, sdk.ADB, lines, args...); err == nil {
			return nil
		}
	}

	// Older devices reject --pid, and a very early crash has no pid at all.
	args := append(append(prefix, format...),
		consts.LogcatSinceFlag, t.lastTimestamp(ctx, sdk, target),
		consts.LogcatTagFlag, consts.LogcatFlutter,
	)
	return t.stream(ctx, sdk.ADB, lines, args...)
}

// pidOf reports the pid of packageName, waiting briefly for the app to appear.
func (t *toolchain) pidOf(ctx context.Context, sdk domain.AndroidSDK, target domain.AndroidTarget, packageName string) string {
	deadline := time.Now().Add(t.pidWait)
	for {
		out, err := t.adb(ctx, sdk, target, consts.ADBShellCommand, consts.ADBPidOfCommand, packageName)
		if err == nil {
			if pid := firstField(out); pid != "" {
				return pid
			}
		}
		if time.Now().After(deadline) {
			return ""
		}
		select {
		case <-ctx.Done():
			return ""
		case <-time.After(consts.PidPoll):
		}
	}
}

// lineWriter splits a byte stream into lines.
type lineWriter struct {
	onLine func(string)
	buffer []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.buffer = append(w.buffer, p...)
	for {
		end := bytes.IndexByte(w.buffer, consts.LineFeedByte)
		if end < 0 {
			return len(p), nil
		}
		w.onLine(string(w.buffer[:end]))
		w.buffer = w.buffer[end+1:]
	}
}
