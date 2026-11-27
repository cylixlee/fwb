package domain

import (
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
)

func TestDeviceSpecIDIsTheTarget(t *testing.T) {
	spec := DeviceSpec{Target: consts.TargetWindows}
	if got := spec.ID(); got != "windows" {
		t.Fatalf("ID() = %q, want windows", got)
	}
}

func TestDeviceSpecHooksCarryTheTarget(t *testing.T) {
	spec := DeviceSpec{Target: consts.TargetWindows, Exe: "/usr/bin/fwb"}
	hooks := spec.Hooks()

	for _, name := range []string{consts.HookPing, consts.HookUninstall, consts.HookInstall, consts.HookRunDebug} {
		command, ok := hooks[name]
		if !ok {
			t.Fatalf("missing %s hook", name)
		}
		if command[0] != spec.Exe {
			t.Errorf("%s starts with %q, want the executable", name, command[0])
		}
		if command[len(command)-1] == "" {
			t.Errorf("%s has an empty last argument", name)
		}
	}

	if got := hooks[consts.HookPing]; len(got) != 3 || got[1] != consts.HookPing || got[2] != "windows" {
		t.Errorf("ping hook = %q, want the subcommand and the target", got)
	}
	if got := hooks[consts.HookInstall]; len(got) != 5 || got[3] != consts.PlaceholderLocalPath {
		t.Errorf("install hook = %q, want localPath before appName", got)
	}
	if got := hooks[consts.HookRunDebug]; got[len(got)-1] != consts.PlaceholderEngineOptions {
		t.Errorf("runDebug hook = %q, want engineOptions last", got)
	}
}

func TestDeviceSpecHooksForwardPortsForAndroid(t *testing.T) {
	android := DeviceSpec{Target: consts.TargetAndroid, Exe: "/usr/bin/fwb"}
	forward, ok := android.Hooks()[consts.HookForwardPort]
	if !ok {
		t.Fatalf("android hooks = %v, want a forwardPort hook", android.Hooks())
	}
	want := []string{android.Exe, consts.CommandForward, "android", consts.PlaceholderDevicePort, consts.PlaceholderHostPort}
	if len(forward) != len(want) {
		t.Fatalf("forward = %q, want %q", forward, want)
	}
	for i := range want {
		if forward[i] != want[i] {
			t.Fatalf("forward = %q, want %q", forward, want)
		}
	}
	if got := android.ForwardPortSuccessRegex(); got != consts.ForwardSuccessMessage {
		t.Errorf("success regex = %q", got)
	}

	windows := DeviceSpec{Target: consts.TargetWindows}
	if _, ok := windows.Hooks()[consts.HookForwardPort]; ok {
		t.Error("the windows device forwards ports")
	}
	if got := windows.ForwardPortSuccessRegex(); got != "" {
		t.Errorf("windows success regex = %q, want none", got)
	}
}
