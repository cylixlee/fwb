# Flutter WSL Bridge

English | [简体中文](README.zh.md)

**Run a native Flutter target on Windows from WSL — Windows desktop or an Android emulator/device — with the normal `flutter run` hot-reload loop.**

Flutter WSL Bridge (FWB) is a single Linux binary that bridges the Flutter SDK in WSL and a native build of the same project on the other side of the WSL boundary. Flutter keeps compiling Dart, watching files, and serving the VM service in WSL. FWB only does the low-frequency Windows work: provision a matching Windows SDK, build the native runner when needed, launch the app, and forward its output.

Every bridged platform is its own Flutter custom device, named after the target:

- `flutter run -d windows` builds and runs the Windows desktop app.
- `flutter run -d android` builds the apk with the Windows Flutter SDK, then installs and runs it on the Android emulator or device that Android Studio manages. With nothing connected it boots your only AVD itself.

Everything else — the Windows Flutter SDK, the Android SDK location, adb, port forwarding, the VM service handshake — is fwb's problem, not yours.

Nothing is installed on Windows and fwb never leaves a process running there: all Windows work is one-shot PowerShell and adb calls over WSL interop. Only the Android tooling you already run (the adb server, the Gradle daemon) stays alive.

```
VS Code / terminal (WSL)
  └─ flutter run -d <target>
       ├─ builds the asset bundle + kernel in WSL
       ├─ fwb install   -> stages the bundle (Windows desktop)
       └─ fwb launch    -> builds on Windows when native inputs changed,
                           then starts the app and streams its logs

  WSL  <---- VM Service / DevFS over 127.0.0.1 (mirrored networking) ---->  app (Windows / Android)
```

## Status

The MVP debug loop is validated end to end for both targets: matching Windows SDK download and native build; hot reload, hot restart, and asset sync through the VM service; engine switches, `--start-paused`, clean `q` shutdown; VS Code custom-device discovery and the reload button. On Android: apk build, emulator auto-start, `adb install`, launch with the engine switches as intent extras, logcat streaming, and VM service port forwarding.

Expect rough edges. Release/profile builds, plugin edge cases, and incremental build polish are still on the roadmap.

## Why

Flutter's custom-device API lets an arbitrary embedder participate in `flutter run`. FWB registers itself as such a device. The Windows side only needs a native build and a process launch; the Dart toolchain never leaves WSL.

That avoids a second Flutter installation, a Windows-side helper process, port tunnels, and firewall rules. Mirrored WSL networking makes the Windows VM service reachable at `127.0.0.1` directly.

## Requirements

- Windows 11 with WSL 2 and **mirrored networking** (`networkingMode=mirrored` in `%USERPROFILE%\.wslconfig`).
- WSL interop enabled. `appendWindowsPath=false` is supported: FWB falls back to the absolute `powershell.exe` path.
- A Flutter SDK on WSL's `PATH` (`flutter --version --machine` must work).
- A Flutter project that contains a `windows/` directory. FWB never generates it; run `flutter create --platforms=windows .` if it is missing.
- Go 1.27 or newer to install FWB from source.

## Install

```bash
go install github.com/cylixlee/fwb/cmd/fwb@latest
```

From a checkout:

```bash
git clone https://github.com/cylixlee/fwb
cd fwb
make install
```

The binary goes to `$(go env GOPATH)/bin`. Make sure that directory is on `PATH`.

Register the Flutter custom device:

```bash
fwb install-device
```

This writes one entry per bridged target to `~/.config/flutter/custom_devices.json` and enables `flutter config --enable-custom-devices`. The hooks store the absolute path of the FWB binary, so re-run `fwb install-device` after upgrading FWB or if you move or rebuild it somewhere else. Entries left behind by older releases are cleaned up automatically, so the device ids stay current.

Verify:

```bash
flutter devices
```

`Windows desktop (via fwb)` and `Android device or emulator (via fwb)` should appear.

## Quick start

```bash
cd my_flutter_app
flutter run -d windows   # Windows desktop
flutter run -d android   # Android emulator or device
```

### Windows desktop

The first run downloads the official portable Windows SDK matching your WSL Flutter version (about 1.9 GB) into `%LOCALAPPDATA%\fwb\sdk`, builds the native runner, merges the asset bundle, and launches the app. Later runs reuse the build unless native inputs change.

