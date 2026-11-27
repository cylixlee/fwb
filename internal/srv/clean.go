package srv

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// Cleaner deletes the Windows-side state fwb keeps for projects.
type Cleaner struct {
	mirrors domain.ProjectMirrorFactory
}

// NewCleaner wires the clean use case.
func NewCleaner(mirrors domain.ProjectMirrorFactory) *Cleaner {
	return &Cleaner{mirrors: mirrors}
}

// CleanOptions selects what `fwb clean` removes.
type CleanOptions struct {
	// All removes every project mirror instead of the current one, so clean
	// works outside a project too.
	All bool
	// WithSDK also removes the downloaded Windows SDKs.
	WithSDK bool
}

// CleanReport is what a clean run removed.
type CleanReport struct {
	Mirrors []string
	SDK     string
}

// Clean removes the Windows-side cache.
func (c *Cleaner) Clean(ctx context.Context, opts CleanOptions) (CleanReport, error) {
	var report CleanReport
	if opts.All {
		mirrors, err := c.mirrors.RemoveAll(ctx)
		report.Mirrors = mirrors
		if err != nil {
			return report, err
		}
	} else {
		// Every target shares one mirror directory, so clean must not require the
		// sources of a particular target.
		p, err := c.mirrors.Project(ctx)
		if err != nil {
			return report, err
		}
		m, err := c.mirrors.For(ctx, p, consts.TargetWindows)
		if err != nil {
			return report, err
		}
		if err := m.Remove(); err != nil {
			return report, err
		}
		report.Mirrors = []string{m.Path()}
	}
	if !opts.WithSDK {
		return report, nil
	}
	root, err := c.mirrors.Root(ctx)
	if err != nil {
		return report, err
	}
	report.SDK = filepath.Join(root, consts.SDKDirectoryName)
	if err := os.RemoveAll(report.SDK); err != nil {
		return report, err
	}
	return report, nil
}

// mirrorKeep is how long an unused project mirror survives. Zero disables the
// cleanup.
func mirrorKeep(cfg domain.ConfigStore) time.Duration {
	days := consts.DefaultMirrorKeepDays
	if raw := strings.TrimSpace(cfg.Get(consts.ConfigKeyMirrorKeepDays)); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			days = parsed
		}
	}
	return time.Duration(days) * consts.HoursPerDay * time.Hour
}

// pruneStale drops the project mirrors nobody used for a while. It is best
// effort: bookkeeping must never break a launch.
func pruneStale(ctx context.Context, cfg domain.ConfigStore, mirrors domain.ProjectMirrorFactory, current string, rep domain.EventReporter) {
	keep := mirrorKeep(cfg)
	if keep <= 0 {
		return
	}
	removed, err := mirrors.Prune(ctx, keep, current)
	if err != nil || len(removed) == 0 {
		return
	}
	rep.Event(consts.EventMirrorPruned, len(removed))
}
