package app

import (
	"fmt"
	"log/slog"
	"math/rand"
	"strings"

	"github.com/RaSan147/keyboardsounds-prime/backend/audio"
	"github.com/RaSan147/keyboardsounds-prime/backend/listener/listenertypes"
)

// mouseEventWorker processes mouse button events and plays the corresponding audio.
func (m *Application) mouseEventWorker() {
	defer func() {
		slog.Info("Mouse event worker stopped")
		m.eventWorkerWg.Done()
	}()

	if m.mouseListener == nil {
		return
	}

	eventsChan := m.mouseListener.Events()
	// Listen for mouse button events.
	for {
		select {
		case <-m.listenerCtx.Done():
			// Context cancelled, stop processing events
			return
		case event, ok := <-eventsChan:
			if !ok {
				// Channel closed, stop processing events
				return
			}

			go func(e listenertypes.ButtonEvent) {
				if m.shouldPlayMouse() {
					go m.playAudioForButtonEvent(e)
				}
			}(event)
		}
	}
}

// shouldPlayMouse checks if the audio should be played for the current mouse profile.
//
// It checks if a mouse profile is currently loaded into memory and if the currently
// focused application has a mouse profile set.
func (m *Application) shouldPlayMouse() bool {
	if m.mouseProfile != nil {
		m.currentProfilesLock.RLock()
		shouldPlay := m.currentProfiles.Mouse != nil
		m.currentProfilesLock.RUnlock()

		return shouldPlay
	}

	return false
}

// playAudioForButtonEvent plays audio for a mouse button event.
//
// Before playing the audio, this function applies any configured audio effects and volume to the audio.
func (m *Application) playAudioForButtonEvent(e listenertypes.ButtonEvent) {
	m.mousePitchShiftConfig.Lock.RLock()
	pitchShiftEnabled := m.mousePitchShiftConfig.Enabled
	pitchLower := m.mousePitchShiftConfig.Lower
	pitchUpper := m.mousePitchShiftConfig.Upper
	pitchPersistentRandom := m.mousePitchShiftConfig.PersistentRandom
	pitchSeed := m.mousePitchShiftConfig.Seed
	m.mousePitchShiftConfig.Lock.RUnlock()

	sound, err := m.getAudioForButtonEvent(e, pitchPersistentRandom, pitchSeed)
	if err != nil {
		slog.Error("failed to get audio for button event", "error", err)
		return
	}

	if sound == nil {
		return
	}

	fx := audio.EffectsConfig{}

	if pitchShiftEnabled {
		pitchCfg := &audio.PitchConfig{
			SemitoneRange: [2]float64{pitchLower, pitchUpper},
		}
		if pitchPersistentRandom {
			st := deterministicFloatInRange(
				pitchSeed,
				fmt.Sprintf("mouse-pitch:%s", strings.ToLower(string(e.Button))),
				pitchLower,
				pitchUpper,
			)
			pitchCfg.FixedSemitone = &st
		}
		fx.Pitch = pitchCfg
	}

	m.mousePanConfig.Lock.RLock()
	panOn := m.mousePanConfig.Enabled
	m.mousePanConfig.Lock.RUnlock()
	if panOn {
		fx.Pan = &audio.PanConfig{Pan: rand.Float64()*2 - 1}
	}

	m.mouseEqualizerConfig.Lock.RLock()
	eqEnabled := m.mouseEqualizerConfig.Enabled
	eqConfig := m.mouseEqualizerConfig.Config.Copy()
	m.mouseEqualizerConfig.Lock.RUnlock()
	if eqEnabled {
		fx.Equalizer = eqConfig
	}

	m.mouseDopplerConfig.Lock.RLock()
	dopplerEnabled := m.mouseDopplerConfig.Enabled
	dopplerConfig := m.mouseDopplerConfig.Config.Copy()
	m.mouseDopplerConfig.Lock.RUnlock()
	if dopplerEnabled {
		fx.Doppler = dopplerConfig
	}

	// Apply volume effect
	m.mouseVolumeLock.RLock()
	fx.Volume = &audio.VolumeConfig{
		Volume: m.mouseVolume,
	}
	m.mouseVolumeLock.RUnlock()

	err = m.audioPlayer.Play(sound, fx)
	if err != nil {
		slog.Error("failed to play audio", "error", err)
	}
}

// getAudioForButtonEvent gets the audio file for a given button event.
//
// The audio file is chosen based on the following priority:
// 1. If the button is in the m.mouseProfile.Buttons.Other map, the audio file is chosen from the map.
// 2. If the button is not in the m.mouseProfile.Buttons.Other map, the default audio file is chosen.
// 3. If there are no audio files in the m.mouseProfile.Buttons.Other map or m.mouseProfile.Buttons.Default is not set, an error is returned.
func (m *Application) getAudioForButtonEvent(event listenertypes.ButtonEvent, persistentRandom bool, seed uint64) (*audio.Audio, error) {
	m.mouseProfileLock.RLock()
	defer m.mouseProfileLock.RUnlock()

	if m.mouseProfile == nil {
		return nil, fmt.Errorf("no mouse profile set")
	}

	if len(m.mouseProfile.Sources) < 1 {
		return nil, fmt.Errorf("no sources found for mouse profile")
	}

	sourceID, err := m.pickMouseSourceID(m.mouseProfile, event, persistentRandom, seed)
	if err != nil {
		return nil, err
	}

	sourceConfig, ok := m.mouseProfileSources[sourceID]
	if !ok {
		return nil, fmt.Errorf("source config not found for source %s", sourceID)
	}

	if event.Action == listenertypes.ActionRelease {
		if sourceConfig.Release != nil {
			return m.mouseProfileAudioCache[*sourceConfig.Release], nil
		}

		return nil, nil
	}

	if sourceConfig.Press != nil {
		return m.mouseProfileAudioCache[*sourceConfig.Press], nil
	}

	return nil, nil
}
