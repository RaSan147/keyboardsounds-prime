package maloutput

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gen2brain/malgo"
)

// Playback health:
// - Cheap: device.IsStarted() runs before every Play.
// - Expensive: malgo enumeration TTL-throttled on Play (EnumTTL).
// - Background poll (EndpointPollInterval) detects default endpoint changes without keypresses.
// - Recoveries funnel through requestPipelineRecover; default-device changes use the forced path.

type recoverReq struct {
	reason string
	force  bool
}

var (
	enumMu     sync.Mutex
	lastEnumAt time.Time

	endpointMu    sync.Mutex
	lastDefaultID malgo.DeviceID
	haveBaseline  bool

	lastResetNano       atomic.Int64
	lastOpenFailNano    atomic.Int64 // backoff after openDevice failure (automatic paths)
	suppressStopRecover atomic.Bool
	recoverBusy         atomic.Int32

	monitorCancel context.CancelFunc
	monitorWG     sync.WaitGroup

	recoverCh     chan recoverReq
	recoverWorker sync.Once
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
	enqueuePipelineRecover(reason, false)
}

// RequestPipelineRecoverForced skips debounce (user-visible recover: toggle playback, manager.Enable).
func RequestPipelineRecoverForced(reason string) error {
	enqueuePipelineRecover(reason, true)
	return nil
}

// RequestPipelineRecoverForcedIfInitialized skips debounce only when maloutput is already initialized.
func RequestPipelineRecoverForcedIfInitialized(reason string) error {
	initMu.Lock()
	ok := initialized
	initMu.Unlock()
	if !ok {
		return nil
	}
	return RequestPipelineRecoverForced(reason)
}

func startRecoverWorker() {
	recoverWorker.Do(func() {
		recoverCh = make(chan recoverReq, 1)
		go recoverWorkerLoop()
	})
}

func recoverWorkerLoop() {
	for {
		req := <-recoverCh
		for {
			runPipelineRecover(req.reason, req.force)
			select {
			case more := <-recoverCh:
				req = more
			default:
				goto next
			}
		}
	next:
	}
}

func enqueuePipelineRecover(reason string, force bool) {
	startRecoverWorker()
	if !force {
		now := time.Now().UnixNano()
		prev := lastResetNano.Load()
		if prev != 0 && time.Duration(now-prev) < ResetDebounce {
			slog.Debug("maloutput: pipeline recover skipped (debounced)", "reason", reason)
			return
		}
	}
	req := recoverReq{reason: reason, force: force}
	select {
	case recoverCh <- req:
	default:
		select {
		case <-recoverCh:
		default:
		}
		recoverCh <- req
	}
}

func waitRecoverWorkerIdle() {
	startRecoverWorker()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if recoverBusy.Load() == 0 && len(recoverCh) == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func openFailBackoffActive(reason string) bool {
	switch reason {
	case "recover_playback", "playback_output_device_change":
		return false
	}
	prev := lastOpenFailNano.Load()
	return prev != 0 && time.Since(time.Unix(0, prev)) < OpenFailBackoff
}

func runPipelineRecover(reason string, force bool) error {
	if openFailBackoffActive(reason) {
		slog.Debug("maloutput: pipeline recover skipped (open backoff)", "reason", reason)
		return nil
	}

	recoverBusy.Add(1)
	defer recoverBusy.Add(-1)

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
		if reason != "recover_playback" && reason != "playback_output_device_change" {
			lastOpenFailNano.Store(time.Now().UnixNano())
		}
		slog.Warn("maloutput: pipeline reset failed", "error", err)
		return err
	}
	lastOpenFailNano.Store(0)
	syncBaselineAfterRecover()
	return nil
}

func logRecover(reason string) {
	switch reason {
	case "malgo_device_stopped", "playback_device_not_running", "idle_silence":
		slog.Debug("maloutput: resetting audio pipeline", "reason", reason)
	default:
		slog.Info("maloutput: resetting audio pipeline", "reason", reason)
	}
}

func defaultPlaybackEndpoint(alloc *malgo.AllocatedContext) (malgo.DeviceInfo, bool, error) {
	infos, err := alloc.Devices(malgo.Playback)
	if err != nil {
		return malgo.DeviceInfo{}, false, err
	}
	for i := range infos {
		if infos[i].IsDefault != 0 {
			return infos[i], true, nil
		}
	}
	return malgo.DeviceInfo{}, false, nil
}

