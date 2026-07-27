package app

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

func (m *Application) keyboardEventWorker() {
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

			e := event
			// Process keys-down + OSK on this goroutine so order matches the event channel.
			// Spawning per-event goroutines allowed races where a key event saw stale keysDown
			// (e.g. letter after modifier release) and kept calling SetOnScreenText, canceling
			// the delayed hide from ClearOnScreenText.
			if m.isKeyRepeat(e) {
				continue
			}

			if m.shouldPlayKeyboard() {
				go m.playAudioForKeyEvent(e)
			}

			m.updateKeyboardKeysDown(e)
			m.processOSKHelper(e)
			m.processHotKeys(e)
		}
	}
}

// isKeyRepeat checks if a given key event is a key repeat.
func (m *Application) isKeyRepeat(e listenertypes.KeyEvent) bool {
	return e.Action == listenertypes.ActionPress && m.isKeyDown(e.Key)
}

// isKeyDown checks if a given key is currently down.
func (m *Application) isKeyDown(k key.Key) bool {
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
func (m *Application) shouldPlayKeyboard() bool {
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
func (m *Application) playAudioForKeyEvent(e listenertypes.KeyEvent) {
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

// getAudioForKeyEvent gets the audio file for a given key event.
//
// The audio file is chosen based on the following priority:
// 1. If the key is in the m.keyboardProfile.Keys.Other map, the audio file is chosen from the map.
// 2. If the key is not in the m.keyboardProfile.Keys.Other map, the audio file is chosen randomly from the m.keyboardProfile.Keys.Default slice.
// 3. If there are no audio files in the m.keyboardProfile.Keys.Other map or m.keyboardProfile.Keys.Default slice, a random souce will be selected.
func (m *Application) getAudioForKeyEvent(event listenertypes.KeyEvent, persistentRandom bool, seed uint64) (*audio.Audio, error) {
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
func (m *Application) updateKeyboardKeysDown(e listenertypes.KeyEvent) {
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
// If the OSK helper is disabled or the modifier keys have been released, this function schedules clearing
// the on screen text (once per chord, so repeated plain-key events do not restart the dismiss timer).
//
// Keys to display are merged from keyboardKeysDown (from key events) and e.ModifierKeys (from event flags).
// This handles cases where the platform does not deliver separate key events for modifiers (e.g. Ctrl+A in a terminal only sends A).
func (m *Application) processOSKHelper(e listenertypes.KeyEvent) {
	m.keyboardKeysDownLock.RLock()
	enabled := m.GetOSKHelperEnabled()
	showSingleKeys := m.GetOSKHelperShowSingleKeys()
	// Merge keys from key events with modifiers from this event's flags (so Ctrl+A shows even when only A event is delivered).
	// Put modifiers first so we show "LeftControl + A" not "A + LeftControl"; skip keys with no name.
	displayKeys := make([]key.Key, 0, len(m.keyboardKeysDown)+len(e.ModifierKeys))
	seen := make(map[uint32]bool)
	for _, k := range e.ModifierKeys {
		if k.Name != "" && !seen[k.Code] {
			seen[k.Code] = true
			displayKeys = append(displayKeys, k)
		}
	}
	for _, k := range m.keyboardKeysDown {
		if k.Name != "" && !seen[k.Code] {
			seen[k.Code] = true
			displayKeys = append(displayKeys, k)
		}
	}
	// Trigger modifier = Ctrl/Alt/Cmd. Shift alone must not show the overlay; Shift is still shown in combos.
	hasTriggerModifier := len(displayKeys) > 0 && lo.ContainsBy(displayKeys, key.IsTriggerModifierKey)
	hasNonModifier := len(displayKeys) > 0 && lo.SomeBy(displayKeys, func(k key.Key) bool { return !key.IsModifierKey(k) })
	hasOnlyShift := len(displayKeys) > 0 && lo.EveryBy(displayKeys, key.IsShiftKey)
	shouldShowOverlay := hasTriggerModifier || (showSingleKeys && hasNonModifier && !hasOnlyShift)
	m.keyboardKeysDownLock.RUnlock()

	if enabled {
		m.oskHelperLock.Lock()

		// User clicked X: keep overlay hidden until they release all keys or press a new chord.
		if m.oskForceDismissedByUser {
			if len(displayKeys) == 0 {
				m.oskForceDismissedByUser = false
			} else if len(displayKeys) > 0 && (hasTriggerModifier || lo.SomeBy(displayKeys, func(k key.Key) bool { return !key.IsModifierKey(k) })) {
				// User is pressing a chord (modifier + key). Treat as new combo and show again.
				m.oskForceDismissedByUser = false
			} else {
				// Only modifiers still down (or stale). Keep overlay hidden.
				m.lastOSKShouldShow = false
				_ = m.oskHelper.ClearOnScreenText()
				m.oskHelperLock.Unlock()
				return
			}
		}

		// Only include keys with non-empty name; trim result so we never show trailing " + ".
		keyNames := strings.TrimSpace(strings.Join(
			lo.FilterMap(displayKeys, func(k key.Key, _ int) (string, bool) {
				name := strings.TrimSpace(k.Name)
				return name, name != ""
			}),
			" + ",
		))

		if len(displayKeys) == 0 || !shouldShowOverlay {
			m.lastOSKComboDisplay = ""
			// ClearOnScreenText starts/restarts the delayed hide; only run when leaving a visible
			// chord so plain-key typing does not reset the timer every stroke (modifier-only mode).
			if m.lastOSKShouldShow {
				m.lastOSKShouldShow = false
				_ = m.oskHelper.ClearOnScreenText()
			}
			m.oskHelperLock.Unlock()
			return
		}
		m.lastOSKShouldShow = true

		keyCount := len(strings.Split(keyNames, " + "))
		lastCount := 0
		lastParts := []string{}
		if m.lastOSKComboDisplay != "" {
			lastParts = strings.Split(m.lastOSKComboDisplay, " + ")
			lastCount = len(lastParts)
		}

		// If we have modifier(s) + at least one other key: upgrade stored combo when it's a new combo or has more keys.
		if hasNonModifier && keyNames != "" {
			currentParts := strings.Split(keyNames, " + ")
			lastSet := make(map[string]bool)
			for _, p := range lastParts {
				lastSet[strings.TrimSpace(p)] = true
			}
			currentIsSubsetOfLast := m.lastOSKComboDisplay != "" && keyCount <= lastCount
			if currentIsSubsetOfLast {
				for _, p := range currentParts {
					if !lastSet[strings.TrimSpace(p)] {
						currentIsSubsetOfLast = false
						break
					}
				}
			}
			// New combo (different keys): replace stored and show current.
			if !currentIsSubsetOfLast || keyCount > lastCount {
				m.lastOSKComboDisplay = keyNames
			}
			// Released a key from same combo (current is subset): keep showing the larger combo.
			toShow := keyNames
			if currentIsSubsetOfLast && keyCount < lastCount {
				toShow = m.lastOSKComboDisplay
			}
			err := m.oskHelper.SetOnScreenText(*m.oskHelperConfig, toShow)
			if err != nil {
				slog.Error("failed to set on screen text", "error", err)
			}
			m.oskHelperLock.Unlock()
			return
		}

		// Only modifiers down: keep showing last combo until modifier state or combo changes.
		if m.lastOSKComboDisplay != "" {
			err := m.oskHelper.SetOnScreenText(*m.oskHelperConfig, m.lastOSKComboDisplay)
			if err != nil {
				slog.Error("failed to set on screen text", "error", err)
			}
		} else {
			err := m.oskHelper.SetOnScreenText(*m.oskHelperConfig, keyNames)
			if err != nil {
				slog.Error("failed to set on screen text", "error", err)
			}
		}
		m.oskHelperLock.Unlock()
	}
}

// processHotKeys processes the hot keys for a given key event.
func (m *Application) processHotKeys(e listenertypes.KeyEvent) {
	if e.Action == listenertypes.ActionRelease {
		// Make a copy of the keys down to avoid race conditions.
		m.keyboardKeysDownLock.RLock()
		keysDown := make([]key.Key, len(m.keyboardKeysDown))
		copy(keysDown, m.keyboardKeysDown)
		m.keyboardKeysDownLock.RUnlock()

		// On macOS, modifier key events are delivered via kCGEventFlagsChanged and may
		// lose the race against the trigger key release goroutine. Merge e.ModifierKeys
		// (populated from CGEventFlags on every darwin event) into keysDown so that
		// modifier state is always accurate. On other platforms ModifierKeys is empty.
		if len(e.ModifierKeys) > 0 {
			seen := make(map[uint32]bool, len(keysDown))
			for _, k := range keysDown {
				seen[k.Code] = true
			}
			for _, mk := range e.ModifierKeys {
				if !seen[mk.Code] {
					keysDown = append(keysDown, mk)
				}
			}
		}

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
