package audio

import (
	"os"
	"strconv"
	"time"
)

// Env-tunable playback timing (see README). Initialized once at package load.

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

func envDurationMinutes(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	m, err := strconv.Atoi(v)
	if err != nil || m < 0 {
		return def
	}
	return time.Duration(m) * time.Minute
}

var (
	// BufferDuration sets miniaudio callback period (latency vs stability).
	BufferDuration = envDurationMs("KBS_AUDIO_BUFFER_MS", 5*time.Millisecond)
	// IdlePipelineResetThreshold reopens the device after this much play silence.
	IdlePipelineResetThreshold = envDurationMinutes("KBS_IDLE_RESET_MINUTES", 7*time.Minute)
)
