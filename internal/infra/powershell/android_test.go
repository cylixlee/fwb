package powershell

import "testing"

func TestParseAndroidSDKReadsFourLines(t *testing.T) {
	out := "C:\\Users\\u\\AppData\\Local\\Android\\Sdk\r\n" +
		"C:\\Users\\u\\AppData\\Local\\Android\\Sdk\\platform-tools\\adb.exe\r\n" +
		"C:\\Users\\u\\AppData\\Local\\Android\\Sdk\\emulator\\emulator.exe\r\n" +
		"C:\\Users\\u\\AppData\\Local\\Android\\Sdk\\build-tools\\35.0.0\\aapt.exe\r\n"

	got := parseAndroidSDK(out)
	if got.Root != `C:\Users\u\AppData\Local\Android\Sdk` {
		t.Errorf("root = %q", got.Root)
	}
	if got.ADB != `C:\Users\u\AppData\Local\Android\Sdk\platform-tools\adb.exe` {
		t.Errorf("adb = %q", got.ADB)
	}
	if got.Emulator == "" || got.AAPT == "" {
		t.Errorf("emulator = %q, aapt = %q", got.Emulator, got.AAPT)
	}
}

func TestParseAndroidSDKHandlesMissingOptionalTools(t *testing.T) {
	got := parseAndroidSDK("C:\\Sdk\nC:\\Sdk\\platform-tools\\adb.exe\n\n\n")
	if got.Root != `C:\Sdk` || got.ADB == "" {
		t.Fatalf("parsed %+v", got)
	}
	if got.Emulator != "" || got.AAPT != "" {
		t.Errorf("optional tools = %q, %q; want empty", got.Emulator, got.AAPT)
	}
}

func TestParseAndroidSDKHandlesAMissingSDK(t *testing.T) {
	for _, out := range []string{"", "\n\n\n"} {
		if got := parseAndroidSDK(out); got.Root != "" || got.ADB != "" {
			t.Errorf("parseAndroidSDK(%q) = %+v, want empty", out, got)
		}
	}
}
