package android

import (
	"testing"
)

func TestParseDevicesReadsStateAndModel(t *testing.T) {
	out := "List of devices attached\n" +
		"emulator-5554          device product:sdk_gphone64_x86_64 model:sdk_gphone64_x86_64 device:emu64x transport_id:1\n" +
		"\n"

	targets := parseDevices(out)
	if len(targets) != 1 {
		t.Fatalf("parsed %d targets, want 1", len(targets))
	}
	got := targets[0]
	if got.Serial != "emulator-5554" || got.Model != "sdk_gphone64_x86_64" {
		t.Errorf("target = %+v", got)
	}
	if !got.Emulator || !got.Authorized || !got.Online {
		t.Errorf("target flags = %+v, want a usable emulator", got)
	}
}

func TestParseDevicesSeparatesUnauthorizedAndOffline(t *testing.T) {
	out := "List of devices attached\n" +
		"R58M12345\tunauthorized usb:1-1 transport_id:2\n" +
		"R58M99999\toffline usb:1-2 transport_id:3\n"

	targets := parseDevices(out)
	if len(targets) != 2 {
		t.Fatalf("parsed %d targets, want 2", len(targets))
	}
	for _, target := range targets {
		if target.Authorized || target.Online || target.Emulator {
			t.Errorf("%s flags = %+v, want plain and unusable", target.Serial, target)
		}
	}
}

func TestParseDevicesIgnoresNoise(t *testing.T) {
	out := "List of devices attached\n" +
		"* daemon not running; starting now at tcp:5037\n" +
		"adb server version (41) doesn't match this client (39); killing...\n" +
		"\n"

	if targets := parseDevices(out); len(targets) != 0 {
		t.Fatalf("parsed %+v, want nothing", targets)
	}
}

func TestParseBadgingReadsTheComponent(t *testing.T) {
	out := "package: name='com.example.fwbprobe' versionCode='1' versionName='1.0'\n" +
		"launchable-activity: name='com.example.fwbprobe.MainActivity'  label='' icon=''\n"

	app, ok := parseBadging(out)
	if !ok {
		t.Fatalf("parseBadging() failed on %q", out)
	}
	if app.Package != "com.example.fwbprobe" || app.Activity != "com.example.fwbprobe.MainActivity" {
		t.Fatalf("app = %+v", app)
	}
}

func TestParseBadgingNeedsBothLines(t *testing.T) {
	if _, ok := parseBadging("package: name='com.example'\n"); ok {
		t.Fatal("parseBadging() accepted output without a launchable activity")
	}
}

func TestParseTimestampReadsTheLogcatHeader(t *testing.T) {
	out := "10-31 12:34:56.789  1234  1234 I flutter : The Dart VM service is listening on http://127.0.0.1:1/\n"
	if got := parseTimestamp(out); got != "10-31 12:34:56.789" {
		t.Fatalf("timestamp = %q", got)
	}
	if got := parseTimestamp(""); got != "" {
		t.Fatalf("timestamp = %q, want empty", got)
	}
}

func TestParseLinesTrimsBlanks(t *testing.T) {
	got := parseLines(" Medium_Phone \n\n Pixel \n")
	if len(got) != 2 || got[0] != "Medium_Phone" || got[1] != "Pixel" {
		t.Fatalf("lines = %q", got)
	}
}

func TestParseTimestampSkipsBufferSeparators(t *testing.T) {
	out := "--------- beginning of main\n" +
		"10-31 12:34:56.789  1234  1234 I flutter : The Dart VM service is listening on http://127.0.0.1:1/\n"

	if got := parseTimestamp(out); got != "10-31 12:34:56.789" {
		t.Fatalf("timestamp = %q", got)
	}

	onlyHeader := "--------- beginning of crash\n"
	if got := parseTimestamp(onlyHeader); got != "" {
		t.Fatalf("timestamp = %q, want none for a buffer separator", got)
	}
}
