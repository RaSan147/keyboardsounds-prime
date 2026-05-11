package maloutput

import (
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gen2brain/malgo"
)

// Playback health: event-driven checks on each sound (no background ticker).
// - Cheap: device.IsStarted() runs before every Play.
// - Expensive: malgo enumeration TTL-throttled (EnumTTL).
// - Recoveries funnel through requestPipelineRecover with debouncing.

var (
	enumMu     sync.Mutex
	lastEnumAt time.Time

	endpointMu    sync.Mutex
	lastDefaultID malgo.DeviceID
	haveBaseline  bool

	lastResetNano       atomic.Int64
	suppressStopRecover atomic.Bool

	lastWinNotifyNano atomic.Int64 // windows device notify debounce (set from device_notify_windows.go)
)

func resetEndpointCache() {
	endpointMu.Lock()
	haveBaseline = false
	endpointMu.Unlock()

	enumMu.Lock()
	lastEnumAt = time.Time{}
	enumMu.Unlock()
}

// RequestPipelineRecover requests a debounced pipeline reopen (automatic paths: health, idle, malgo Stop).
func RequestPipelineRecover(reason string) {
	_ = requestPipelineRecover(reason, false)
}

// RequestPipelineRecoverForced skips debounce (user-visible recover: toggle playback, manager.Enable).
func RequestPipelineRecoverForced(reason string) error {
	return requestPipelineRecover(reason, true)
}

func requestPipelineRecover(reason string, force bool) error {
	now := time.Now().UnixNano()
	if !force {
		prev := lastResetNano.Load()
		if prev != 0 && time.Duration(now-prev) < ResetDebounce {
			slog.Debug("maloutput: pipeline recover skipped (debounced)", "reason", reason)
			return nil
		}
	}
	lastResetNano.Store(now)

	logRecover(reason)
	if err := ResetPlayerPipeline(); err != nil {
		slog.Warn("maloutput: pipeline reset failed", "error", err)
		return err
	}
	syncBaselineAfterRecover()
	return nil
}

func logRecover(reason string) {
	switch reason {
	case "malgo_device_stopped", "playback_device_not_running", "idle_silence":
		slog.Debug("maloutput: resetting audio pipeline", "reason", reason)
	case "windows_device_notification":
		slog.Info("maloutput: resetting audio pipeline", "reason", reason)
	case "recover_playback", "default_playback_device_changed":
		slog.Info("maloutput: resetting audio pipeline", "reason", reason)
	default:
		slog.Info("maloutput: resetting audio pipeline", "reason", reason)
	}
}

func syncBaselineAfterRecover() {
	initMu.Lock()
	alloc := ctx
	initMu.Unlock()
	if alloc == nil {
		return
	}
	infos, err := alloc.Devices(malgo.Playback)
	if err != nil {
		return
	}
	for i := range infos {
		if infos[i].IsDefault != 0 {
			endpointMu.Lock()
			lastDefaultID = infos[i].ID
			haveBaseline = true
			endpointMu.Unlock()

			enumMu.Lock()
			lastEnumAt = time.Now()
			enumMu.Unlock()
			return
		}
	}
}

// prePlayHealthCheck runs before scheduling samples.
func prePlayHealthCheck() {
	initMu.Lock()
	alive := initialized && ctx != nil
	alloc := ctx
	dev := device
	initMu.Unlock()

	if !alive || alloc == nil {
		return
	}

	if dev != nil && !dev.IsStarted() {
		requestPipelineRecover("playback_device_not_running", false)
		return
	}

	now := time.Now()
	enumMu.Lock()
	stale := lastEnumAt.IsZero() || now.Sub(lastEnumAt) >= EnumTTL
	enumMu.Unlock()
	if !stale {
		return
	}

	infos, err := alloc.Devices(malgo.Playback)
	if err != nil {
		return
	}

	enumMu.Lock()
	lastEnumAt = now
	enumMu.Unlock()

	var def malgo.DeviceInfo
	found := false
	for i := range infos {
		if infos[i].IsDefault != 0 {
			def = infos[i]
			found = true
			break
		}
	}
	if !found {
		return
	}

	endpointMu.Lock()
	if !haveBaseline {
		lastDefaultID = def.ID
		haveBaseline = true
		endpointMu.Unlock()
		return
	}
	changed := lastDefaultID != def.ID
	endpointMu.Unlock()

	if changed {
		requestPipelineRecover("default_playback_device_changed", false)
	}
}

// scheduleRecoverFromMalgoStop must not block the audio device thread.
func scheduleRecoverFromMalgoStop() {
	if suppressStopRecover.Load() {
		return
	}
	go func() {
		requestPipelineRecover("malgo_device_stopped", false)
	}()
}
