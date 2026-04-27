package manager

import (
	"fmt"
	"log/slog"
	"math/rand"
	"strings"

	"github.com/RaSan147/keyboardsounds-prime/backend/audio"
	"github.com/RaSan147/keyboardsounds-prime/backend/hotkeys"
	"github.com/RaSan147/keyboardsounds-prime/backend/key"
	"github.com/RaSan147/keyboardsounds-prime/backend/listener/listenertypes"
	"github.com/samber/lo"
)

func (m *Manager) keyboardEventWorker() {
	defer func() {
		slog.Info("Keyboard event worker stopped")
		m.eventWorkerWg.Done()
	}()

	eventsChan := m.keyboardListener.Events()
	// Listen for keyboard events.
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

			slog.Debug("Keyboard event received", "event", event)

			go func(e listenertypes.KeyEvent) {
				if m.isKeyRepeat(e) {
					return
				}

				if m.shouldPlayKeyboard() {
					go m.playAudioForKeyEvent(e)
				}

				m.updateKeyboardKeysDown(e)
				m.processOSKHelper(e)
				m.processHotKeys(e)
			}(event)
		}
	}
}

// isKeyRepeat checks if a given key event is a key repeat.
func (m *Manager) isKeyRepeat(e listenertypes.KeyEvent) bool {
	return e.Action == listenertypes.ActionPress && m.isKeyDown(e.Key)
}

// isKeyDown checks if a given key is currently down.
func (m *Manager) isKeyDown(k key.Key) bool {
	var keyDown bool

	m.keyboardKeysDownLock.RLock()
	if len(m.keyboardKeysDown) > 0 {
		keyDown = lo.Contains(m.keyboardKeysDown, k)
	}
	m.keyboardKeysDownLock.RUnlock()

	return keyDown
}

// shouldPlayKeyboard checks if the audio should be played for the current keyboard profile.
//
// It checks if a keyboard profile is currently loaded into memory and if the currently
// focused application has a keyboard profile set.
func (m *Manager) shouldPlayKeyboard() bool {
	if m.keyboardProfile != nil {
		m.currentProfilesLock.RLock()
		shouldPlay := m.currentProfiles.Keyboard != nil
		m.currentProfilesLock.RUnlock()

		return shouldPlay
	}

	return false
}

// playAudioForKeyEvent plays the audio for a given key event.
//
// Before playing the audio, this function applies any configured audio effects and volume to the audio.
func (m *Manager) playAudioForKeyEvent(e listenertypes.KeyEvent) {
	m.keyboardPitchShiftConfig.Lock.RLock()
	pitchShiftEnabled := m.keyboardPitchShiftConfig.Enabled
	pitchLower := m.keyboardPitchShiftConfig.Lower
	pitchUpper := m.keyboardPitchShiftConfig.Upper
	pitchPersistentRandom := m.keyboardPitchShiftConfig.PersistentRandom
	pitchSeed := m.keyboardPitchShiftConfig.Seed
	m.keyboardPitchShiftConfig.Lock.RUnlock()

	sound, err := m.getAudioForKeyEvent(e, pitchPersistentRandom, pitchSeed)
	if err != nil {
		slog.Error("failed to get audio for key event", "error", err)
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
				fmt.Sprintf("keyboard-pitch:%d:%s", e.Key.Code, strings.ToLower(e.Key.Name)),
				pitchLower,
				pitchUpper,
			)
			pitchCfg.FixedSemitone = &st
		}
		fx.Pitch = pitchCfg
	}

	m.keyboardPanConfig.Lock.RLock()
	panEnabled := m.keyboardPanConfig.Enabled
	panType := m.keyboardPanConfig.PanType
	maxX := m.keyboardPanConfig.MaxX
	m.keyboardPanConfig.Lock.RUnlock()

	if panEnabled {
		var pan float64
		switch panType {
		case PanTypeRandom:
			pan = rand.Float64()*2 - 1
		case PanTypeKeyPosition:
			if pos := e.Key.GetPosition(); pos != nil {
				pan = key.PanValueForKeyPosition(*pos, maxX)
			}
		}
		if pan != 0 {
			fx.Pan = &audio.PanConfig{Pan: pan}
		}
	}

	m.keyboardEqualizerConfig.Lock.RLock()
	eqEnabled := m.keyboardEqualizerConfig.Enabled
	eqConfig := m.keyboardEqualizerConfig.Config.Copy()
	m.keyboardEqualizerConfig.Lock.RUnlock()
	if eqEnabled {
		fx.Equalizer = eqConfig
	}

	m.keyboardDopplerConfig.Lock.RLock()
	dopplerEnabled := m.keyboardDopplerConfig.Enabled
	dopplerConfig := m.keyboardDopplerConfig.Config.Copy()
	m.keyboardDopplerConfig.Lock.RUnlock()
	if dopplerEnabled {
		fx.Doppler = dopplerConfig
	}

	// Apply volume effect
	m.keyboardVolumeLock.RLock()
	fx.Volume = &audio.VolumeConfig{
		Volume: m.keyboardVolume,
	}
	m.keyboardVolumeLock.RUnlock()

	err = m.audioPlayer.Play(sound, fx)
	if err != nil {
		slog.Error("failed to play audio", "error", err)
	}
}

