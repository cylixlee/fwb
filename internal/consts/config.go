package consts

// Settings keys. Infrastructure stores them; the application reads them.
const (
	ConfigKeyWindowsFlutter    = "windows.flutter"
	ConfigKeyWindowsMirrorRoot = "windows.mirrorRoot"
	ConfigKeyWindowsPubCache   = "windows.pubCache"
	ConfigKeyWindowsStorageURL = "windows.storageBaseUrl"
	ConfigKeySyncExtra         = "sync.extra"
	ConfigKeyAndroidDevice     = "android.device"
	ConfigKeyAndroidAvd        = "android.avd"
	ConfigKeyLanguage          = "i18n.lang"
)

// Cache housekeeping settings.
const (
	// ConfigKeyMirrorKeepDays is how many days an unused project mirror lives.
	ConfigKeyMirrorKeepDays = "mirror.keepDays"
)