### Android

Requirements: Android Studio on Windows with the Android SDK, and the NDK version your project's Gradle config asks for (Flutter pins one; `fwb doctor` tells you whether it is installed).

fwb builds the apk with a Windows Flutter SDK of the same version as WSL, installs it with adb, starts it with the engine switches turned into intent extras, and reads logcat. Your device log is **not** echoed into the terminal: it goes to `<mirror>/.fwb/android.log` (the exact path is printed once per session) and only the VM service banner is forwarded, so the Flutter tool can attach and hot reload. When nothing is connected, fwb boots the AVD named by `android.avd`, or the only AVD you have.

Day-to-day edits in `lib/` use hot reload (`r`) and hot restart (`R`). Press `q` to stop the app. Ctrl-C also works, but current Flutter versions may print a spurious `The Dart compiler exited unexpectedly` trace during shutdown.

In VS Code, select the FWB device in the device picker and press F5. The reload button uses the same VM service.

## How version alignment works

The Flutter kernel is built by WSL's toolchain and loaded by the Windows engine. Engine revisions must match.

FWB reads `flutter --version --machine` in WSL, looks up the same framework version in the official Windows release index, and provisions that SDK under:

```
%LOCALAPPDATA%\fwb\sdk\<version>-<channel>
```

There is no downgrade or best-effort fallback. Download, checksum, extraction, and build failures are fatal and reported with an actionable message.

To reuse an existing Windows Flutter SDK instead:

```bash
fwb config set windows.flutter 'C:\src\flutter'
```

FWB verifies that its engine revision matches WSL and refuses to run otherwise.

## Commands

| Command                                         | Purpose                                                                                |
| ----------------------------------------------- | -------------------------------------------------------------------------------------- |
| `fwb install-device`                            | Register or update the Flutter custom devices, one per bridged target.                  |
| `fwb uninstall-device`                          | Remove the Flutter custom devices.                                                      |
| `fwb doctor`                                    | Check WSL, PowerShell, Windows paths, mirrored networking, mirror root, SDK cache, and the Android toolchain. |
| `fwb list`                                     | List the Windows-side cache: SDKs, project mirrors, and the prune rules.                |
| `fwb clean`                                     | Remove this project's Windows-side mirror.                                             |
| `fwb clean --all`                               | Remove the mirror of every project; works outside a project.                                |
| `fwb clean --sdk`                               | Also remove the downloaded Windows SDKs, including the one in use.                     |
| `fwb config set <key> <value>`                  | Persist a setting.                                                                     |
| `fwb config get <key>` / `fwb config get --all` | Print one setting or all effective settings.                                           |
| `fwb config unset <key>`                        | Remove a persisted setting.                                                            |
| `fwb config list`                               | List settings with their source (env, file, default).                                  |
| `fwb version`                                   | Print the FWB version.                                                                 |
| `fwb help [command]`                            | Show help.                                                                             |

`ping`, `install`, `uninstall`, `launch`, `build`, and `forward` are hidden hooks used by Flutter and by the tests; `fwb build <target>` builds without running.

## Cache

The Windows SDK and the project mirrors live under `%LOCALAPPDATA%\fwb` (or `windows.mirrorRoot`), one mirror directory per project:

```
%LOCALAPPDATA%\fwb\
  projects\<slug>-<hash>\   sources, build output, .fwb state
  sdk\<version>-<channel>\  the Windows Flutter SDK matching WSL
  pub-cache\                reused by the native build
```

- `fwb clean` removes the mirror of the current project.
- `fwb clean --all` removes every project mirror and works outside a project.
- `fwb clean --sdk` also removes the downloaded Windows SDKs.

`fwb list` (alias `fwb tree`) shows what is cached right now, when each mirror was last used, and what the next prune will remove.

Every launch or build also **prunes** what fwb no longer needs, so nothing piles up:

- project mirrors nobody used for `mirror.keepDays` days (default 14, `0` disables it). Each use refreshes a `last-used` marker in `<mirror>/.fwb/`, and that marker, not directory timestamps, is what the cleanup trusts;
- Windows SDKs that do not match the WSL Flutter version, i.e. everything except the one currently in use.

