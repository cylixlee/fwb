package domain

import (
	"testing"

	"github.com/cylixlee/fwb/internal/consts"
)

func TestIntentExtrasClassifyTheValue(t *testing.T) {
	got := IntentExtras([]string{
		"enable-dart-profiling=true",
		"vm-service-port=34567",
		"dart-flags=--foo",
		"route=/a/b",
		"broken",
	})
	want := []string{
		"--ez", "enable-dart-profiling", "true",
		"--ei", "vm-service-port", "34567",
		"--es", "dart-flags", "--foo",
		"--es", "route", "/a/b",
	}
	if len(got) != len(want) {
		t.Fatalf("extras = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("extras = %q, want %q", got, want)
		}
	}
}

func TestIntentExtrasWithoutSwitches(t *testing.T) {
	if got := IntentExtras(nil); len(got) != 0 {
		t.Fatalf("extras = %q, want none", got)
	}
}

func TestAndroidAppComponent(t *testing.T) {
	app := AndroidApp{Package: "com.example.app", Activity: "com.example.app.MainActivity"}
	want := "com.example.app" + consts.IntentComponentSeparator + "com.example.app.MainActivity"
	if got := app.Component(); got != want {
		t.Fatalf("Component() = %q, want %q", got, want)
	}
}

func TestAndroidTargetUsable(t *testing.T) {
	usable := AndroidTarget{Authorized: true, Online: true}
	if !usable.Usable() {
		t.Error("an authorized online target is not usable")
	}
	for _, target := range []AndroidTarget{{Online: true}, {Authorized: true}} {
		if target.Usable() {
			t.Errorf("%+v reported usable", target)
		}
	}
}
