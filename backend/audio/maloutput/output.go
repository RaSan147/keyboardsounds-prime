// Package maloutput drives playback via miniaudio (malgo) instead of oto/beep speaker.
// It keeps the same mixer + sample pull model as the old speaker path for overlapping key sounds.
package maloutput

import (
	"errors"
	"runtime"
	"sync"

	"github.com/gen2brain/malgo"
	beep "github.com/gopxl/beep/v2"
)

const channelCount = 2

var (
	mu    sync.Mutex
	mixer beep.Mixer

	ctx              *malgo.AllocatedContext
	device           *malgo.Device
	bufferFrames     uint32 // period length in frames (preserved for ResetPlayerPipeline)
	sampleRateStored beep.SampleRate

	floatScratch [][2]float64

	initialized bool
	initMu      sync.Mutex
)

// Init initializes miniaudio playback. Call at most once per process.
func Init(sr beep.SampleRate, bufferSizeInSamples int) error {
	initMu.Lock()
	defer initMu.Unlock()

	if initialized {
		return errors.New("maloutput: already initialized")
	}

	var backends []malgo.Backend
	switch runtime.GOOS {
	case "windows":
		// Prefer WASAPI shared mode (matches typical desktop output); avoids DSOUND/WinMM fallback quirks.
		backends = []malgo.Backend{malgo.BackendWasapi}
	case "darwin":
		backends = []malgo.Backend{malgo.BackendCoreaudio}
	default:
		backends = nil
	}

	var err error
	ctx, err = malgo.InitContext(backends, malgo.ContextConfig{}, nil)
	if err != nil {
		return err
	}

	sampleRateStored = sr

	bufferFrames = uint32(bufferSizeInSamples)
	if bufferFrames < 64 {
		bufferFrames = 64
	}

	err = openDevice(sr)
	if err != nil {
		_ = ctx.Uninit()
		ctx.Free()
		ctx = nil
		return err
	}

	floatScratch = make([][2]float64, bufferFrames*2)

	initialized = true
	updatePlaybackEndpointBaseline(ctx)
	startEndpointMonitor()
	startWindowsDeviceNotifications()
	return nil
}

func openDevice(sr beep.SampleRate) error {
	prefMu.RLock()
	pref := preferredPlaybackDeviceID
	prefMu.RUnlock()

	cbs := malgo.DeviceCallbacks{
		Data: func(pOutput, _ []byte, frameCount uint32) {
			fillPlayback(pOutput, frameCount)
		},
		Stop: scheduleRecoverFromMalgoStop,
	}

	buildDC := func() malgo.DeviceConfig {
		dc := malgo.DefaultDeviceConfig(malgo.Playback)
		dc.PerformanceProfile = malgo.LowLatency
		dc.Playback.Format = malgo.FormatS16
		dc.Playback.Channels = channelCount
		dc.SampleRate = uint32(sr)
		dc.PeriodSizeInFrames = bufferFrames
		dc.Periods = PlaybackPeriods
		if runtime.GOOS == "linux" {
			dc.Alsa.NoMMap = 1
		}
		return dc
	}

	tryOpen := func(useSpecific bool, id malgo.DeviceID) (*malgo.Device, error) {
		dc := buildDC()
		if useSpecific {
			dc.Playback.DeviceID = playbackDeviceIDPtr(id)
		} else {
			dc.Playback.DeviceID = nil
		}
		return malgo.InitDevice(ctx.Context, dc, cbs)
	}

	var dev *malgo.Device
	var err error

	if pref != "" {
		info, found, ferr := findPlaybackDeviceInfoByIDString(ctx, pref)
		if ferr != nil {
			return ferr
		}
		if found {
			dev, err = tryOpen(true, info.ID)
			if err != nil {
				dev, err = tryOpen(false, malgo.DeviceID{})
				if err != nil {
					return err
				}
				setPlaybackUsingFallback(true)
			} else {
				setPlaybackUsingFallback(false)
			}
		} else {
			setPlaybackUsingFallback(true)
			dev, err = tryOpen(false, malgo.DeviceID{})
			if err != nil {
				return err
			}
		}
	} else {
		dev, err = tryOpen(false, malgo.DeviceID{})
		if err != nil {
			return err
		}
		setPlaybackUsingFallback(false)
	}

	if err := dev.Start(); err != nil {
		dev.Uninit()
		return err
	}

	device = dev
	return nil
}

func fillPlayback(pOutput []byte, frameCount uint32) {
	n := int(frameCount)
	if cap(floatScratch) < n {
		floatScratch = make([][2]float64, n)
	} else {
		floatScratch = floatScratch[:n]
	}

	mu.Lock()
	_, _ = mixer.Stream(floatScratch)
	mu.Unlock()

	frameBytes := channelCount * 2 // S16 stereo
	outIdx := 0
	for i := 0; i < n; i++ {
		if outIdx+frameBytes > len(pOutput) {
			break
		}
		for c := 0; c < channelCount; c++ {
			v := clamp(floatScratch[i][c], -1, 1)
			s := int16(v * (1<<15 - 1))
			pOutput[outIdx] = byte(s)
			pOutput[outIdx+1] = byte(s >> 8)
			outIdx += 2
		}
	}
	for outIdx < len(pOutput) {
		pOutput[outIdx] = 0
		outIdx++
	}
}

func clamp(val, lo, hi float64) float64 {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

// Play mixes streamers into the output (non-blocking).
func Play(s ...beep.Streamer) {
	prePlayHealthCheck()
	mu.Lock()
	mixer.Add(s...)
	mu.Unlock()
}

// Clear removes pending streamers from the mixer.
func Clear() {
	mu.Lock()
	mixer.Clear()
	mu.Unlock()
}

// ResetPlayerPipeline stops the device and opens a fresh playback device on the default endpoint.
func ResetPlayerPipeline() error {
	resetEndpointCache()

	suppressStopRecover.Store(true)
	defer suppressStopRecover.Store(false)

	initMu.Lock()
	if !initialized || ctx == nil {
		initMu.Unlock()
		return nil
	}
	sr := sampleRateStored
	alloc := ctx
	oldDev := device
	device = nil
	initMu.Unlock()

	if oldDev != nil {
		_ = oldDev.Stop()
		oldDev.Uninit()
	}

	Clear()

	initMu.Lock()
	defer initMu.Unlock()
	if !initialized || ctx == nil || ctx != alloc {
		return nil
	}
	return openDevice(sr)
}

// Close stops playback and releases the miniaudio context.
func Close() {
	stopEndpointMonitor()
	stopWindowsDeviceNotifications()
	waitRecoverWorkerIdle()

	suppressStopRecover.Store(true)
	defer suppressStopRecover.Store(false)

	resetEndpointCache()

	initMu.Lock()
	defer initMu.Unlock()

	if !initialized {
		return
	}

	if device != nil {
		_ = device.Stop()
		device.Uninit()
		device = nil
	}

	_ = ctx.Uninit()
	ctx.Free()
	ctx = nil

	Clear()
	initialized = false
}
