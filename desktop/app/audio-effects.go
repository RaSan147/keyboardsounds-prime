package app

import (
	kbsapp "github.com/RaSan147/keyboardsounds-prime/backend/app"
	"github.com/RaSan147/keyboardsounds-prime/backend/audio"
)

// AudioEffects is the Wails binding for audio effects settings
type AudioEffects struct{}

// NewAudioEffects creates a new AudioEffects instance
func NewAudioEffects() *AudioEffects {
	return &AudioEffects{}
}

// PitchShiftState represents the current pitch shift settings
type PitchShiftState struct {
	Enabled          bool    `json:"enabled"`
	Lower            float64 `json:"lower"`
	Upper            float64 `json:"upper"`
	PersistentRandom bool    `json:"persistentRandom"`
	Seed             uint64  `json:"seed"`
}

// PanState represents the current pan settings for keyboard
type PanState struct {
	Enabled bool   `json:"enabled"`
	PanType string `json:"panType"`
	MaxX    int    `json:"maxX"`
}

// MousePanState represents the current pan settings for mouse (simpler, just enabled)
type MousePanState struct {
	Enabled bool `json:"enabled"`
}

// EqualizerState represents the current equalizer settings
type EqualizerState struct {
	Enabled bool                  `json:"enabled"`
	Config  audio.EqualizerConfig `json:"config"`
	// Preset is the UI preset id: "flat", "bassBoost", "trebleBoost", or "custom"
	Preset string `json:"preset"`
}

// AudioEffectsState represents the complete audio effects state
type AudioEffectsState struct {
	// Keyboard
	KeyboardPitchShift PitchShiftState `json:"keyboardPitchShift"`
	KeyboardPan        PanState        `json:"keyboardPan"`
	KeyboardEqualizer  EqualizerState  `json:"keyboardEqualizer"`
	// Mouse
	MousePitchShift PitchShiftState `json:"mousePitchShift"`
	MousePan        MousePanState   `json:"mousePan"`
	MouseEqualizer  EqualizerState  `json:"mouseEqualizer"`
}

// GetState returns the complete audio effects state
func (a *AudioEffects) GetState() AudioEffectsState {
	kbPitchEnabled, kbPitchLower, kbPitchUpper, kbPitchPersistentRandom, kbPitchSeed := kbsApp.GetKeyboardAudioPitchShift()

	kbPanEnabled, kbPanType, kbPanMaxX := kbsApp.GetKeyboardAudioPan()

	kbEqEnabled, kbEqConfig, kbEqPreset := kbsApp.GetKeyboardAudioEqualizer()
	if kbEqConfig == nil {
		kbEqConfig = &audio.EqualizerConfig{}
	}

	msPitchEnabled, msPitchLower, msPitchUpper, msPitchPersistentRandom, msPitchSeed := kbsApp.GetMouseAudioPitchShift()

	msPanEnabled := kbsApp.GetMouseAudioPan()

	msEqEnabled, msEqConfig, msEqPreset := kbsApp.GetMouseAudioEqualizer()
	if msEqConfig == nil {
		msEqConfig = &audio.EqualizerConfig{}
	}

	return AudioEffectsState{
		KeyboardPitchShift: PitchShiftState{
			Enabled:          kbPitchEnabled,
			Lower:            kbPitchLower,
			Upper:            kbPitchUpper,
			PersistentRandom: kbPitchPersistentRandom,
			Seed:             kbPitchSeed,
		},
		KeyboardPan: PanState{
			Enabled: kbPanEnabled,
			PanType: string(kbPanType),
			MaxX:    kbPanMaxX,
		},
		KeyboardEqualizer: EqualizerState{
			Enabled: kbEqEnabled,
			Config:  *kbEqConfig,
			Preset:  kbEqPreset,
		},
		MousePitchShift: PitchShiftState{
			Enabled:          msPitchEnabled,
			Lower:            msPitchLower,
			Upper:            msPitchUpper,
			PersistentRandom: msPitchPersistentRandom,
			Seed:             msPitchSeed,
		},
		MousePan: MousePanState{
			Enabled: msPanEnabled,
		},
		MouseEqualizer: EqualizerState{
			Enabled: msEqEnabled,
			Config:  *msEqConfig,
			Preset:  msEqPreset,
		},
	}
}

// SetKeyboardPitchShift sets the keyboard pitch shift settings
func (a *AudioEffects) SetKeyboardPitchShift(enabled bool, lower, upper float64, persistentRandom bool, seed uint64) error {
	kbsApp.SetKeyboardAudioPitchShift(enabled, lower, upper, persistentRandom, seed)
	return SaveAudioEffectsToPreferences()
}

// SetKeyboardPan sets the keyboard pan settings
func (a *AudioEffects) SetKeyboardPan(enabled bool, panType string, maxX int) error {
	kbsApp.SetKeyboardAudioPan(enabled, kbsapp.PanType(panType), maxX)
	return SaveAudioEffectsToPreferences()
}

// SetKeyboardEqualizer sets the keyboard equalizer settings
func (a *AudioEffects) SetKeyboardEqualizer(enabled bool, config audio.EqualizerConfig, preset string) error {
	kbsApp.SetKeyboardAudioEqualizer(enabled, config, preset)
	return SaveAudioEffectsToPreferences()
}

// SetMousePitchShift sets the mouse pitch shift settings
func (a *AudioEffects) SetMousePitchShift(enabled bool, lower, upper float64, persistentRandom bool, seed uint64) error {
	kbsApp.SetMouseAudioPitchShift(enabled, lower, upper, persistentRandom, seed)
	return SaveAudioEffectsToPreferences()
}

// SetMousePan sets the mouse pan settings (mouse only has enabled/disabled, always random mode)
func (a *AudioEffects) SetMousePan(enabled bool) error {
	kbsApp.SetMouseAudioPan(enabled)
	return SaveAudioEffectsToPreferences()
}

// SetMouseEqualizer sets the mouse equalizer settings
func (a *AudioEffects) SetMouseEqualizer(enabled bool, config audio.EqualizerConfig, preset string) error {
	kbsApp.SetMouseAudioEqualizer(enabled, config, preset)
	return SaveAudioEffectsToPreferences()
}
