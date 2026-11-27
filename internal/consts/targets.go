package consts

import "slices"

// Target is a platform fwb bridges WSL Flutter to. The target name doubles as
// the Flutter custom-device id, so it must stay stable across releases.
type Target string

// Bridged targets.
const (
	TargetWindows Target = "windows"
	TargetAndroid Target = "android"
)

// SupportedTargets lists the targets this binary can drive.
var SupportedTargets = []Target{TargetWindows, TargetAndroid}

// Supported reports whether fwb bridges this target.
func (t Target) Supported() bool { return slices.Contains(SupportedTargets, t) }

// SourceDirectory is the project directory that holds the target's native code.
func (t Target) SourceDirectory() string {
	if t == TargetAndroid {
		return AndroidDirectory
	}
	return WindowsDirectory
}
