package domain

import "time"

// BuildState is the persisted result of the last build of one target.
type BuildState struct {
	Fingerprint    string
	EngineRevision string
	BuildDir       string
	Artifact       string
	BuiltAt        time.Time
}
