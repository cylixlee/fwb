package srv

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/cylixlee/fwb/internal/srv/test"
)

func TestStopSessionIgnoresMissingPID(t *testing.T) {
	host := test.NewHost()
	m := &test.Mirror{}

	stopSession(context.Background(), host, m)
	if len(host.Stopped) != 0 {
		t.Fatalf("stopped = %v, want nothing", host.Stopped)
	}
	if m.Clears != 0 {
		t.Errorf("ClearSession called %d times without a session", m.Clears)
	}
}

func TestStopSessionTerminatesRecordedPID(t *testing.T) {
	host := test.NewHost()
	m := &test.Mirror{PID: 4242, Session: true}

	stopSession(context.Background(), host, m)
	if len(host.Stopped) != 1 || host.Stopped[0] != 4242 {
		t.Fatalf("stopped = %v, want [4242]", host.Stopped)
	}
	if m.Session {
		t.Errorf("session file was not cleared")
	}
}

func TestStopSessionIgnoresCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	host := test.NewHost()
	stopSession(ctx, host, &test.Mirror{PID: 7, Session: true})
	if len(host.Stopped) != 1 {
		t.Fatalf("stopped = %v, want [7]", host.Stopped)
	}
	if host.StopCtxs[0] != nil {
		t.Errorf("the stop call inherited the canceled context: %v", host.StopCtxs[0])
	}
}

func TestLaunchStopsPreviousSessionBeforeStarting(t *testing.T) {
	f := newLaunchFixture(currentMirror())
	f.mirror.PID = 4242
	f.mirror.Session = true

	if err := f.launch(""); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	if len(f.host.Stopped) != 1 || f.host.Stopped[0] != 4242 {
		t.Fatalf("stopped = %v, want [4242]", f.host.Stopped)
	}
	if len(f.host.Runs) != 1 {
		t.Errorf("ran %d times, want 1", len(f.host.Runs))
	}
}

func TestLaunchStopsAppWhenRunFails(t *testing.T) {
	f := newLaunchFixture(currentMirror())
	f.mirror.PID = 4242
	f.mirror.Session = true
	f.host.RunErr = test.ErrInjected

	if err := f.launch(""); err == nil {
		t.Fatal("Launch() succeeded, want error")
	}
	if len(f.host.Stopped) == 0 {
		t.Fatal("the session was not stopped after the app failed")
	}
	if f.mirror.Session {
		t.Errorf("session file was not cleared")
	}
}

func TestHookContextStopsWhenTheToolClosesStdin(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer reader.Close()
	restore := os.Stdin
	os.Stdin = reader
	defer func() { os.Stdin = restore }()

	ctx, cancel := hookContext(context.Background())
	defer cancel()
	select {
	case <-ctx.Done():
		t.Fatal("cancelled before the tool went away")
	case <-time.After(50 * time.Millisecond):
	}

	writer.Close()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("not cancelled after stdin closed")
	}
}

func TestHookContextIgnoresACharDevice(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}
	defer devNull.Close()
	restore := os.Stdin
	os.Stdin = devNull
	defer func() { os.Stdin = restore }()

	ctx, cancel := hookContext(context.Background())
	defer cancel()
	select {
	case <-ctx.Done():
		t.Fatal("a hand-started hook was cancelled")
	case <-time.After(100 * time.Millisecond):
	}
}
