package maloutput

import (
	"os"
	"strconv"
	"time"
)

// Env-backed tunables for output latency and recovery (defaults match prior behavior).
// See README "Audio output (advanced)".

func envDurationMs(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	ms, err := strconv.Atoi(v)
	if err != nil || ms < 0 {
		return def
	}
	return time.Duration(ms) * time.Millisecond
}

func envUint32(key string, def uint32) uint32 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseUint(v, 10, 32)
	if err != nil || n < 1 {
		return def
	}
	return uint32(n)
}

var (
	// EnumTTL is the minimum interval between malgo playback device enumerations in prePlayHealthCheck.
	EnumTTL = envDurationMs("KBS_AUDIO_ENUM_TTL_MS", 2000*time.Millisecond)
	// ResetDebounce is the minimum interval between automatic pipeline resets.
	ResetDebounce = envDurationMs("KBS_AUDIO_RESET_DEBOUNCE_MS", 400*time.Millisecond)
	// WinDeviceNotifyDebounce coalesces noisy WM_DEVICECHANGE storms on Windows.
	WinDeviceNotifyDebounce = envDurationMs("KBS_AUDIO_WIN_NOTIFY_DEBOUNCE_MS", 1500*time.Millisecond)
	// PlaybackPeriods is the miniaudio buffer period count (latency vs glitch tradeoff).
	PlaybackPeriods = envUint32("KBS_AUDIO_PERIODS", 2)
)
