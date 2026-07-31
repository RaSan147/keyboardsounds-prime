# Changelog — Keyboard Sounds Prime (fork of [Keyboard Sounds Pro](https://github.com/keyboard-sounds/keyboardsounds-pro))

## [ToRelease]

Changes ready for the next release (after `desktop/v0.2.7` / `8bd313a`).

### Changed

- **Dependencies** — Go `1.26.2`, Wails `v2.13.0`, Vite `^8.2.0`, `yaml.v3`, `x/sys` `v0.47.0`; CI pinned to match.
- **App search (Windows)** — skip installers/`SystemComponent`; prefer `InstallLocation` over setup `DisplayIcon`.
- **Cleanup** — remove dead audio-notify stubs, analytics APIs, mock profile select; Pro→Prime artifact names.

### Fixed

- **Silent profiles after** `yaml.v3` — accept both map shapes for source configs.
- **Quoted rule paths (Windows)** — repair on load/upsert ([#35](https://github.com/keyboard-sounds/keyboardsounds-pro/issues/35)).



### Commit reference (fork)


| Commit      | Date       | Subject                                                                 |
| ----------- | ---------- | ----------------------------------------------------------------------- |
| *(pending)* | —          | Quoted app-path rules fix, installer filtering, deps migration, cleanup |
| `08a068b`   | 2026-07-31 | Bump Vite version                                                       |




## [0.2.7-prime] - 2026-07-31



### Added

- **Playback device selection** — choose a specific audio output device in the UI, with automatic fallback to the OS default when the selected device is unavailable.
- **OS default device monitor** — background monitor detects OS default audio device changes and recovers playback without needing a key press.
- **Idle recovery** — audio pipeline resets after a period of inactivity to free resources.
- **OSK “Show Single Keys”** — overlay can display individual key presses (e.g. `D`) as a general key-press visualizer in addition to shortcut helper mode. Shift alone stays hidden to avoid clutter (still shown in combos like `Shift + D`); Settings toggle included.
- **Shared build environment** — `scripts/build-env.ps1` standardizes build flags for CI and `build.ps1`.
- **Audio engine docs** — `AUDIO_ENGINE.md` covers the new architecture and recovery logic.



### Changed

- **Audio engine backend** — replaced oto/WASAPI output with **gen2brain/malgo** (miniaudio) for more robust device handling and sleep/resume.
- **Unified pipeline recovery** — intelligent debouncing, automatic recovery from malgo device stop events, and a single recovery funnel.
- **Build flags** — `CGO_ENABLED=1` applied consistently; Go flags (`-trimpath`, `-buildvcs=false`) for smaller, reproducible binaries; release builds use `-ldflags "-s -w"`; Go build cache localized to project `.gocache` (faster builds, fewer AV scans on system temp).
- **GitHub Actions CI** — workflows use `pwsh` (PowerShell Core); `build.ps1` accepts arguments for more flexible builds.



### Removed

- **Legacy Windows device notifications** — dropped `github.com/arduino/go-win32-utils` (and its unused dependency surface), which could trigger AV heuristics; the new monitor handles device changes more reliably.



### Commit reference (fork)


| Commit    | Date       | Subject                              |
| --------- | ---------- | ------------------------------------ |
| `8bd313a` | 2026-07-27 | Re-impliment driver and audio engine |




## [0.2.6-prime] - 2026-05-11



### Removed

- **Telemetry** — removed from the project.
- **Community** — community section and links are removed completely.



### Added

- **Audio recovery** — `AudioPlayer.RecoverPlayback` and recovery during `Application.Enable` (backend `app`) when already enabled, after suspend or driver loss.
- **Persistent random pitch shift** — optional persistent random pitch with seed.
- **Custom themes UI** — `ThemeContext`, preset + custom themes, CSS variables, persistence (`app-theme-state-v2`), create/delete custom themes from Settings.
- **Cross-platform build helpers** — root `build.ps1`, `build.bat`, `build.sh` delegating to `scripts/`.
- **This changelog** — fork release notes (`CHANGELOG.md`).



### Changed

- **Audio pipeline** — unified recovery (`RequestPipelineRecover` / forced path), **Malgo** output path, `Stop` handling, Windows device notifications (debounced), idle reset funnel; optional env tunables (`KBS_AUDIO_`*, `KBS_IDLE_RESET_MINUTES`). See `docs/AUDIO_OUTPUT_ARCHITECTURE.md`.
- **Rebranding** — **Keyboard Sounds Prime** module paths (`github.com/RaSan147/keyboardsounds-prime`), UI copy, autostart identifiers, CI/README/metadata as applicable.
- **Build layout** — orchestration under `scripts/`; CI adjusted for the fork.
- **Source selection** — `pickKeyboardSourceID` / `pickMouseSourceID` for keyboard and mouse profile sources.
- **Effects** — equalizer presets and config copying; focus rules via `resolvedKeyboardProfile` / `resolvedMouseProfile`. Application core lives under `backend/app` (no separate `manager` package).
- **Autostart**, **pitch shift**, **themes** (layered gradients and defaults), **dependencies** — see git history for detail.
- **Updates** — in-app upstream update pop-up disabled; fork uses its own releases.
- **Compiler scripts** — build/compiler scripts updated for current workflows.
- **Documentation** — `docs/development.md` and `docs/linux.md` use fork URLs and spell out manual installs: `bundled-profiles` **is not inside the** `.exe` — ship it next to the binary on Windows or under `Keyboard Sounds Prime.app/Contents/Resources/` on macOS (`cp` examples restored); Windows “Program Files” layout documented. `backend/package.go` godoc comment points at `pkg.go.dev/github.com/RaSan147/keyboardsounds-prime/backend`.



### Fixed

- Avoid panic when expected bundle files are missing; safer startup when bundles are absent.
- **Close to tray with native title bar (Windows / Linux)** — enable Wails `HideWindowOnClose` whenever the **system tray** is enabled. On Windows, `WM_CLOSE` otherwise drove `Quit()` and could exit the process before `OnBeforeClose` reliably stopped it; hiding on close matches Wails’ supported close-to-tray behavior (GTK uses the same flag).
- **Close with custom title bar** — the custom chrome **×** called `runtime.Quit()`, bypassing tray-hide logic. It now calls `CloseMainWindow()` on the main `App` binding (same rules as `OnBeforeClose`: hide when tray on, else quit). `wailsjs/go/main/App` exports `CloseMainWindow`.



### Commit reference (fork)


| Commit    | Date       | Subject                                                      |
| --------- | ---------- | ------------------------------------------------------------ |
| `089a13e` | 2026-05-11 | Switched audio backend to Malgo                              |
| `9ac9f77` | 2026-05-11 | Updated community [removed in future updates]                |
| `5085469` | 2026-05-11 | Updated compiler script                                      |
| `081c12a` | 2026-04-27 | Create CHANGELOG.md                                          |
| `891eb36` | 2026-04-27 | Rebrand project to keyboardsounds-prime                      |
| `961ee66` | 2026-04-27 | Change module path, add audio recovery & refactors           |
| `eb18b6c` | 2026-04-26 | Package updates                                              |
| `6f0c441` | 2026-04-26 | Improved autostart                                           |
| `7bfdfa3` | 2026-04-26 | Improved pitch shift and added persistent random pitch shift |
| `4afb2f1` | 2026-04-25 | Refactor theme system and add custom themes UI               |
| `861c53c` | 2026-04-25 | Disable update pop-up                                        |
| `9aa143b` | 2026-04-25 | Don't panic crash when bundles are not there                 |


