package audio

import (
	"math"

	beep "github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/effects"
)

func init() {
	registerEffect("volume", &VolumeEffect{})
}

// VolumeConfig represents the configuration for the volume effect.
type VolumeConfig struct {
	Volume float64 `json:"volume"`
}

// VolumeEffect represents the volume effect.
type VolumeEffect struct{}

// Apply applies the volume effect to the given streamer.
func (v *VolumeEffect) Apply(cfg EffectsConfig, streamer beep.Streamer) beep.Streamer {
	if cfg.Volume == nil {
		return streamer
	}

	// effects.Volume uses Base^Volume gain where 0 means unity gain.
	// Map linear slider values (0..1) using log2 so:
	// 1.0 -> 0dB (unity), 0.5 -> -6dB, 0.25 -> -12dB.
	playbackVolume := 0.0
	if cfg.Volume.Volume > 0 {
		playbackVolume = math.Log2(cfg.Volume.Volume)
	}

	return &effects.Volume{
		Streamer: streamer,
		Base:     2,
		Volume:   playbackVolume,
		Silent:   cfg.Volume.Volume == 0,
	}
}
