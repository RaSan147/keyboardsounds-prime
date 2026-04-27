//go:build !windows

package app

import "github.com/emersion/go-autostart"

func newPlatformAutoStarter(appPath string) AutoStarter {
	return &autostart.App{
		Name:        "Keyboard Sounds Prime",
		DisplayName: "Keyboard Sounds Prime",
		Exec:        []string{appPath},
	}
}
