package maloutput

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/gen2brain/malgo"
)

// PlaybackOutputDeviceInfo is one playback output for UI / Wails bindings.
type PlaybackOutputDeviceInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
}

var (
	prefMu                    sync.RWMutex
	preferredPlaybackDeviceID string // empty = follow OS default device

	playbackIDBox          *malgo.DeviceID
	playbackUsingFallback  atomic.Bool
)

// SetPreferredPlaybackDeviceID sets the persisted output choice (hex id from enumeration, or empty for OS default).
func SetPreferredPlaybackDeviceID(id string) {
	prefMu.Lock()
	preferredPlaybackDeviceID = strings.TrimSpace(id)
	prefMu.Unlock()
}

// PreferredPlaybackDeviceID returns the configured device id (empty = OS default).
func PreferredPlaybackDeviceID() string {
	prefMu.RLock()
	defer prefMu.RUnlock()
	return preferredPlaybackDeviceID
}

// PlaybackUsingFallback is true when a specific device was requested but output opened on the OS default (missing device or open failure).
func PlaybackUsingFallback() bool {
	return playbackUsingFallback.Load()
}

func setPlaybackUsingFallback(v bool) {
	playbackUsingFallback.Store(v)
}

// playbackDeviceIDPtr returns a stable pointer for malgo.DeviceConfig.Playback.DeviceID, or nil for OS default.
func playbackDeviceIDPtr(id malgo.DeviceID) unsafe.Pointer {
	if playbackIDBox == nil {
		playbackIDBox = new(malgo.DeviceID)
	}
	*playbackIDBox = id
	return unsafe.Pointer(playbackIDBox)
}

func findPlaybackDeviceInfoByIDString(alloc *malgo.AllocatedContext, id string) (malgo.DeviceInfo, bool, error) {
	id = strings.TrimSpace(strings.ToLower(id))
	if id == "" {
		return malgo.DeviceInfo{}, false, nil
	}
	infos, err := alloc.Devices(malgo.Playback)
	if err != nil {
		return malgo.DeviceInfo{}, false, err
	}
	for i := range infos {
		if strings.EqualFold(infos[i].ID.String(), id) {
			return infos[i], true, nil
		}
	}
	return malgo.DeviceInfo{}, false, nil
}

// ListPlaybackOutputDevices enumerates playback outputs (requires initialized malgo context).
func ListPlaybackOutputDevices() ([]PlaybackOutputDeviceInfo, error) {
	initMu.Lock()
	alloc := ctx
	ok := initialized && alloc != nil
	initMu.Unlock()
	if !ok || alloc == nil {
		return nil, errors.New("maloutput: not initialized")
	}
	infos, err := alloc.Devices(malgo.Playback)
	if err != nil {
		return nil, err
	}
	out := make([]PlaybackOutputDeviceInfo, 0, len(infos))
	for i := range infos {
		out = append(out, PlaybackOutputDeviceInfo{
			ID:        infos[i].ID.String(),
			Name:      infos[i].Name(),
			IsDefault: infos[i].IsDefault != 0,
		})
	}
	return out, nil
}
