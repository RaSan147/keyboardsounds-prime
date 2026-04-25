//go:build !windows

package app

import "github.com/emersion/go-autostart"

func newPlatformAutoStarter(appPath string) AutoStarter {
	return &autostart.App{
		Name:        "Keyboard Sounds Pro",
		DisplayName: "Keyboard Sounds Pro",
		Exec:        []string{appPath},
	}
}
