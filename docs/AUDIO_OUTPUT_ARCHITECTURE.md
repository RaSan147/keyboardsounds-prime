# Audio output architecture — change notes for developers & AI assistants

This document describes **how keyboard/mouse sounds reach the speakers** after the migration away from **gopxl/beep/speaker + ebitengine/oto** to **miniaudio (malgo)**, and how **recovery, device changes, and tuning** are handled. It is the reference for code review, debugging, and future work (e.g. explicit output device selection).

---

## 1. What changed (high level)

| Before | After |
|--------|--------|
| `github.com/gopxl/beep/v2/speaker` → **oto** (WASAPI on Windows) | `backend/audio/maloutput` → **gen2brain/malgo** (miniaudio) |
| Single global oto **Context**; `RecoverPlayback` = `speaker.Resume()` + `Clear()` | `ResetPlayerPipeline` = stop device, `Uninit`, **re-`InitDevice` + `Start`** on the same miniaudio context |
| No systematic handling for **default device change** or **silent stalls** | **Unified recovery funnel**, optional **Windows plug/unplug notifications**, **TTL-throttled enumeration on Play**, **lightweight default-endpoint poll**, **idle reopen**, **`Stop` callback** |

**Decode and DSP are unchanged:** profiles still use **gopxl/beep** for decoding (`mp3`/`wav`), resampling, buffers, effects (EQ, pitch, etc.). Only the **final PCM output path** switched from beep’s `speaker` package to **maloutput**.

**CGO:** **malgo requires CGO** (C toolchain). Builds must use **`CGO_ENABLED=1`** (default on many Unix installs; on Windows use **GCC** on `PATH`, e.g. MSYS2 MinGW — typical for Wails).

---

## 2. Package and file map

| Path | Role |
|------|------|
| [`backend/audio/audio.go`](../backend/audio/audio.go) | `AudioPlayer` implementation: `Init` via `maloutput.Init`, `Play` → `maloutput.Play`, `RecoverPlayback` → `RequestPipelineRecoverForced`, idle → `RequestPipelineRecover` |
| [`backend/audio/env_tunables.go`](../backend/audio/env_tunables.go) | `BufferDuration`, `IdlePipelineResetThreshold` from env (see §7) |
| [`backend/audio/maloutput/output.go`](../backend/audio/maloutput/output.go) | miniaudio **context**, **device**, `openDevice`, **data callback** (`fillPlayback`), `ResetPlayerPipeline`, `Close` |
| [`backend/audio/maloutput/recover.go`](../backend/audio/maloutput/recover.go) | `prePlayHealthCheck`, default-endpoint **monitor** goroutine, `requestPipelineRecover`, `RequestPipelineRecover` / `RequestPipelineRecoverForced`, `syncBaselineAfterRecover`, `scheduleRecoverFromMalgoStop` |
| [`backend/audio/maloutput/tunables.go`](../backend/audio/maloutput/tunables.go) | `EnumTTL`, `EndpointPollInterval`, `ResetDebounce`, `PlaybackPeriods` from env |
| [`backend/audio/maloutput/device_notify_windows.go`](../backend/audio/maloutput/device_notify_windows.go) | `//go:build windows` — no-op (endpoint monitor handles device changes; avoids hidden-window USB notify) |
| [`backend/audio/maloutput/notify_stub.go`](../backend/audio/maloutput/notify_stub.go) | `//go:build !windows` — no-op `start`/`stop` |
| [`backend/app/app.go`](../backend/app/app.go) | `Application.Enable` calls `recoverAudioOutput` → `audioPlayer.RecoverPlayback()` → `RequestPipelineRecoverForced` |

**Removed from the main hot path:** `beep/speaker` and direct **oto** use in app code. **oto** may still appear in **`go.sum`** as a **transitive** dependency of **gopxl/beep**; that is expected until beep’s module graph changes.

---

## 3. End-to-end data flow

```mermaid
flowchart TB
  subgraph input [Input path]
    KL[Keyboard/Mouse listeners]
    EW[event workers]
    PAF[playAudioForKeyEvent / Button]
  end
  subgraph audio_pkg [package audio]
    AP[AudioPlayer.Play]
    Idle[idle check maybeResetPipelineAfterIdle]
    FX[effects chain on beep.Streamer]
    MOPLAY[maloutput.Play]
  end
  subgraph mal [package maloutput]
    PPH[prePlayHealthCheck]
    MIX[mixer.Add streamers]
    DEV[malgo Device Data callback]
    MIXS[mixer.Stream float64]
    PCM[S16 LE stereo to device buffer]
  end
  KL --> EW --> PAF --> AP
  AP --> Idle --> FX --> MOPLAY
  MOPLAY --> PPH --> MIX
  DEV --> MIXS --> PCM
  MIX --> MIXS
```

