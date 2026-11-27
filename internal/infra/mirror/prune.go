package mirror

import (
	"context"
	"os"
	"path/filepath"
	"slices"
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
	used, ok := usedAt(path)
	if !ok {
		return true
	}
	return used.Before(deadline)
}

// Mirrors lists the project mirrors, newest use first.
func (f *factory) Mirrors(ctx context.Context) ([]domain.MirrorEntry, error) {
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
	var mirrors []domain.MirrorEntry
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), consts.HiddenPathPrefix) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		mirror := domain.MirrorEntry{Name: entry.Name(), Path: path}
		if used, ok := usedAt(path); ok {
			mirror.Used, mirror.HasUsed = used, true
		}
		mirrors = append(mirrors, mirror)
	}
	slices.SortFunc(mirrors, func(a, b domain.MirrorEntry) int {
		return b.Used.Compare(a.Used)
	})
	return mirrors, nil
}

// usedAt reads the last-used marker, falling back to the metadata directory.
// usedAt reads the last-used marker. The marker content is authoritative: a
// copied or restored mirror keeps its real age. Without a readable marker the
// metadata directory timestamp is the best guess.
func usedAt(path string) (time.Time, bool) {
	meta := filepath.Join(path, consts.MetaDirectoryName)
	if data, err := os.ReadFile(filepath.Join(meta, consts.UsedMarkerFileName)); err == nil {
		if used, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data))); err == nil {
			return used, true
		}
	}
	if info, err := os.Stat(meta); err == nil {
		return info.ModTime(), true
	}
	return time.Time{}, false
}
