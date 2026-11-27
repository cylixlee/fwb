package mirror

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/pkg/fsx"
)

// Locate returns the build output of this target in the given build mode.
func (m *projectMirror) Locate(mode string) (domain.BuildArtifact, error) {
	if m.target == consts.TargetAndroid {
		return m.locateAPK()
	}
	return m.locateRunner(mode)
}

func (m *projectMirror) locateRunner(mode string) (domain.BuildArtifact, error) {
	pattern := filepath.Join(m.root, consts.BuildDirectory, consts.WindowsDirectory, consts.GlobWildcard, consts.RunnerDirectory, mode)
	matches, _ := filepath.Glob(pattern)
	sort.Strings(matches)
	for _, match := range slices.Backward(matches) {
		if exe := fsx.FindExecutable(match, m.binaryName(), consts.ExeSuffix); exe != "" {
			return domain.BuildArtifact{Dir: match, Path: exe}, nil
		}
	}
	return domain.BuildArtifact{}, domain.NewError(consts.ErrorCodeProjectNoBuild, pattern)
}

// locateAPK returns the debug package, falling back to the newest apk.
func (m *projectMirror) locateAPK() (domain.BuildArtifact, error) {
	dir := filepath.Join(m.root, consts.BuildDirectory, consts.FlutterAppBuildDirectory,
		consts.FlutterOutputsDirectory, consts.FlutterAPKDirectory)
	preferred := filepath.Join(dir, consts.DebugAPKFileName)
	if _, err := os.Stat(preferred); err == nil {
		return domain.BuildArtifact{Dir: dir, Path: preferred}, nil
	}
	matches, _ := filepath.Glob(filepath.Join(dir, consts.GlobWildcard+consts.APKSuffix))
	sort.Strings(matches)
	if len(matches) > 0 {
		return domain.BuildArtifact{Dir: dir, Path: matches[len(matches)-1]}, nil
	}
	return domain.BuildArtifact{}, domain.NewError(consts.ErrorCodeProjectNoBuild, dir)
}

func (m *projectMirror) binaryName() string {
	data, err := os.ReadFile(filepath.Join(m.root, consts.WindowsDirectory, consts.CMakeListsFileName))
	if err != nil {
		return ""
	}
	for line := range strings.SplitSeq(string(data), consts.LineFeed) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(strings.ToLower(line), consts.BinaryNameDirective) {
			continue
		}
		start := strings.Index(line, consts.DoubleQuote)
		end := strings.LastIndex(line, consts.DoubleQuote)
		if start >= 0 && end > start {
			return line[start+1 : end]
		}
	}
	return ""
}