func bumpLastEnumAt() {
	enumMu.Lock()
	lastEnumAt = time.Now()
	enumMu.Unlock()
}

// checkDefaultPlaybackChanged returns true when the OS default playback endpoint differs from the baseline.
// When respectEnumTTL is true, enumeration is skipped until EnumTTL has elapsed (Play path only).
func checkDefaultPlaybackChanged(alloc *malgo.AllocatedContext, respectEnumTTL bool) bool {
	if respectEnumTTL {
		enumMu.Lock()
		stale := lastEnumAt.IsZero() || time.Since(lastEnumAt) >= EnumTTL
		enumMu.Unlock()
		if !stale {
			return false
		}
	}

	def, found, err := defaultPlaybackEndpoint(alloc)
	if err != nil || !found {
		return false
	}

	endpointMu.Lock()
	if !haveBaseline {
		lastDefaultID = def.ID
		haveBaseline = true
		endpointMu.Unlock()
		if respectEnumTTL {
			bumpLastEnumAt()
		}
		return false
	}
	changed := lastDefaultID != def.ID
	endpointMu.Unlock()

	if respectEnumTTL && !changed {
		bumpLastEnumAt()
	}
	return changed
}

func syncBaselineAfterRecover() {
	initMu.Lock()
	alloc := ctx
	initMu.Unlock()
	updatePlaybackEndpointBaseline(alloc)
}

// updatePlaybackEndpointBaseline records the current default playback device for health checks.
// alloc must be the active malgo context; it does not acquire initMu (safe while Init holds initMu).
func updatePlaybackEndpointBaseline(alloc *malgo.AllocatedContext) {
	if alloc == nil {
		return
	}
	def, found, err := defaultPlaybackEndpoint(alloc)
	if err != nil || !found {
		return
	}
	endpointMu.Lock()
	lastDefaultID = def.ID
	haveBaseline = true
	endpointMu.Unlock()

	bumpLastEnumAt()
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
		enqueuePipelineRecover("playback_device_not_running", false)
		return
	}

	prefMu.RLock()
	pref := preferredPlaybackDeviceID
	prefMu.RUnlock()
	if pref == "" {
		if checkDefaultPlaybackChanged(alloc, true) {
			_ = RequestPipelineRecoverForced("default_playback_device_changed")
		}
	}
}

// scheduleRecoverFromMalgoStop must not block the audio device thread.
func scheduleRecoverFromMalgoStop() {
	if suppressStopRecover.Load() {
		return
	}
	go func() {
		enqueuePipelineRecover("malgo_device_stopped", false)
	}()
}

func startEndpointMonitor() {
	ctx, cancel := context.WithCancel(context.Background())
	monitorCancel = cancel
	monitorWG.Add(1)
	go func() {
		defer monitorWG.Done()
		monitorDefaultPlaybackEndpoint(ctx)
	}()
}

func stopEndpointMonitor() {
	if monitorCancel != nil {
		monitorCancel()
		monitorWG.Wait()
		monitorCancel = nil
	}
}

func monitorDefaultPlaybackEndpoint(monitorCtx context.Context) {
	ticker := time.NewTicker(EndpointPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-monitorCtx.Done():
			return
		case <-ticker.C:
			initMu.Lock()
			alloc := ctx
			alive := initialized && alloc != nil
			initMu.Unlock()
			if !alive {
				continue
			}
			prefMu.RLock()
			pref := preferredPlaybackDeviceID
			prefMu.RUnlock()
			if pref != "" {
				_, ok, err := findPlaybackDeviceInfoByIDString(alloc, pref)
				if err != nil {
					continue
				}
				onFallback := PlaybackUsingFallback()
				if ok && onFallback {
					_ = RequestPipelineRecoverForced("preferred_playback_device_reconnected")
				} else if !ok && !onFallback {
					_ = RequestPipelineRecoverForced("preferred_playback_device_lost")
				}
			} else {
				if checkDefaultPlaybackChanged(alloc, false) {
					_ = RequestPipelineRecoverForced("default_playback_device_changed")
				}
			}
		}
	}
}
