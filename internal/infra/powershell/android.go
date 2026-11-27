package powershell

import (
	"context"
	"strings"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

// androidParams fills android.ps1.tmpl.
type androidParams struct {
	SettingsFile         string
	SettingsKey          string
	EnvAndroidHome       string
	EnvAndroidSDKRoot    string
	EnvLocalAppData      string
	SDKDirName           string
	PlatformToolsDirName string
	LicensesDirName      string
	EmulatorDirName      string
	BuildToolsDirName    string
	ADBExecutable        string
	EmulatorExecutable   string
	AAPTExecutable       string
	NDKDirName           string
}

// AndroidSDK locates the Windows-side Android SDK Flutter would use.
func AndroidSDK(ctx context.Context) (domain.AndroidSDK, error) {
	out, err := runPowerShellName(ctx, consts.ScriptAndroidSDK, androidParams{
		SettingsFile:         consts.FlutterSettingsFileName,
		SettingsKey:          consts.FlutterAndroidSDKKey,
		EnvAndroidHome:       consts.EnvAndroidHome,
		EnvAndroidSDKRoot:    consts.EnvAndroidSDKRoot,
		EnvLocalAppData:      consts.EnvLocalAppData,
		SDKDirName:           consts.AndroidSDKDirName,
		PlatformToolsDirName: consts.AndroidPlatformToolsDirName,
		LicensesDirName:      consts.AndroidLicensesDirName,
		EmulatorDirName:      consts.AndroidEmulatorDirName,
		BuildToolsDirName:    consts.AndroidBuildToolsDirName,
		ADBExecutable:        consts.ADBExecutable,
		EmulatorExecutable:   consts.EmulatorExecutable,
		AAPTExecutable:       consts.AAPTExecutable,
		NDKDirName:           consts.AndroidNDKDirName,
	})
	if err != nil {
		return domain.AndroidSDK{}, err
	}
	found := parseAndroidSDK(out)
	if found.Root == "" || found.ADB == "" {
		return domain.AndroidSDK{}, domain.NewError(consts.ErrorCodeAndroidSDK)
	}
	found.NDKs = ndkVersions(out)
	for _, path := range []*string{&found.Root, &found.ADB, &found.Emulator, &found.AAPT} {
		if *path == "" {
			continue
		}
		if *path, err = toWSLPath(ctx, *path); err != nil {
			return domain.AndroidSDK{}, err
		}
	}
	return found, nil
}

// ndkVersions reads the installed NDK versions the script lists after the four
// paths, one per line, newest first.
func ndkVersions(out string) []string {
	lines := strings.Split(strings.ReplaceAll(out, consts.CarriageReturnLineFeed, consts.LineFeed), consts.LineFeed)
	var versions []string
	for i, line := range lines {
		if i < consts.AndroidSDKPathLines {
			continue
		}
		if version := strings.TrimSpace(line); version != "" {
			versions = append(versions, version)
		}
	}
	return versions
}

// parseAndroidSDK reads the four lines android.ps1.tmpl prints.
func parseAndroidSDK(out string) domain.AndroidSDK {
	lines := strings.Split(strings.ReplaceAll(out, consts.CarriageReturnLineFeed, consts.LineFeed), consts.LineFeed)
	field := func(i int) string {
		if i >= len(lines) {
			return ""
		}
		return strings.TrimSpace(lines[i])
	}
	return domain.AndroidSDK{
		Root:     field(0),
		ADB:      field(1),
		Emulator: field(2),
		AAPT:     field(3),
	}
}