1. **Events** arrive in workers; **short clips** are represented as **beep.Streamer** chains (decoded buffers + effects).
2. **`maloutput.Play(streamer)`** adds streamers to a global **`beep.Mixer`** (same concurrency model as old `speaker.Play`).
3. The **miniaudio device** pulls PCM in the **Data** callback: **`mixer.Stream`** mixes active streamers into float samples, then **`fillPlayback`** converts to **interleaved S16** for malgo.

**Sample rate** matches project constants in [`backend/audio/effects.go`](../backend/audio/effects.go) (`sampleRate` / 44100 Hz path).

---

## 4. Initialization and latency

- **`maloutput.Init(sr, bufferSizeInSamples)`** runs **once** per process (`audioPlayerImpl.ensureInitialized`).
- **`bufferSizeInSamples`** = `sampleRate.N(BufferDuration)` where **`BufferDuration`** defaults to **5 ms** (`KBS_AUDIO_BUFFER_MS`).
- **`PeriodSizeInFrames`** is derived from that buffer; **`PlaybackPeriods`** (`KBS_AUDIO_PERIODS`, default **2**) trades **queued latency vs glitch resistance**.
- Windows uses **`BackendWasapi`** only for the malgo context (see `output.go`) to align with typical desktop routing.

---

## 5. Recovery funnel (single entry point)

All automatic and many manual recoveries go through **`requestPipelineRecover(reason, force)`** in [`recover.go`](../backend/audio/maloutput/recover.go):

1. **Debounce** (unless `force`): if last reset was within **`ResetDebounce`** (`KBS_AUDIO_RESET_DEBOUNCE_MS`, default **400 ms**), skip (debug log).
2. **`ResetPlayerPipeline()`**: see §6.
3. **`syncBaselineAfterRecover()`** (or **`updatePlaybackEndpointBaseline(ctx)`** from **`Init`**, which must not take **`initMu`** while **`Init` already holds it**): enumerate **`malgo.Context.Devices(Playback)`**, find **default** endpoint, update **`lastDefaultID`** and **`lastEnumAt`** so **`prePlayHealthCheck`** does not immediately re-fire enumeration.

**Exported APIs:**

| Function | Debounce | Typical callers |
|----------|----------|-----------------|
| `RequestPipelineRecover(reason)` | Yes | Idle silence, device-not-running check, malgo Stop (async) |
| `RequestPipelineRecoverForced(reason)` | No | **`RecoverPlayback`**, **default playback device changed** (monitor + `prePlayHealthCheck`), **Windows device notify** (after callback debounce) |

**Reason strings** are used for logging (`logRecover`): routine paths often **Debug**, user-visible / routing changes often **Info**. See `logRecover` for the exact mapping.

---

## 6. `ResetPlayerPipeline` and suppression

**`ResetPlayerPipeline`**:

1. **`resetEndpointCache()`** — clears endpoint baseline + enum TTL state so the next check can re-learn defaults.
2. **`suppressStopRecover`** set **true** — avoids treating intentional **`Stop`** during teardown as “device died”.
3. Under **`initMu`**: **`device.Stop()`**, **`Uninit`**, **`mixer.Clear()`**, then **`openDevice`** again.

**`malgo.DeviceCallbacks.Stop`** is wired to **`scheduleRecoverFromMalgoStop`**: it **must not block** the backend thread — implementation **dispatches a goroutine** that calls **`RequestPipelineRecover("malgo_device_stopped")`** (debounced). **`suppressStopRecover`** skips scheduling when we are intentionally stopping the device inside **`ResetPlayerPipeline`** / **`Close`**.

---

## 7. Environment variables (tuning)

Environment variables are summarized in §7 below (same keys as `backend/audio/env_tunables.go` and `maloutput/tunables.go`).

| Variable | Package | Meaning |
|----------|---------|---------|
| `KBS_AUDIO_BUFFER_MS` | `audio` (`env_tunables.go`) | Callback period (latency vs stability). |
| `KBS_IDLE_RESET_MINUTES` | `audio` | After this many minutes **without** scheduling sounds, **`RequestPipelineRecover("idle_silence")`**. |
| `KBS_AUDIO_ENUM_TTL_MS` | `maloutput` (`tunables.go`) | Minimum time between **`Context.Devices`** calls inside **`prePlayHealthCheck`**. |
| `KBS_AUDIO_ENDPOINT_POLL_MS` | `maloutput` | Interval for the **background default playback endpoint** check (separate from **`EnumTTL`**). |
| `KBS_AUDIO_RESET_DEBOUNCE_MS` | `maloutput` | Minimum gap between **debounced** automatic resets. |
| `KBS_AUDIO_PERIODS` | `maloutput` | miniaudio **`periods`** (buffer queue depth). |

