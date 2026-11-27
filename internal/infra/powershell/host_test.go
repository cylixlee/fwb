package powershell

import (
	"errors"
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
)

func TestParseEnvironmentReadsThreeLines(t *testing.T) {
	out := "C:\\Users\\u\\AppData\\Local\r\nC:\\Users\\u\r\nMicrosoft Windows NT 10.0.26300.0\r\n"

	localAppData, userProfile, osVersion, err := parseEnvironment(out)
	if err != nil {
		t.Fatalf("parseEnvironment() error = %v", err)
	}
	if localAppData != "C:\\Users\\u\\AppData\\Local" {
		t.Errorf("LOCALAPPDATA = %q", localAppData)
	}
	if userProfile != "C:\\Users\\u" {
		t.Errorf("USERPROFILE = %q", userProfile)
	}
	if osVersion != "Microsoft Windows NT 10.0.26300.0" {
		t.Errorf("OS version = %q, want no trailing separator", osVersion)
	}
}

func TestParseEnvironmentSkipsBlankLines(t *testing.T) {
	localAppData, _, osVersion, err := parseEnvironment("C:\\Local\n\nC:\\Users\n\nWindows 11\n\n")
	if err != nil {
		t.Fatalf("parseEnvironment() error = %v", err)
	}
	if localAppData != "C:\\Local" || osVersion != "Windows 11" {
		t.Fatalf("parsed %q and %q", localAppData, osVersion)
	}
}

func TestParseEnvironmentToleratesAMissingOSVersion(t *testing.T) {
	_, _, osVersion, err := parseEnvironment("C:\\Local\nC:\\Users\n")
	if err != nil {
		t.Fatalf("parseEnvironment() error = %v", err)
	}
	if osVersion != "" {
		t.Errorf("OS version = %q, want empty", osVersion)
	}
}

func TestParseEnvironmentRejectsIncompleteOutput(t *testing.T) {
	for _, out := range []string{"", "C:\\Local\n", "  \n \n"} {
		_, _, _, err := parseEnvironment(out)
		var domainErr *domain.Error
		if !errors.As(err, &domainErr) {
			t.Fatalf("parseEnvironment(%q) error = %v, want a domain error", out, err)
		}
		if domainErr.Code != consts.ErrorCodeWinEnv {
			t.Errorf("code = %s, want %s", domainErr.Code, consts.ErrorCodeWinEnv)
		}
	}
}
