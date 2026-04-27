//go:build windows

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
)

const autoStartShortcutName = "Keyboard Sounds Prime"

// windowsAutoStart uses the real per-user Startup folder (Known Folder API) so it matches
// Explorer when the folder is redirected (e.g. OneDrive Known Folder Move). The legacy
// USERPROFILE\...\Startup path alone can be wrong or empty on those setups.
type windowsAutoStart struct {
	exec []string
}

func newPlatformAutoStarter(appPath string) AutoStarter {
	return &windowsAutoStart{exec: []string{appPath}}
}

func (w *windowsAutoStart) startupDir() (string, error) {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_Startup, windows.KF_FLAG_DEFAULT)
	if err != nil {
		return "", fmt.Errorf("autostart: startup folder: %w", err)
	}
	return dir, nil
}

func (w *windowsAutoStart) legacyShortcutPath() string {
	dir := filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming", "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
	return filepath.Join(dir, autoStartShortcutName+".lnk")
}

func (w *windowsAutoStart) shortcutPath() (string, error) {
	dir, err := w.startupDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, autoStartShortcutName+".lnk"), nil
}

func (w *windowsAutoStart) IsEnabled() bool {
	if p, err := w.shortcutPath(); err == nil {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	if _, err := os.Stat(w.legacyShortcutPath()); err == nil {
		return true
	}
	return false
}

func (w *windowsAutoStart) Enable() error {
	if len(w.exec) == 0 || w.exec[0] == "" {
		return errors.New("autostart: empty executable path")
	}
	target := w.exec[0]
	args := strings.Join(w.exec[1:], " ")

	dir, err := w.startupDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("autostart: mkdir startup: %w", err)
	}
	lnk, err := w.shortcutPath()
	if err != nil {
		return err
	}
	if err := createShellShortcut(lnk, target, args); err != nil {
		return err
	}
	if leg := w.legacyShortcutPath(); !strings.EqualFold(leg, lnk) {
		_ = os.Remove(leg)
	}
	return nil
}

func (w *windowsAutoStart) Disable() error {
	if p, err := w.shortcutPath(); err == nil {
		_ = os.Remove(p)
	}
	_ = os.Remove(w.legacyShortcutPath())
	return nil
}

func oleInitMaybe() error {
	err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED)
	if err == nil {
		return nil
	}
	var oleErr *ole.OleError
	if errors.As(err, &oleErr) {
		switch oleErr.Code() {
		case 0x00000001, 0x80010106: // S_FALSE, RPC_E_CHANGED_MODE
			return nil
		}
	}
	return err
}

func createShellShortcut(shortcutPath, targetPath, args string) error {
	if err := oleInitMaybe(); err != nil {
		return fmt.Errorf("autostart: COM init: %w", err)
	}

	unknown, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		return fmt.Errorf("autostart: WScript.Shell: %w", err)
	}
	defer unknown.Release()

	dispatch, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return fmt.Errorf("autostart: QueryInterface IDispatch: %w", err)
	}
	defer dispatch.Release()

	shortcutVar, err := oleutil.CallMethod(dispatch, "CreateShortcut", shortcutPath)
	if err != nil {
		return fmt.Errorf("autostart: CreateShortcut: %w", err)
	}
	defer shortcutVar.Clear()

	shortcut := shortcutVar.ToIDispatch()
	defer shortcut.Release()

	if _, err := oleutil.PutProperty(shortcut, "TargetPath", targetPath); err != nil {
		return fmt.Errorf("autostart: TargetPath: %w", err)
	}
	if args != "" {
		if _, err := oleutil.PutProperty(shortcut, "Arguments", args); err != nil {
			return fmt.Errorf("autostart: Arguments: %w", err)
		}
	}
	if _, err := oleutil.CallMethod(shortcut, "Save"); err != nil {
		return fmt.Errorf("autostart: Save: %w", err)
	}
	return nil
}
