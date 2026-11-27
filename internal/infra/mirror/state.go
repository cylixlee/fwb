package mirror

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/pkg/fsx"
)

func (m *projectMirror) LoadState() (domain.BuildState, error) {
	var st domain.BuildState
	data, err := os.ReadFile(m.stateFile())
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	var raw struct {
		Fingerprint    string    `json:"fingerprint"`
		EngineRevision string    `json:"engineRevision"`
		BuildDir       string    `json:"buildDir"`
		Artifact       string    `json:"artifact"`
		BuiltAt        time.Time `json:"builtAt"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return st, err
	}
	return domain.BuildState{
		Fingerprint:    raw.Fingerprint,
		EngineRevision: raw.EngineRevision,
		BuildDir:       raw.BuildDir,
		Artifact:       raw.Artifact,
		BuiltAt:        raw.BuiltAt,
	}, nil
}

func (m *projectMirror) SaveState(st domain.BuildState) error {
	if err := os.MkdirAll(m.metaDir(), consts.DirectoryPermissions); err != nil {
		return err
	}
	payload := map[string]any{
		consts.JSONFingerprint:    st.Fingerprint,
		consts.JSONEngineRevision: st.EngineRevision,
		consts.JSONBuildDir:       st.BuildDir,
		consts.JSONArtifact:       st.Artifact,
		consts.JSONBuiltAt:        st.BuiltAt,
	}
	return fsx.WriteJSONAtomic(m.stateFile(), payload, consts.FilePermissions)
}

// Remove deletes the mirror. Windows keeps build files locked for a moment, so
// removal is retried and a persistent lock is reported.
func (m *projectMirror) Remove() error {
	if err := fsx.RemoveTree(m.root); err != nil {
		return domain.WrapError(consts.ErrorCodeProjectRemove, err, m.root)
	}
	return nil
}

// Touch records when the mirror was last used.
func (m *projectMirror) Touch() error {
	if err := os.MkdirAll(m.metaDir(), consts.DirectoryPermissions); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return os.WriteFile(filepath.Join(m.metaDir(), consts.UsedMarkerFileName),
		[]byte(now), consts.FilePermissions)
}
