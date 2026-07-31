package rules

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/samber/lo"
	"golang.org/x/sys/windows/registry"
)

// GetInstalledApplications returns a list of installed applications on the system.
// On Linux, this returns an empty list.
// On Windows, this reads installed applications from the Windows registry.
func GetInstalledApplications() []InstalledApplication {
	apps := make([]InstalledApplication, 0)

	regPaths := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.CURRENT_USER, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
	}

	for _, regPath := range regPaths {
		key, err := registry.OpenKey(regPath.root, regPath.path, registry.READ)
		if err != nil {
			continue
		}

		subkeyNames, err := key.ReadSubKeyNames(-1)
		key.Close()
		if err != nil {
			continue
		}

		for _, subkeyName := range subkeyNames {
			subkey, err := registry.OpenKey(regPath.root, regPath.path+`\`+subkeyName, registry.READ)
			if err != nil {
				continue
			}

			appName, _, err := subkey.GetStringValue("DisplayName")
			if err != nil {
				subkey.Close()
				continue
			}

			// Entries flagged as system components are the ones Add/Remove Programs hides:
			// runtimes, SDKs and driver packages rather than apps a user ever focuses.
			if systemComponent, _, err := subkey.GetIntegerValue("SystemComponent"); err == nil && systemComponent == 1 {
				subkey.Close()
				continue
			}

			exePath := resolveExecutablePath(subkey)

			subkey.Close()

			if exePath != "" {
				apps = append(apps, InstalledApplication{
					Name:           appName,
					ExecutablePath: exePath,
				})
			}
		}
	}

	// Remove duplicates by executable path
	seen := make(map[string]bool)
	uniqueApps := make([]InstalledApplication, 0, len(apps))
	for _, app := range apps {
		lowerPath := strings.ToLower(app.ExecutablePath)
		if !seen[lowerPath] {
			seen[lowerPath] = true
			uniqueApps = append(uniqueApps, app)
		}
	}

	// Apply overrides
	overrides := getOverrides()
	for _, override := range overrides {
		if lo.ContainsBy(uniqueApps, func(app InstalledApplication) bool {
			return app.Name == override.Name
		}) {
			// Override the app with the override
			uniqueApps = lo.Filter(uniqueApps, func(app InstalledApplication, _ int) bool {
				return app.Name != override.Name
			})
			uniqueApps = append(uniqueApps, override)
		}
	}

	return uniqueApps
}

// resolveExecutablePath finds the executable for an uninstall entry, preferring the
// DisplayIcon value and falling back to InstallLocation. Installers are skipped rather
// than returned, so an entry whose DisplayIcon points at a cached setup payload can still
// resolve to the real application through its install directory.
func resolveExecutablePath(subkey registry.Key) string {
	if displayIcon, _, err := subkey.GetStringValue("DisplayIcon"); err == nil && displayIcon != "" {
		candidate := normalizeRegistryExecutablePath(displayIcon)
		if isExecutable(candidate) && !isInstallerPath(candidate) {
			return candidate
		}
	}

	installLocation, _, err := subkey.GetStringValue("InstallLocation")
	if err != nil || installLocation == "" {
		return ""
	}
	installLocation = unquote(installLocation)

	if isExecutable(installLocation) {
		if isInstallerPath(installLocation) {
			return ""
		}

		return installLocation
	}

	info, err := os.Stat(installLocation)
	if err != nil || !info.IsDir() {
		return ""
	}

	entries, err := os.ReadDir(installLocation)
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		if entry.IsDir() || !isExecutable(entry.Name()) {
			continue
		}

		candidate := filepath.Join(installLocation, entry.Name())
		if isInstallerPath(candidate) {
			continue
		}

		return candidate
	}

	return ""
}

// installerDirs are path fragments where Windows and installer frameworks cache setup
// payloads so that repair and uninstall keep working. Executables found under them are
// installers being kept around, never the application the user runs.
var installerDirs = []string{
	`package cache`, // ProgramData\Package Cache, Intel Package Cache {GUID}, LocalAppData\Package Cache
	`$patchcache$`,
	`\windows\installer\`,
	`\downloaded installations\`,
	`\temp\`,
}

// installerNames are executable name fragments that install, repair or remove software
// instead of being the software.
var installerNames = []string{
	"setup",
	"install", // also covers "uninstall" and "installer"
	"unins",   // Inno Setup uninstallers, e.g. unins000.exe
	"redist",
	"dpinst",
	"msiexec",
}

// isInstallerPath reports whether path points at an installer, uninstaller or cached
// redistributable rather than an application worth creating a rule for.
func isInstallerPath(path string) bool {
	lower := strings.ToLower(path)
	for _, dir := range installerDirs {
		if strings.Contains(lower, dir) {
			return true
		}
	}

	name := strings.ToLower(filepath.Base(path))
	for _, marker := range installerNames {
		if strings.Contains(name, marker) {
			return true
		}
	}

	return false
}

// isExecutable reports whether path names a Windows executable.
func isExecutable(path string) bool {
	return strings.HasSuffix(strings.ToLower(path), ".exe")
}

// normalizeRegistryExecutablePath cleans an executable path read from the registry.
// Values such as DisplayIcon are commonly stored quoted and suffixed with an icon index,
// e.g. `"C:\Program Files\App\app.exe",0`, neither of which belongs in a rule's app path.
func normalizeRegistryExecutablePath(path string) string {
	path = strings.TrimSpace(path)

	if idx := strings.LastIndex(path, ","); idx != -1 && isIconIndex(path[idx+1:]) {
		path = path[:idx]
	}

	return unquote(path)
}

// isIconIndex reports whether s is the index portion of a registry icon reference.
func isIconIndex(s string) bool {
	s = strings.TrimPrefix(strings.TrimSpace(s), "-")
	if s == "" {
		return false
	}

	return strings.IndexFunc(s, func(r rune) bool {
		return r < '0' || r > '9'
	}) == -1
}

// unquote strips surrounding whitespace and double quotes from a registry value.
func unquote(value string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(value), `"`))
}

func getOverrides() []InstalledApplication {
	overrides := []InstalledApplication{}

	userDir, err := os.UserHomeDir()
	if err != nil {
		return overrides
	}

	overrides = append(overrides, InstalledApplication{
		Name:           "Discord",
		ExecutablePath: filepath.Join(userDir, "AppData", "Local", "Discord", "*", "Discord.exe"),
	})

	return overrides
}
