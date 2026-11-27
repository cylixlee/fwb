package cli

import (
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/handler"
)

func TestParseTargetAcceptsSupportedTargets(t *testing.T) {
	target, err := parseTarget(string(consts.TargetWindows))
	if err != nil {
		t.Fatalf("parseTarget() error = %v", err)
	}
	if target != consts.TargetWindows {
		t.Fatalf("target = %q, want %q", target, consts.TargetWindows)
	}
}

func TestParseTargetRejectsUnknownTargets(t *testing.T) {
	_, err := parseTarget("symbian")
	if err == nil {
		t.Fatal("parseTarget() accepted an unsupported target")
	}
	handler.SetLanguage("en")
	if got := errorMessage(err); got == "" {
		t.Fatal("errorMessage() returned an empty message")
	}
}

func TestArgsExactlyCountsArguments(t *testing.T) {
	validate := argsExactly(2, consts.KeyUsageInstall)
	if err := validate(nil, []string{"windows", "/tmp/bundle"}); err != nil {
		t.Fatalf("validate() error = %v", err)
	}
	if err := validate(nil, []string{"windows"}); err == nil {
		t.Fatal("validate() accepted too few arguments")
	}
}

func TestArgsAtLeastAcceptsTrailingArguments(t *testing.T) {
	validate := argsAtLeast(2, consts.KeyUsageLaunch)
	if err := validate(nil, []string{"windows", "app", "--observatory-port=0"}); err != nil {
		t.Fatalf("validate() error = %v", err)
	}
	if err := validate(nil, []string{"windows"}); err == nil {
		t.Fatal("validate() accepted too few arguments")
	}
}