Env is read **at package `init`** for these vars; restart the process to apply changes.

---

## 8. Health checks (Play path + default-endpoint monitor)

**`prePlayHealthCheck`** runs at the start of **`maloutput.Play`**:

1. **Cheap:** if **`device.IsStarted()`** is false → **`requestPipelineRecover("playback_device_not_running")`**.
2. **Expensive (TTL):** if **`EnumTTL`** elapsed, **`Devices(Playback)`**, compare **default** device **`ID`** to **`lastDefaultID`** → **`RequestPipelineRecoverForced("default_playback_device_changed")`** if changed.

A **separate goroutine** (started from **`maloutput.Init`**, stopped in **`Close`**) polls the default playback endpoint on **`EndpointPollInterval`** (`KBS_AUDIO_ENDPOINT_POLL_MS`, default **1s**) so **default device** changes are noticed **without** keypresses.

---

## 9. Windows device notifications

**File:** [`device_notify_windows.go`](../backend/audio/maloutput/device_notify_windows.go) (`//go:build windows`).

USB plug/unplug via a **hidden Win32 message window** was removed (previously **`arduino/go-win32-utils`**, a common AV heuristic). **Default playback endpoint** changes are detected by the **endpoint monitor** (§8) instead.

---

## 10. Idle reopen (`audio` layer)

**`maybeResetPipelineAfterIdle`** (in [`audio.go`](../backend/audio/audio.go)) runs **before** building the streamer on each **`Play`**. It tracks **`lastPlayUnixNs`**; if elapsed time ≥ **`IdlePipelineResetThreshold`**, it calls **`RequestPipelineRecover("idle_silence")`** (debounced). This addresses **long idle silent stalls** without requiring user toggle.

---

## 11. Interaction with `Application.Enable`

[`Application.Enable`](../backend/app/app.go) calls **`recoverAudioOutput()`** → **`audioPlayer.RecoverPlayback()`** → **`RequestPipelineRecoverForced("recover_playback")`** when the user enables playback or calls Enable while already enabled (same as “kick the pipeline” after sleep/driver weirdness).

---

## 12. Pitfalls for future changes

1. **Do not block** inside the malgo **Data** or **Stop** callbacks; recovery from Stop is **async**.
2. **`suppressStopRecover`** must wrap **any** intentional **`Stop`/`Uninit`** path that could invoke **Stop**, or you risk **re-entrant recover storms**.
3. **`initMu` is not re-entrant:** do not call **`syncBaselineAfterRecover()`** (or anything that **`Lock`s `initMu`**) from inside **`maloutput.Init`** while **`Init` holds `initMu`** — use **`updatePlaybackEndpointBaseline(ctx)`** with the context pointer already in scope.
4. **Cross-compiling** without CGO (e.g. `CGO_ENABLED=0`) **will fail** for packages importing **malgo**.
5. **Enumeration cost:** lowering **`EnumTTL`** improves responsiveness to **default device** changes but increases work on **every key burst** once TTL expires — balance with Windows notifications + debounces.
6. **Exclusive WASAPI / explicit `DeviceID`:** malgo supports **`DeviceConfig.Playback.DeviceID`**; not wired yet — would require UI + persistence (see plan out-of-scope items).

---

## 13. Related docs

- Release notes summary: [**CHANGELOG**](../CHANGELOG.md) Unreleased / audio pipeline bullet.
- **Build / CGO:** malgo requires a C toolchain (`CGO_ENABLED=1`); typical Wails Windows setups use GCC on `PATH` (e.g. MSYS2 MinGW).

---

## 14. Quick reference: “sound died” checklist

1. **Toggle playback off/on** — exercises **`RequestPipelineRecoverForced`**.
2. **Logs** — search for `maloutput: resetting audio pipeline` / `pipeline reset failed`.
3. **Default output changed** — verify **`prePlayHealthCheck`** / **endpoint monitor** (`default_playback_device_changed`) or Windows notify (`windows_device_notification`).
4. **Long idle** — **`idle_silence`** path; tune **`KBS_IDLE_RESET_MINUTES`**.
5. **Driver/USB** — OS-level issues may still require replug or reboot; this stack only **reopens** the miniaudio device on the **current default** (unless explicit device ID is added later).
