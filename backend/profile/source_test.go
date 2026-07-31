package profile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gopkg.in/yaml.v3"
)

const sourceYAML = `
id: key1
source:
  press: press_key1.mp3
  release: release_key.mp3
`

// Profiles must resolve identically regardless of which yaml decoder produced
// the mapping, since v2 yields map[any]any and v3 yields map[string]any.
func TestGetSourceConfigMapping(t *testing.T) {
	var decoded Source
	if err := yaml.Unmarshal([]byte(sourceYAML), &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	sources := map[string]Source{
		"yaml.v3 mapping": decoded,
		"yaml.v2 mapping": {
			ID: "key1",
			Source: map[any]any{
				"press":   "press_key1.mp3",
				"release": "release_key.mp3",
			},
		},
	}

	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			config, err := source.GetSourceConfig()
			if err != nil {
				t.Fatalf("GetSourceConfig failed: %v", err)
			}

			if config.Press == nil || *config.Press != "press_key1.mp3" {
				t.Errorf("press = %v, want press_key1.mp3", config.Press)
			}
			if config.Release == nil || *config.Release != "release_key.mp3" {
				t.Errorf("release = %v, want release_key.mp3", config.Release)
			}
		})
	}
}

func TestGetSourceConfigString(t *testing.T) {
	source := Source{ID: "key1", Source: "press_key1.mp3"}

	config, err := source.GetSourceConfig()
	if err != nil {
		t.Fatalf("GetSourceConfig failed: %v", err)
	}

	if config.Press == nil || *config.Press != "press_key1.mp3" {
		t.Errorf("press = %v, want press_key1.mp3", config.Press)
	}
	if config.Release != nil {
		t.Errorf("release = %v, want nil", *config.Release)
	}
}

func TestGetSourceConfigInvalidType(t *testing.T) {
	source := Source{ID: "key1", Source: 42}

	if _, err := source.GetSourceConfig(); err == nil {
		t.Fatal("expected an error for an unsupported source type")
	}
}

func TestBundledProfileSourcesResolve(t *testing.T) {
	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not locate test file")
	}

	profilesDir := filepath.Clean(filepath.Join(filepath.Dir(testFile), "..", "..", "desktop", "bundled-profiles"))
	entries, err := os.ReadDir(profilesDir)
	if err != nil {
		t.Fatalf("read bundled profiles: %v", err)
	}

	profileCount := 0
	sourceCount := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		metadataPath := filepath.Join(profilesDir, entry.Name(), "profile.yaml")
		data, err := os.ReadFile(metadataPath)
		if err != nil {
			t.Errorf("%s: read profile: %v", entry.Name(), err)
			continue
		}

		var bundled Profile
		if err := yaml.Unmarshal(data, &bundled); err != nil {
			t.Errorf("%s: unmarshal profile: %v", entry.Name(), err)
			continue
		}
		profileCount++

		for _, source := range bundled.Sources {
			config, err := source.GetSourceConfig()
			if err != nil {
				t.Errorf("%s/%s: resolve source: %v", entry.Name(), source.ID, err)
				continue
			}
			if config.Press == nil && config.Release == nil {
				t.Errorf("%s/%s: source has neither press nor release audio", entry.Name(), source.ID)
			}
			sourceCount++
		}
	}

	if profileCount == 0 || sourceCount == 0 {
		t.Fatalf("expected bundled profiles and sources, got %d profiles and %d sources", profileCount, sourceCount)
	}
}
