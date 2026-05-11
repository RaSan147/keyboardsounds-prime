package app

import (
	"fmt"
	"log/slog"

	"github.com/RaSan147/keyboardsounds-prime/backend/profile"
	"github.com/RaSan147/keyboardsounds-prime/backend/rules"
)

// focusEventWorker processes focus events and updates the currentFocusAction.
func (m *Application) focusEventWorker() {
	defer func() {
		slog.Info("Focus event worker stopped")
		m.eventWorkerWg.Done()
	}()

	if m.focusDetector == nil {
		return
	}

	eventsChan := m.focusDetector.Events()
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

			m.lastFocusedExecutableLock.Lock()
			m.lastFocusedExecutable = event.Executable
			if !m.executablePathsMatch(event.Executable) {
				m.lastNonSelfFocusedExecutable = event.Executable
			}
			m.lastFocusedExecutableLock.Unlock()

			newProfiles := m.resolveProfilesForExecutable(event.Executable)
			m.updateProfiles(newProfiles)
		}
	}
}

func (m *Application) updateProfiles(newProfiles rules.Profiles) {
	m.currentProfilesLock.RLock()
	diff := m.currentProfiles.Diff(newProfiles)
	m.currentProfilesLock.RUnlock()

	if !diff.ShouldUpdateKeyboard && !diff.ShouldUpdateMouse {
		return
	}

	var kb *profile.Profile
	if diff.ShouldUpdateKeyboard {
		var err error
		kb, err = resolvedKeyboardProfile(newProfiles.Keyboard)
		if err != nil {
			slog.Error("focus rule skipped: keyboard profile", "error", err)
			return
		}
	}

	var ms *profile.Profile
	if diff.ShouldUpdateMouse {
		var err error
		ms, err = resolvedMouseProfile(newProfiles.Mouse)
		if err != nil {
			slog.Error("focus rule skipped: mouse profile", "error", err)
			return
		}
	}

	if diff.ShouldUpdateKeyboard {
		slog.Info("setting keyboard profile", "profile", profileLabel(kb))
		if err := m.setKeyboardProfile(kb); err != nil {
			slog.Error("failed to set keyboard profile", "error", err)
			return
		}
	}

	if diff.ShouldUpdateMouse {
		slog.Info("setting mouse profile", "profile", profileLabel(ms))
		if err := m.setMouseProfile(ms); err != nil {
			slog.Error("failed to set mouse profile", "error", err)
			return
		}
	}

	m.currentProfilesLock.Lock()
	m.currentProfiles = newProfiles
	m.currentProfilesLock.Unlock()
}

func resolvedKeyboardProfile(name *string) (*profile.Profile, error) {
	if name == nil {
		return nil, nil
	}
	p, ok := profile.FindProfileByName(*name)
	if !ok || p == nil {
		return nil, fmt.Errorf("not found: %q", *name)
	}
	if p.Details.DeviceType != profile.DeviceTypeKeyboard {
		return nil, fmt.Errorf("not a keyboard profile: %q", *name)
	}
	return p, nil
}

func resolvedMouseProfile(name *string) (*profile.Profile, error) {
	if name == nil {
		return nil, nil
	}
	p, ok := profile.FindProfileByName(*name)
	if !ok || p == nil {
		return nil, fmt.Errorf("not found: %q", *name)
	}
	if p.Details.DeviceType != profile.DeviceTypeMouse {
		return nil, fmt.Errorf("not a mouse profile: %q", *name)
	}
	return p, nil
}

func profileLabel(p *profile.Profile) string {
	if p == nil {
		return "none"
	}
	return p.Details.Name
}
