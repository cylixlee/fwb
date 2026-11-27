package android

import (
	"slices"
	"strings"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// parseBadging reads `aapt dump badging` output:
//
//	package: name='com.example.app' versionCode='1' versionName='1.0'
//	launchable-activity: name='com.example.app.MainActivity'  label='' icon=''
func parseBadging(out string) (domain.AndroidApp, bool) {
	var app domain.AndroidApp
	for line := range strings.SplitSeq(out, consts.LineFeed) {
		line = strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(line, consts.BadgingPackagePrefix); ok && app.Package == "" {
			app.Package = quotedValue(value)
		}
		if value, ok := strings.CutPrefix(line, consts.BadgingActivityPrefix); ok && app.Activity == "" {
			app.Activity = quotedValue(value)
		}
	}
	if app.Package == "" || app.Activity == "" {
		return domain.AndroidApp{}, false
	}
	return app, true
}

// quotedValue returns the text inside the leading single-quoted literal.
func quotedValue(line string) string {
	start := strings.IndexRune(line, consts.SingleQuoteChar)
	if start < 0 {
		return ""
	}
	end := strings.IndexRune(line[start+1:], consts.SingleQuoteChar)
	if end < 0 {
		return ""
	}
	return line[start+1 : start+1+end]
}

// parseTimestamp reads the leading "MM-DD HH:MM:SS.mmm" of a `logcat -v time`
// line, which is what `logcat -T` expects. Logcat starts its buffer with
// `--------- beginning of <buffer>` separators; those carry no timestamp.
func parseTimestamp(out string) string {
	lines := strings.Split(out, consts.LineFeed)
	for _, line := range slices.Backward(lines) {
		fields := strings.Fields(line)
		if len(fields) < consts.LogcatTimestampKey {
			continue
		}
		if !strings.Contains(fields[0], consts.LogcatDateSeparator) ||
			!strings.Contains(fields[1], consts.LogcatTimeSeparator) {
			continue
		}
		return fields[0] + consts.ArgumentSeparator + fields[1]
	}
	return ""
}

// parseLines returns the non-empty, trimmed lines of out.
func parseLines(out string) []string {
	var lines []string
	for line := range strings.SplitSeq(out, consts.LineFeed) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// parseDevices reads the output of `adb devices -l`:
//
//	List of devices attached
//	emulator-5554   device product:sdk_gphone64_x86_64 model:sdk_gphone64_x86_64 transport_id:1
//	R58M12345       unauthorized usb:1-1 transport_id:2
func parseDevices(out string) []domain.AndroidTarget {
	var targets []domain.AndroidTarget
	for line := range strings.SplitSeq(out, consts.LineFeed) {
		fields := strings.Fields(line)
		if len(fields) < 2 || !knownADBState(fields[1]) {
			continue
		}
		target := domain.AndroidTarget{
			Serial:   fields[0],
			Model:    adbModel(fields[2:]),
			Emulator: strings.HasPrefix(fields[0], consts.ADBEmulatorPrefix),
		}
		if fields[1] == consts.ADBStateDevice {
			target.Authorized = true
			target.Online = true
		}
		targets = append(targets, target)
	}
	return targets
}

func knownADBState(state string) bool {
	switch state {
	case consts.ADBStateDevice, consts.ADBStateUnauthorized, consts.ADBStateOffline:
		return true
	default:
		return false
	}
}

func adbModel(fields []string) string {
	for _, field := range fields {
		if model, ok := strings.CutPrefix(field, consts.ADBModelPrefix); ok {
			return model
		}
	}
	return ""
}

// firstField returns the first whitespace-separated field of out, which is how
// `pidof` reports a pid (and extra pids when an app has several processes).
func firstField(out string) string {
	fields := strings.Fields(out)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}
