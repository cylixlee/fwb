package android

import (
	"os"
	"path/filepath"
	"regexp"

	"github.com/cylixlee/fwb/internal/consts"
)

// ndkVersion reads `ndkVersion = "30.0.16248370"` out of a Gradle file. The
// Flutter template instead says `ndkVersion = flutter.ndkVersion`, which has no
// literal to report.
var ndkVersion = regexp.MustCompile(consts.AndroidNDKVersionPattern)

// PinnedNDK reports the NDK version the project pins in its Gradle config.
func PinnedNDK(projectRoot string) (string, bool) {
	for _, name := range [2]string{consts.AndroidGradleKtsFileName, consts.AndroidGradleFileName} {
		path := filepath.Join(projectRoot, consts.AndroidDirectory, consts.AndroidAppDirectory, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		match := ndkVersion.FindSubmatch(data)
		if match == nil {
			continue
		}
		return string(match[1]), true
	}
	return "", false
}