func (m *Manager) getAudioForKeyEvent(event listenertypes.KeyEvent, persistentRandom bool, seed uint64) (*audio.Audio, error) {
	m.keyboardProfileLock.RLock()
	defer m.keyboardProfileLock.RUnlock()

	if m.keyboardProfile == nil {
		return nil, fmt.Errorf("no profile set")
	}

	if len(m.keyboardProfile.Sources) < 1 {
		return nil, fmt.Errorf("no sources found for keyboard profile")
	}

	sourceID, err := m.pickKeyboardSourceID(m.keyboardProfile, event, persistentRandom, seed)
	if err != nil {
		return nil, err
	}

	sourceConfig, ok := m.keyboardProfileSources[sourceID]
	if !ok {
		return nil, fmt.Errorf("source config not found for source %s", sourceID)
	}

	if event.Action == listenertypes.ActionRelease {
		if sourceConfig.Release != nil {
			return m.keyboardProfileAudioCache[*sourceConfig.Release], nil
		}

		return nil, nil
	}

	if sourceConfig.Press != nil {
		return m.keyboardProfileAudioCache[*sourceConfig.Press], nil
	}

	return nil, nil
}

// updateKeyboardKeysDown updates the keys that are currently down.
func (m *Manager) updateKeyboardKeysDown(e listenertypes.KeyEvent) {
	m.keyboardKeysDownLock.Lock()
	if e.Action == listenertypes.ActionPress {
		m.keyboardKeysDown = append(m.keyboardKeysDown, e.Key)
	} else {
		m.keyboardKeysDown = lo.Filter(m.keyboardKeysDown, func(key key.Key, _ int) bool {
			return key != e.Key
		})
	}
	m.keyboardKeysDownLock.Unlock()
}

// processOSKHelper processes the OSK helper for a given key event.
//
// This function is called to update the OSK helper with the current keys down.
// If the OSK helper is enabled and a modifier key is pressed, this function will set the on screen text to the current keys down.
// If the OSK helper is disabled or the modifier keys have been released, this function will clear the on screen text.
func (m *Manager) processOSKHelper(e listenertypes.KeyEvent) {
	m.keyboardKeysDownLock.RLock()
	if m.GetOSKHelperEnabled() {
		m.oskHelperLock.RLock()

		if e.Action == listenertypes.ActionPress {
			if len(m.keyboardKeysDown) > 1 && key.IsModifierKey(m.keyboardKeysDown[0]) {
				err := m.oskHelper.SetOnScreenText(*m.oskHelperConfig, strings.Join(
					lo.Map(m.keyboardKeysDown, func(key key.Key, _ int) string {
						return key.Name
					}),
					" + ",
				))
				if err != nil {
					slog.Error("failed to set on screen text", "error", err)
				}
			} else {
				m.oskHelper.ClearOnScreenText()
			}
		} else {
			if len(m.keyboardKeysDown) == 0 || !key.IsModifierKey(m.keyboardKeysDown[0]) {
				m.oskHelper.ClearOnScreenText()
			}
		}

		m.oskHelperLock.RUnlock()
	}
	m.keyboardKeysDownLock.RUnlock()
}

// processHotKeys processes the hot keys for a given key event.
func (m *Manager) processHotKeys(e listenertypes.KeyEvent) {
	if e.Action == listenertypes.ActionRelease {
		// Make a copy of the keys down to avoid race conditions.
		m.keyboardKeysDownLock.RLock()
		keysDown := make([]key.Key, len(m.keyboardKeysDown))
		copy(keysDown, m.keyboardKeysDown)
		m.keyboardKeysDownLock.RUnlock()

		// TODO: Also copy hot key configs to avoid race conditions.

		go func() {
			err := hotkeys.GetHotKeys().Execute(hotkeys.ExecuteArg{
				Event:    e,
				KeysDown: keysDown,
			})

			if err != nil {
				slog.Error("failed to execute hot key", "error", err)
			}
		}()
	}
}
