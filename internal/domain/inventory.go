package domain

import "time"

// MirrorEntry is one project mirror on the Windows side.
type MirrorEntry struct {
	Name string
	Path string
	// Used is when the mirror was last used; HasUsed is false for mirrors that
	// predate the marker.
	Used    time.Time
	HasUsed bool
}

// SDKEntry is one cached Windows Flutter SDK.
type SDKEntry struct {
	Name    string
	Version FlutterVersion
	Path    string
}

// Inventory is the cache fwb keeps on this machine.
type Inventory struct {
	Root        string
	KeepMirrors time.Duration
	SDKs        []SDKEntry
	// SDKInUse is the name of the SDK matching the WSL Flutter version, empty
	// when that version cannot be read.
	SDKInUse string
	Projects []MirrorEntry
	// CurrentPath is the mirror of the project in the working directory, empty
	// outside a project.
	CurrentPath string
	PubCache    string
}