`clean` is the explicit opposite: it removes what *you* ask for, including the SDK cache with `--sdk`, even if it is the one in use.

## Configuration

Settings live in `~/.config/fwb/config.json`. Every key can be overridden with an environment variable named `FWB_` plus the upper-cased key, with `.` and `-` replaced by `_`.

For example, on networks in China, the flutter-io.cn mirror is usually a good choice:

```bash
FWB_WINDOWS_STORAGEBASEURL=https://storage.flutter-io.cn flutter run -d windows
```

| Key                      | Meaning                                                                                                   |
| ------------------------ | --------------------------------------------------------------------------------------------------------- |
| `windows.flutter`        | Existing Windows Flutter SDK root. Must have the same engine revision as WSL.                             |
| `windows.mirrorRoot`     | Root of the Windows-side mirror. Default `%LOCALAPPDATA%\fwb`.                                            |
| `windows.pubCache`       | Windows pub cache used for the native build. Default `<mirrorRoot>\pub-cache`.                            |
| `windows.storageBaseUrl` | Flutter artifact base URL. Defaults to `FLUTTER_STORAGE_BASE_URL`, then `https://storage.googleapis.com`. |
| `sync.extra`             | Comma-separated extra project directories to copy into the mirror.                                        |
| `mirror.keepDays`        | Days an unused project mirror survives before fwb prunes it. `0` disables the cleanup. Default `14`.       |
| `android.device`         | Serial of the Android target to use when several are connected. Default: the only connected target.       |
| `android.avd`            | AVD to boot when no Android target is connected. Default: the only installed AVD.                         |
| `i18n.lang`              | UI language: `en` or `zh-CN`. Empty selects from the system locale.                                       |

Examples:

```bash
fwb config set windows.storageBaseUrl https://storage.flutter-io.cn
fwb config set sync.extra packages/shared
fwb config get --all
fwb config unset windows.storageBaseUrl
```

## Layout on Windows

```
%LOCALAPPDATA%\fwb\
  projects\<slug>-<hash>\   mirror, build output, staged assets, session
  sdk\<version>-<channel>\  provisioned Windows Flutter SDKs
  pub-cache\                default Windows pub cache
```

The mirror lives on a Windows-local disk, not on the 9p filesystem. Native builds happen there. `lib/` edits never touch the mirror.

## Troubleshooting

**FWB is missing from `flutter devices`**

```bash
fwb ping
flutter config --enable-custom-devices
flutter devices
```

**Mirrored networking is reported as off**

Add this to `%USERPROFILE%\.wslconfig`, then run `wsl --shutdown` from Windows:

```ini
[wsl2]
networkingMode=mirrored
```

**SDK download is slow, rate-limited, or gets a 429**

Choose another Flutter artifact mirror.

On networks in China, `storage.flutter-io.cn` is usually a good option:

```bash
fwb config set windows.storageBaseUrl https://storage.flutter-io.cn
```

Downloads use HTTP/1.1, keep a `.part` file, resume, and retry three times.

**`the project has no windows/ directory`**

```bash
flutter create --platforms=windows .
```

**`--start-paused` shows no window**

Expected. The app is paused before the first frame. The process is running; resume it with a debugger or drop the flag.

**Ctrl-C prints `The Dart compiler exited unexpectedly`**

A Flutter tool shutdown race, not FWB. The app still exits. Use `q` for a clean shutdown.

## Limitations

- Debug builds only. Release/profile Windows builds are not implemented.
- `path:` dependencies outside the project are not mirrored automatically; add their directories to `sync.extra` or use published packages.
- The project must build on Windows with its Windows plugins.
- The first native build is slow, especially with antivirus scanning `%LOCALAPPDATA%`.
- The VM service relies on mirrored networking. NAT-only setups are unsupported.
- The mirror is synced fully when native inputs change; there is no per-file incremental sync yet.

## Development

```bash
make check
```

It runs `go build`, `go fix`, `go fmt`, `go vet` and `go test`; it must pass. Architecture, layering, naming, i18n, and resource rules are in [AGENTS.md](AGENTS.md).

## License

MIT. See [LICENSE](LICENSE).
