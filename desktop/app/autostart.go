package app

// AutoStarter toggles a per-user login item (shortcut on Windows, platform helpers elsewhere).
type AutoStarter interface {
	IsEnabled() bool
	Enable() error
	Disable() error
}
