package mirror

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/pkg/fsx"
)

// projectsDir is where every project mirror lives.
func (f *factory) projectsDir(ctx context.Context) (string, error) {
	root, err := f.Root(ctx)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, consts.ProjectsDirectoryName), nil
}

// RemoveAll deletes every project mirror.
func (f *factory) RemoveAll(ctx context.Context) ([]string, error) {
	dir, err := f.projectsDir(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var removed []string
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), consts.HiddenPathPrefix) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if err := fsx.RemoveTree(path); err != nil {
			return removed, domain.WrapError(consts.ErrorCodeProjectRemove, err, path)
		}
		removed = append(removed, path)
	}
	return removed, nil
}

// Prune deletes the mirrors that were not used within keep.
func (f *factory) Prune(ctx context.Context, keep time.Duration, except string) ([]string, error) {
	dir, err := f.projectsDir(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	deadline := time.Now().Add(-keep)
	var removed []string
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), consts.HiddenPathPrefix) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if path == except || !stale(path, deadline) {
			continue
		}
		if err := fsx.RemoveTree(path); err != nil {
			return removed, domain.WrapError(consts.ErrorCodeProjectRemove, err, path)
		}
		removed = append(removed, path)
	}
	return removed, nil
}

// stale reports whether a mirror was last used before deadline. A mirror with
// no marker is measured by the modification time of its metadata directory.
func stale(path string, deadline time.Time) bool {
	meta := filepath.Join(path, consts.MetaDirectoryName)
	used := meta
	if _, err := os.Stat(filepath.Join(meta, consts.UsedMarkerFileName)); err == nil {
		used = filepath.Join(meta, consts.UsedMarkerFileName)
	}
	info, err := os.Stat(used)
	if err != nil {
		return true
	}
	return info.ModTime().Before(deadline)
}
