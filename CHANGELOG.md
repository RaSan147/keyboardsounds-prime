# Changelog — Keyboard Sounds Prime (fork of [Keyboard Sounds Pro](https://github.com/keyboard-sounds/keyboardsounds-pro))


## Unreleased

### Merged from upstream (`keyboard-sounds/keyboardsounds-pro` main)

Upstream commits through **desktop/backend 0.3.2** (macOS support, CI/docs, Darwin listeners, app-store build scripts, analytics prefs hooks, etc.) were merged into this fork. Resolution favored **Prime** branding, the **Malgo** audio stack, **custom themes**, **persistent random pitch**, and the **`backend/app`** layout (replacing the old `manager` package). Several UI files (`App.jsx`, `SettingsPage.jsx`, `ThemeContext.jsx`, `index.html`) kept the Prime versions because upstream’s Settings/analytics/macOS panels overlapped heavily with our redesigned UI; macOS runtime support is in Go/Wails—additional Settings UI can be wired later via existing bindings (`HasMacOSInputMonitoringAccess`, etc.). Stray upstream module paths were normalized back to `github.com/RaSan147/keyboardsounds-prime/backend`.

---

## [0.2.6-prime] - 2026-04-27

### Removed

- **Telemetry** — telemetry removed from the project ("REMOVED TELEMETRY, ITS YOUR KEYBOARD" per commit note).

### Added

- **Audio recovery** — `AudioPlayer.RecoverPlayback` and recovery during `manager.Enable` to resume/clear audio after suspend or driver loss.
- **Persistent random pitch shift** — improved pitch shift behavior with optional persistent random pitch shift.
- **Custom themes UI** — structured `ThemeContext`, preset + custom themes, CSS variables, persistence (`app-theme-state-v2`), color utilities, create/delete custom themes from Settings.
- **Cross-platform build helpers** — `build.ps1`, `build.bat`, `build.sh` (root wrappers delegating to `scripts/`).

### Changed

- **Audio pipeline** — unified recovery (`RequestPipelineRecover` / forced path), miniaudio/malgo output (replacing oto/beep speaker), malgo `Stop` callback, Windows device notifications (debounced) instead of background polling; idle reset goes through the same funnel; optional env tunables (`KBS_AUDIO_*`, `KBS_IDLE_RESET_MINUTES`). See `docs/AUDIO_OUTPUT_ARCHITECTURE.md` for architecture and env reference.
- **Rebranding** — project rebranded to **Keyboard Sounds Prime** (was “Keyboard Sounds Pro”): Go module paths (`github.com/RaSan147/keyboardsounds-prime`), imports, home paths, UI copy, autostart identifiers, installer artifact names in CI, READMEs, frontend metadata, icons/assets as needed.
- **Build layout** — root build scripts are thin wrappers; orchestration lives under `scripts/` (build + icon generation); CI paths updated.
- **Module paths** — backend and examples use `github.com/RaSan147/*`; README/PRIVACY links updated.
- **Source selection** — keyboard/mouse device selection centralized in `pickKeyboardSourceID` / `pickMouseSourceID`; key/button audio paths simplified.
- **Effects / manager** — equalizer preset handling and config copying when effects are enabled; focus rules refactored (`resolvedKeyboardProfile` / `resolvedMouseProfile`) with clearer logging.
- **Autostart** — improved autostart behavior.
- **Pitch shift** — improved pitch shift implementation (see commit `7bfdfa3`).
- **Themes** — default CSS variables and App background (layered gradients; prior `::before` overlay removed).
- **Updates** — in-app update notification pop-up disabled (fork uses its own release flow).
- **Dependencies** — package updates (`eb18b6c`).

### Fixed

- Avoid panic/crash when expected bundle files are missing.
- Safer startup when bundles are absent.

---

## Commit range (fork-only)

| Commit     | Date       | Subject |
|-----------|------------|---------|
| `891eb36` | 2026-04-27 | Rebrand project to keyboardsounds-prime |
| `961ee66` | 2026-04-27 | Change module path, add audio recovery & refactors |
| `eb18b6c` | 2026-04-26 | Package updates |
| `6f0c441` | 2026-04-26 | Improved autostart |
| `7bfdfa3` | 2026-04-26 | Improved pitch shift and added persistent random pitch shift |
| `4afb2f1` | 2026-04-25 | Refactor theme system and add custom themes UI |
| `861c53c` | 2026-04-25 | Disable update pop-up |
| `9aa143b` | 2026-04-25 | Don't panic crash when bundles are not there |
