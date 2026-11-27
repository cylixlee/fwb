package domain

import "github.com/cylixlee/fwb/internal/consts"

// DeviceSpec describes a registered Flutter custom device. One binary serves
// every bridged target, so each target is its own custom device.
type DeviceSpec struct {
	Target   consts.Target
	Label    string
	SDKName  string
	Platform string
	Exe      string
}

// ID is the custom-device id: the target name.
func (d DeviceSpec) ID() string { return string(d.Target) }

// Hooks returns the command lists for each custom-device hook. Every hook takes
// the target, so the same binary can serve several devices.
func (d DeviceSpec) Hooks() map[string][]string {
	target := string(d.Target)
	hooks := map[string][]string{
		consts.HookPing:      {d.Exe, consts.HookPing, target},
		consts.HookUninstall: {d.Exe, consts.HookUninstall, target, consts.PlaceholderAppName},
		consts.HookInstall:   {d.Exe, consts.HookInstall, target, consts.PlaceholderLocalPath, consts.PlaceholderAppName},
		consts.HookRunDebug:  {d.Exe, consts.CommandLaunch, target, consts.PlaceholderAppName, consts.PlaceholderEngineOptions},
	}
	if d.Target == consts.TargetAndroid {
		hooks[consts.HookForwardPort] = []string{
			d.Exe, consts.CommandForward, target, consts.PlaceholderDevicePort, consts.PlaceholderHostPort,
		}
	}
	return hooks
}

// ForwardPortSuccessRegex is the line the forward hook prints once the port is
// mapped. It is empty for targets that need no forwarding.
func (d DeviceSpec) ForwardPortSuccessRegex() string {
	if d.Target == consts.TargetAndroid {
		return consts.ForwardSuccessMessage
	}
	return ""
}

// DeviceNaming is the localized name of one bridged target. The interface layer
// supplies it because only it can translate catalog entries.
type DeviceNaming struct {
	Target  consts.Target
	Label   string
	SDKName string
}

// DeviceEntry is a custom device already present in Flutter's configuration.
type DeviceEntry struct {
	ID string
	// Exe is the executable the entry's hooks invoke; empty when they disagree.
	Exe string
}

// DeviceRegistration reports what a registration wrote and cleaned up.
type DeviceRegistration struct {
	Path    string
	Written []consts.Target
	Pruned  []string
	Enabled bool
}
