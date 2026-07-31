package rules

import "testing"

func TestNormalizeRegistryExecutablePath(t *testing.T) {
	cases := map[string]string{
		`"C:\Users\Nathan\AppData\Local\Programs\Opera GX\opera.exe",0`: `C:\Users\Nathan\AppData\Local\Programs\Opera GX\opera.exe`,
		`"C:\Program Files\App\app.exe"`:                                `C:\Program Files\App\app.exe`,
		`C:\Program Files\App\app.exe,0`:                                `C:\Program Files\App\app.exe`,
		`C:\Program Files\App\app.exe,-1`:                               `C:\Program Files\App\app.exe`,
		` "C:\Program Files\App\app.exe" , 12 `:                         `C:\Program Files\App\app.exe`,
		`C:\Program Files\App\app.exe`:                                  `C:\Program Files\App\app.exe`,
		`C:\Program Files\Foo, Inc\app.exe`:                             `C:\Program Files\Foo, Inc\app.exe`,
		``:                                                              ``,
	}

	for input, want := range cases {
		if got := normalizeRegistryExecutablePath(input); got != want {
			t.Errorf("normalizeRegistryExecutablePath(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestIsIconIndex(t *testing.T) {
	cases := map[string]bool{
		"0":            true,
		"12":           true,
		"-1":           true,
		" 0 ":          true,
		"":             false,
		"-":            false,
		" Inc":         false,
		"0abc":         false,
		`0"`:           false,
		` Inc\app.exe`: false,
	}

	for input, want := range cases {
		if got := isIconIndex(input); got != want {
			t.Errorf("isIconIndex(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestIsInstallerPath(t *testing.T) {
	installers := []string{
		`C:\ProgramData\Package Cache\{8a3ef2f1}\windowsdesktop-runtime-9.0.9-win-x64.exe`,
		`C:\Users\wwwqw\AppData\Local\Package Cache\{5FC150C0}\PowerToysUserSetup-0.100.2-x64.exe`,
		`C:\ProgramData\Intel Package Cache {1CEAC85D}\SetupME.exe`,
		`C:\ProgramData\Package Cache\{dffe1772}\Install CDCS Bundle-1.9.9.exe`,
		`C:\ProgramData\Package Cache\{9a6ce18d}\VC_redist.x86.exe`,
		`C:\PROGRA~1\DIFX\1C4268~1\dpinst.exe`,
		`C:\Program Files (x86)\Mozilla Maintenance Service\Uninstall.exe`,
		`C:\Program Files\SomeApp\unins000.exe`,
		`C:\Program Files (x86)\Microsoft Visual Studio\Installer\setup.exe`,
		`C:\Windows\Installer\{GUID}\app.exe`,
		`C:\Users\wwwqw\AppData\Local\Temp\thing.exe`,
	}

	for _, path := range installers {
		if !isInstallerPath(path) {
			t.Errorf("isInstallerPath(%q) = false, want true", path)
		}
	}

	applications := []string{
		`C:\Users\Nathan\AppData\Local\Programs\Opera GX\opera.exe`,
		`C:\Program Files\Mozilla Firefox\firefox.exe`,
		`C:\UNITY\UnityHub\Unity Hub\Unity Hub.exe`,
		`F:\Program Files\Obsidian\Obsidian.exe`,
		`Q:\Softwares\Terminal_assets\Waifu2x\Waifu2x GUI\Waifu2x GUI.exe`,
	}

	for _, path := range applications {
		if isInstallerPath(path) {
			t.Errorf("isInstallerPath(%q) = true, want false", path)
		}
	}
}

func TestIsExecutable(t *testing.T) {
	cases := map[string]bool{
		`C:\Program Files\App\app.exe`: true,
		`C:\Program Files\App\APP.EXE`: true,
		`C:\Program Files\App`:         false,
		`C:\Program Files\App\app.dll`: false,
		``:                             false,
	}

	for input, want := range cases {
		if got := isExecutable(input); got != want {
			t.Errorf("isExecutable(%q) = %v, want %v", input, got, want)
		}
	}
}
