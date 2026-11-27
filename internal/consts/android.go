package consts

import "time"

// Android toolchain layout. fwb never installs any of it: Android Studio does.
const (
	AndroidPlatformToolsDirName = "platform-tools"
	AndroidEmulatorDirName      = "emulator"
	AndroidBuildToolsDirName    = "build-tools"
	AndroidLicensesDirName      = "licenses"
	AndroidSDKDirName           = "sdk"
	AndroidNDKDirName           = "ndk"

	ADBExecutable      = "adb.exe"
	EmulatorExecutable = "emulator.exe"
	AAPTExecutable     = "aapt.exe"
)

// Android discovery inputs, in the order Flutter checks them.
const (
	EnvAndroidHome    = "ANDROID_HOME"
	EnvAndroidSDKRoot = "ANDROID_SDK_ROOT"
	EnvAppData        = "APPDATA"

	FlutterSettingsFileName = ".flutter_settings"
	FlutterAndroidSDKKey    = "android-sdk"

	// AndroidSDKPathLines is how many path lines android.ps1.tmpl prints before
	// the installed NDK versions.
	AndroidSDKPathLines = 4
)

// adb command line.
const (
	ADBDevicesCommand = "devices"
	ADBListFlag       = "-l"
	ADBModelPrefix    = "model:"
	ADBEmulatorPrefix = "emulator-"

	ADBStateDevice       = "device"
	ADBStateUnauthorized = "unauthorized"
	ADBStateOffline      = "offline"
)

// Android project layout and the Gradle pin of the NDK version.
const (
	AndroidAppDirectory      = "app"
	AndroidGradleFileName    = "build.gradle"
	AndroidGradleKtsFileName = "build.gradle.kts"

	AndroidNDKVersionPattern = `ndkVersion\s*=?\s*["']([^"']+)["']`
)

// adb command lines fwb drives.
const (
	ADBDeviceFlag          = "-s"
	ADBInstallCommand      = "install"
	ADBInstallTestFlag     = "-t"
	ADBInstallReplaceFlag  = "-r"
	ADBShellCommand        = "shell"
	ADBGetPropCommand      = "getprop"
	ADBForwardCommand      = "forward"
	ADBForwardRemoveFlag   = "--remove"
	ADBForwardPrefix       = "tcp:"
	ADBLogcatCommand       = "logcat"
	ADBForceStopCommand    = "am"
	ADBForceStopSubcommand = "force-stop"

	AAPTDumpCommand    = "dump"
	AAPTBadgingCommand = "badging"

	BadgingPackagePrefix  = "package: name="
	BadgingActivityPrefix = "launchable-activity: name="
	SingleQuoteChar       = '\''
)

// `am start` arguments. Android reads engine switches from intent extras, so
// every engine switch becomes one --ez/--ei/--es triple.
const (
	IntentStartCommand       = "start"
	IntentActionFlag         = "-a"
	IntentCategoryFlag       = "-c"
	IntentFlagFlag           = "-f"
	IntentComponentFlag      = "-n"
	IntentComponentSeparator = "/"
	IntentActionMain         = "android.intent.action.MAIN"
	IntentCategoryLauncher   = "android.intent.category.LAUNCHER"
	IntentSingleTop          = "0x20000000"
	IntentExtraBoolFlag      = "--ez"
	IntentExtraIntFlag       = "--ei"
	IntentExtraStringFlag    = "--es"
	IntentExtraSeparator     = "="
	IntExtraTrue             = "true"
	IntExtraFalse            = "false"
)

// Logcat reading. fwb starts reading at the timestamp of the newest line so a
// banner from an earlier run cannot be mistaken for this one.
const (
	LogcatFormatFlag    = "-v"
	LogcatFormatTime    = "time"
	LogcatCountFlag     = "-t"
	LogcatCountLast     = "1"
	LogcatSinceFlag     = "-T"
	LogcatTimestampKey  = 2
	LogcatDateSeparator = "-"
	LogcatTimeSeparator = ":"
)

// Emulator control.
const (
	EmulatorAvdListFlag = "-list-avds"
	EmulatorAvdFlag     = "-avd"
	EmulatorBootTimeout = 480 * time.Second
	EmulatorBootPoll    = 2 * time.Second
	ADBBootProperty     = "sys.boot_completed"
	ADBBootDone         = "1"
)

// Custom-device forward hook.
const ForwardSuccessMessage = "Port forwarding success"

// Android build output layout.
const (
	FlutterAppBuildDirectory = "app"
	FlutterOutputsDirectory  = "outputs"
	FlutterAPKDirectory      = "flutter-apk"
	DebugAPKFileName         = "app-debug.apk"
	APKSuffix                = ".apk"
)

// Filtering logcat to the app process.
const (
	ADBPidOfCommand = "pidof"
	LogcatPidFlag   = "--pid="
	LogcatTagFlag   = "-s"
	LogcatFlutter   = "flutter"

	PidTimeout = 5 * time.Second
	PidPoll    = 200 * time.Millisecond
)

// The device log of one session is written to the project mirror instead of
// being echoed into the Flutter tool; only the VM service banner is forwarded.
const (
	AndroidLogFileName = "android.log"
	VMServiceBanner    = "The Dart VM service is listening on"
)
