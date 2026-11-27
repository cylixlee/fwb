package android

import (
	"context"
	"io"
	"slices"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// fakeStream records the logcat command line fwb would run.
type fakeStream struct {
	exe  string
	args []string
	err  error
}

func (f *fakeStream) run(_ context.Context, exe string, _ io.Writer, args ...string) error {
	f.exe, f.args = exe, args
	return f.err
}

// collectLines is the onLine callback used by the tests.
func collectLines(lines *[]string) func(string) {
	return func(line string) { *lines = append(*lines, line) }
}

func TestLogsFiltersByTheAppPid(t *testing.T) {
	adb := &fakeADB{out: "1234\n"}
	stream := &fakeStream{}
	tool := newToolchain(domain.AndroidSDK{ADB: "/adb"}, nil, adb)
	tool.stream = stream.run

	var lines []string
	if err := tool.Logs(context.Background(), probeTarget(), probeApp(), collectLines(&lines)); err != nil {
		t.Fatalf("Logs() error = %v", err)
	}
	if !slices.Contains(adb.args, consts.ADBPidOfCommand) || !slices.Contains(adb.args, "com.example.app") {
		t.Fatalf("adb args = %q, want a pidof query", adb.args)
	}
	if !slices.Contains(stream.args, consts.LogcatPidFlag+"1234") {
		t.Fatalf("logcat args = %q, want the app pid filter", stream.args)
	}
	// -s is both adb's serial flag and logcat's tag filter, so look for the tag.
	if slices.Contains(stream.args, consts.LogcatFlutter) {
		t.Errorf("logcat args = %q, want no tag filter when the pid is known", stream.args)
	}
}

func TestLogsFallsBackToTheFlutterTag(t *testing.T) {
	adb := &fakeADB{out: ""}
	stream := &fakeStream{}
	tool := newToolchain(domain.AndroidSDK{ADB: "/adb"}, nil, adb)
	tool.stream = stream.run
	tool.pidWait = 0

	var lines []string
	if err := tool.Logs(context.Background(), probeTarget(), probeApp(), collectLines(&lines)); err != nil {
		t.Fatalf("Logs() error = %v", err)
	}
	if !slices.Contains(stream.args, consts.LogcatTagFlag) || !slices.Contains(stream.args, consts.LogcatFlutter) {
		t.Fatalf("logcat args = %q, want the flutter tag filter", stream.args)
	}
	if !slices.Contains(stream.args, consts.LogcatSinceFlag) {
		t.Errorf("logcat args = %q, want a resume timestamp", stream.args)
	}
}

func TestLogsRetriesWithoutThePidWhenFilteringFails(t *testing.T) {
	adb := &fakeADB{out: "1234\n"}
	calls := 0
	stream := &fakeStream{err: errFake}
	tool := newToolchain(domain.AndroidSDK{ADB: "/adb"}, nil, adb)
	tool.stream = func(ctx context.Context, exe string, out io.Writer, args ...string) error {
		calls++
		if calls > 1 {
			return nil
		}
		return stream.run(ctx, exe, out, args...)
	}

	var lines []string
	if err := tool.Logs(context.Background(), probeTarget(), probeApp(), collectLines(&lines)); err != nil {
		t.Fatalf("Logs() error = %v", err)
	}
	if calls != 2 {
		t.Fatalf("streamed %d times, want the pid attempt and the tag fallback", calls)
	}
}

func TestLineWriterSplitsChunks(t *testing.T) {
	var lines []string
	writer := &lineWriter{onLine: collectLines(&lines)}

	for _, chunk := range []string{"first", " line\nsec", "ond\nthird"} {
		if _, err := writer.Write([]byte(chunk)); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
	}
	if len(lines) != 2 || lines[0] != "first line" || lines[1] != "second" {
		t.Fatalf("lines = %q, want the two complete lines", lines)
	}
}

func probeTarget() domain.AndroidTarget {
	return domain.AndroidTarget{Serial: "emulator-5554", Authorized: true, Online: true}
}

func probeApp() domain.AndroidApp {
	return domain.AndroidApp{Package: "com.example.app", Activity: "com.example.app.MainActivity"}
}
