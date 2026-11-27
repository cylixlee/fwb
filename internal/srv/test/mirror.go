package test

import (
	"context"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// Factory is an in-memory domain.ProjectMirrorFactory returning a fixed mirror.
type Factory struct {
	Mirror        domain.ProjectMirror
	CurrentErr    error
	RootDir       string
	RootErr       error
	Targets       []consts.Target
	ProjectDir    string
	ForErr        error
	AllRemoved    []string
	RemoveAllErr  error
	StaleRemoved  []string
	PruneErr      error
	PrunedKeep    time.Duration
	PrunedExcept  string
	PruneCalls    int
	MirrorEntries []domain.MirrorEntry
	MirrorsErr    error
	ProjectErr    error
}

func (f *Factory) For(_ context.Context, p domain.Project, target consts.Target) (domain.ProjectMirror, error) {
	f.Targets = append(f.Targets, target)
	if f.ForErr != nil {
		return nil, f.ForErr
	}
	return f.Mirror, nil
}

func (f *Factory) Project(context.Context) (domain.Project, error) {
	if f.ProjectErr != nil {
		return domain.Project{}, f.ProjectErr
	}
	return domain.NewProject(f.ProjectDir), nil
}

func (f *Factory) Current(_ context.Context, target consts.Target) (domain.ProjectMirror, error) {
	f.Targets = append(f.Targets, target)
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
	Log      string
	PID      int
	Session  bool
	Clears   int
	Touches  int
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
func (m *Mirror) Locate(string) (domain.BuildArtifact, error) {
	if len(m.Locations) == 0 {
		return domain.BuildArtifact{}, nil
	}
	i := m.LocateCalls
	if i >= len(m.Locations) {
		i = len(m.Locations) - 1
	}
	m.LocateCalls++
	location := m.Locations[i]
	return domain.BuildArtifact{Dir: location.Dir, Path: location.Exe}, location.Err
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

// LogFile is where the fake mirror keeps the device log.
func (m *Mirror) LogFile() string { return m.Log }

// Touch records a use of the fake mirror.
func (m *Mirror) Touch() error {
	m.Touches++
	return nil
}

// RemoveAll pretends to delete every project mirror.
func (f *Factory) RemoveAll(context.Context) ([]string, error) {
	return f.AllRemoved, f.RemoveAllErr
}

// Prune pretends to delete the unused project mirrors.
func (f *Factory) Prune(_ context.Context, keep time.Duration, except string) ([]string, error) {
	f.PrunedKeep, f.PrunedExcept = keep, except
	f.PruneCalls++
	return f.StaleRemoved, f.PruneErr
}

// Mirrors reports the fake project mirrors.
func (f *Factory) Mirrors(context.Context) ([]domain.MirrorEntry, error) {
	return f.MirrorEntries, f.MirrorsErr
}
