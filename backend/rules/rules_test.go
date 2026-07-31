package rules

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNormalizeAppPath(t *testing.T) {
	cases := map[string]string{
		`"C:\Program Files\App\app.exe"`:  `C:\Program Files\App\app.exe`,
		` "C:\Program Files\App\app.exe"`: `C:\Program Files\App\app.exe`,
		`C:\Program Files\App\app.exe`:    `C:\Program Files\App\app.exe`,
		`/Applications/Foo.app`:           `/Applications/Foo.app`,
		`"`:                               ``,
		`  `:                              ``,
	}

	for input, want := range cases {
		if got := NormalizeAppPath(input); got != want {
			t.Errorf("NormalizeAppPath(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeRuleAppPathsRepairsQuotedPaths(t *testing.T) {
	loaded := &rules{
		Rules: []Rule{
			{AppPath: `"C:\Program Files\App\app.exe"`, Enabled: true},
			{AppPath: `C:\Program Files\Other\other.exe`, Enabled: false},
		},
	}

	if !normalizeRuleAppPaths(loaded) {
		t.Fatal("expected normalizeRuleAppPaths to report a change")
	}

	if want := `C:\Program Files\App\app.exe`; loaded.Rules[0].AppPath != want {
		t.Errorf("app path = %q, want %q", loaded.Rules[0].AppPath, want)
	}
	if !loaded.Rules[0].Enabled {
		t.Error("repairing the app path must not alter the rest of the rule")
	}
	if len(loaded.Rules) != 2 {
		t.Errorf("len(rules) = %d, want 2", len(loaded.Rules))
	}
}

func TestNormalizeRuleAppPathsDropsEmptyAndDuplicateRules(t *testing.T) {
	loaded := &rules{
		Rules: []Rule{
			{AppPath: `"C:\Program Files\App\app.exe"`, Enabled: true},
			{AppPath: `C:\Program Files\App\app.exe`, Enabled: false},
			{AppPath: `  `},
		},
	}

	if !normalizeRuleAppPaths(loaded) {
		t.Fatal("expected normalizeRuleAppPaths to report a change")
	}

	if len(loaded.Rules) != 1 {
		t.Fatalf("len(rules) = %d, want 1", len(loaded.Rules))
	}
	if !loaded.Rules[0].Enabled {
		t.Error("expected the first of the colliding rules to be kept")
	}
}

func TestNormalizeRuleAppPathsLeavesCleanRulesUntouched(t *testing.T) {
	loaded := &rules{
		Rules: []Rule{
			{AppPath: `C:\Program Files\App\app.exe`},
			{AppPath: `C:\Users\Nathan\AppData\Local\Discord\*\Discord.exe`},
		},
	}

	if normalizeRuleAppPaths(loaded) {
		t.Error("expected no change for already normalized rules")
	}
	if len(loaded.Rules) != 2 {
		t.Errorf("len(rules) = %d, want 2", len(loaded.Rules))
	}
}

func TestLoadRulesRepairsPersistedQuotedPath(t *testing.T) {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		t.Skip("application rules are not supported on this platform")
	}

	dir := t.TempDir()
	rulesPath := filepath.Join(dir, "rules.json")
	persisted := rules{
		Default: defaultProfiles,
		Rules: []Rule{
			{AppPath: `"C:\Program Files\App\app.exe"`, Enabled: true},
		},
	}
	data, err := json.Marshal(persisted)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rulesPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := LoadRules(dir); err != nil {
		t.Fatalf("LoadRules failed: %v", err)
	}

	repairedData, err := os.ReadFile(rulesPath)
	if err != nil {
		t.Fatal(err)
	}
	var repaired rules
	if err := json.Unmarshal(repairedData, &repaired); err != nil {
		t.Fatal(err)
	}
	if got, want := repaired.Rules[0].AppPath, `C:\Program Files\App\app.exe`; got != want {
		t.Errorf("persisted app path = %q, want %q", got, want)
	}
}

func TestRemoveRuleNormalizesQuotedPath(t *testing.T) {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		t.Skip("application rules are not supported on this platform")
	}

	dir := t.TempDir()
	if err := LoadRules(dir); err != nil && !errors.Is(err, ErrPlatformNotSupported) {
		t.Fatalf("LoadRules failed: %v", err)
	}

	path := `C:\Program Files\App\app.exe`
	if err := UpsertRule(Rule{AppPath: path, Enabled: true}); err != nil {
		t.Fatalf("UpsertRule failed: %v", err)
	}
	if err := RemoveRule(`"` + path + `"`); err != nil {
		t.Fatalf("RemoveRule failed: %v", err)
	}

	got, err := ListRules()
	if err != nil {
		t.Fatalf("ListRules failed: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("rules remaining = %d, want 0", len(got))
	}
}
