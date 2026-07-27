package audio

import (
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/RaSan147/keyboardsounds-prime/backend/audio/maloutput"
	beep "github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/wav"
)

// Audio represents an audio file.
type Audio struct {
	buffer *beep.Buffer
}

// NewAudio creates a new audio file from a given format and file.
func NewAudio(formatType AudioFormat, file io.ReadCloser) (*Audio, error) {
	var (
		streamer beep.StreamSeekCloser
		format   beep.Format
		err      error
	)

	switch formatType {
	case MP3:
		streamer, format, err = mp3.Decode(file)
	case WAV:
		streamer, format, err = wav.Decode(file)
	default:
		return nil, fmt.Errorf("invalid audio format: %s", formatType)
	}

	if err != nil {
		return nil, err
	}

	defer streamer.Close()

	var finalStreamer beep.Streamer = streamer
	if format.SampleRate != sampleRate {
		finalStreamer = beep.Resample(4, format.SampleRate, sampleRate, streamer)
	}

	buffer := beep.NewBuffer(format)
	buffer.Append(finalStreamer)

	return &Audio{buffer}, nil
}

// AudioPlayer is an interface for playing audio files.
type AudioPlayer interface {
	Play(audio *Audio, effects EffectsConfig) error
	// RecoverPlayback reopens the output pipeline (same as toggling playback); initializes audio on first use.
	RecoverPlayback() error
}

var (
	audioPlayer     AudioPlayer
	audioPlayerOnce sync.Once
)

type audioPlayerImpl struct {
	initialized    bool
	initMutex      sync.Mutex
	lastPlayUnixNs atomic.Int64 // 0 until first Play
}

// GetAudioPlayer retrieves the audio player instance
func GetAudioPlayer() AudioPlayer {
	audioPlayerOnce.Do(func() {
		audioPlayer = &audioPlayerImpl{}
	})

	return audioPlayer
}

// ensureInitialized initializes the speaker if it hasn't been initialized yet.
// This is thread-safe and will only initialize once.
func (a *audioPlayerImpl) ensureInitialized() error {
	a.initMutex.Lock()
	defer a.initMutex.Unlock()

	if a.initialized {
		return nil
	}

	err := maloutput.Init(sampleRate, sampleRate.N(BufferDuration))
	if err != nil {
		return err
	}

	a.initialized = true
	return nil
}

func (a *audioPlayerImpl) RecoverPlayback() error {
	if err := a.ensureInitialized(); err != nil {
		return err
	}
	return maloutput.RequestPipelineRecoverForced("recover_playback")
}

func (a *audioPlayerImpl) Play(audio *Audio, effects EffectsConfig) error {
	// Ensure speaker is initialized (thread-safe, only initializes once)
	if err := a.ensureInitialized(); err != nil {
		return err
	}

	a.maybeResetPipelineAfterIdle()

	var streamer beep.Streamer = audio.buffer.Streamer(0, audio.buffer.Len())

	// Apply effects to streamer.
	for _, effect := range registeredEffects {
		streamer = effect.Apply(effects, streamer)
	}

	// Play the audio - non-blocking and supports simultaneous playback
	maloutput.Play(streamer)

	return nil
}

func (a *audioPlayerImpl) maybeResetPipelineAfterIdle() {
	prev := a.lastPlayUnixNs.Load()
	now := time.Now()
	if prev != 0 && now.Sub(time.Unix(0, prev)) >= IdlePipelineResetThreshold {
		maloutput.RequestPipelineRecover("idle_silence")
	}
	a.lastPlayUnixNs.Store(now.UnixNano())
}

// PlaybackOutputDeviceInfo describes one playback output (settings UI).
type PlaybackOutputDeviceInfo = maloutput.PlaybackOutputDeviceInfo

// ListPlaybackOutputDevices returns playback devices; initializes audio output if needed.
func ListPlaybackOutputDevices() ([]PlaybackOutputDeviceInfo, error) {
	a := GetAudioPlayer().(*audioPlayerImpl)
	if err := a.ensureInitialized(); err != nil {
		return nil, err
	}
	return maloutput.ListPlaybackOutputDevices()
}

// SetPreferredPlaybackOutputDevice sets the device id (empty = OS default) and reopens the stream if already running.
func SetPreferredPlaybackOutputDevice(id string) error {
	maloutput.SetPreferredPlaybackDeviceID(id)
	return maloutput.RequestPipelineRecoverForcedIfInitialized("playback_output_device_change")
}

// ApplyPreferredPlaybackOutputDeviceOnStartup stores routing before the first maloutput Init.
func ApplyPreferredPlaybackOutputDeviceOnStartup(id string) {
	maloutput.SetPreferredPlaybackDeviceID(id)
}

// PreferredPlaybackOutputDevice returns the in-memory preferred device id.
func PreferredPlaybackOutputDevice() string {
	return maloutput.PreferredPlaybackDeviceID()
}

// PlaybackOutputUsingFallback reports whether output fell back to the OS default while a specific device remains selected.
func PlaybackOutputUsingFallback() bool {
	return maloutput.PlaybackUsingFallback()
}
