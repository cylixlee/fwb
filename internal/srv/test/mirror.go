package test

import (
	"context"

	"github.com/cylixlee/fwb/internal/domain"
)

// Factory is an in-memory domain.ProjectMirrorFactory returning a fixed mirror.
type Factory struct {
	Mirror     domain.ProjectMirror
	CurrentErr error
	RootDir    string
	RootErr    error
}

func (f *Factory) Current(context.Context) (domain.ProjectMirror, error) {
	if f.CurrentErr != nil {
		return nil, f.CurrentErr
	}
	return f.Mirror, nil
}

func (f *Factory) Root(context.Context) (string, error) { return f.RootDir, f.RootErr }

// Location is one answer of Mirror.Locate.
type Location struct {
	Dir string
	Exe string
	Err error
}

// Mirror is an in-memory domain.ProjectMirror.
type Mirror struct {
	Dir      string
	File     string
	PID      int
	Session  bool
	Clears   int
	Staged   string
	StageErr error

	Syncs   int
	SyncErr error

	Digest         string
	FingerprintErr error

	Locations   []Location
	LocateCalls int

	MergeDir string
	Merges   int
	MergeErr error

	State    domain.BuildState
	StateErr error
	Saved    []domain.BuildState
	SaveErr  error

	Removed   bool
	RemoveErr error
}

func (m *Mirror) Path() string { return m.Dir }

func (m *Mirror) SessionFile() string { return m.File }

func (m *Mirror) SessionPID() (int, bool) { return m.PID, m.Session }

func (m *Mirror) ClearSession() {
	m.Clears++
	m.Session = false
}

func (m *Mirror) Stage(localPath string) error {
	m.Staged = localPath
	return m.StageErr
}

func (m *Mirror) Sync() error {
	m.Syncs++
	return m.SyncErr
}

func (m *Mirror) Fingerprint(string) (string, error) { return m.Digest, m.FingerprintErr }

// Locate answers with the next Location and repeats the last one afterwards.
func (m *Mirror) Locate(string) (string, string, error) {
	if len(m.Locations) == 0 {
		return "", "", nil
	}
	i := m.LocateCalls
	if i >= len(m.Locations) {
		i = len(m.Locations) - 1
	}
	m.LocateCalls++
	location := m.Locations[i]
	return location.Dir, location.Exe, location.Err
}

func (m *Mirror) Merge(buildDir string) error {
	m.Merges++
	m.MergeDir = buildDir
	return m.MergeErr
}

func (m *Mirror) LoadState() (domain.BuildState, error) { return m.State, m.StateErr }

func (m *Mirror) SaveState(state domain.BuildState) error {
	m.Saved = append(m.Saved, state)
	return m.SaveErr
}

func (m *Mirror) Remove() error {
	m.Removed = true
	return m.RemoveErr
}
