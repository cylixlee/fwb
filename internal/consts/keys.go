package consts

// I18n key prefixes.
const (
	ErrorKeyPrefix    = "err."
	ProgressKeyPrefix = "progress."
)

// Keys shared by every progress code.
const (
	KeyProgressLine = "progress.line"
)

// Application events emitted through the event reporter.
const (
	EventLaunchWSLVersion     = "launch.wslVersion"
	EventLaunchPreparingBuild = "launch.preparingBuild"
	EventLaunchStarting       = "launch.starting"
	EventSDKDownloading       = "sdk.downloading"
	EventSDKExtracting        = "sdk.extracting"
	EventSDKReady             = "sdk.ready"
	EventAndroidInstalling    = "android.installing"
	EventAndroidStarting      = "android.starting"
	EventAndroidEmulator      = "android.emulator"
	EventAndroidLog           = "android.log"
	EventMirrorPruned         = "mirror.pruned"
	EventSDKPruned            = "sdk.pruned"
	ProgressSDKDownload       = "sdk.download"
)

// Doctor report entry keys.
const (
	DoctorWSLSuccess          = "doctor.wsl.ok"
	DoctorWSLFailure          = "doctor.wsl.fail"
	DoctorPowerShellSuccess   = "doctor.ps.ok"
	DoctorPowerShellFailure   = "doctor.ps.fail"
	DoctorWindowsVersion      = "doctor.windows"
	DoctorWindowsFailure      = "doctor.windows.err"
	DoctorLocalAppData        = "doctor.localappdata"
	DoctorMirroredSuccess     = "doctor.mirrored.ok"
	DoctorMirroredWarning     = "doctor.mirrored.warn"
	DoctorMirroredHint        = "doctor.mirrored.hint"
	DoctorMirroredFailure     = "doctor.mirrored.err"
	DoctorMirrorRoot          = "doctor.mirrorroot"
	DoctorMirrorRootFailure   = "doctor.mirrorroot.err"
	DoctorMirrorRootWSL       = "doctor.mirrorroot.wsl"
	DoctorOverride            = "doctor.override"
	DoctorSDKCached           = "doctor.sdk.cached"
	DoctorSDKMissing          = "doctor.sdk.missing"
	DoctorAndroidSDK          = "doctor.android.sdk"
	DoctorAndroidMissing      = "doctor.android.missing"
	DoctorAndroidNoDevices    = "doctor.android.noDevices"
	DoctorAndroidTarget       = "doctor.android.target"
	DoctorAndroidUnauthorized = "doctor.android.unauthorized"
	DoctorAndroidOffline      = "doctor.android.offline"
	DoctorAndroidNDK          = "doctor.android.ndk"
	DoctorAndroidNDKMissing   = "doctor.android.ndkMissing"
	DoctorAndroidFailure      = "doctor.android.err"
	DoctorConfigPath          = "doctor.config"
)
