//go:build windows

package maloutput

// Windows USB plug/unplug notifications previously used a hidden top-level window via
// github.com/arduino/go-win32-utils (a common AV heuristic trigger). Default playback
// endpoint changes are handled by monitorDefaultPlaybackEndpoint instead.

func startWindowsDeviceNotifications() {}

func stopWindowsDeviceNotifications() {}
