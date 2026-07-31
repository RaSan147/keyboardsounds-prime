package hotkeys

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestHotKeysYAMLRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := LoadHotKeys(dir); err != nil {
		t.Fatalf("create default hotkeys: %v", err)
	}

	want := HotKeys{
		{
			Modifiers: []string{"LeftControl", "LeftShift"},
			Keys: []HotKey{
				{
					Key: "M",
					Action: HotKeyDeviceAction{
						Action: HotKeyActionToggleMute,
						Device: HotKeyTargetDeviceKeyboard,
						Value:  "0.5",
					},
				},
			},
		},
	}

	if err := SetHotKeys(want); err != nil {
		t.Fatalf("save hotkeys: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "hotkeys.yaml"))
	if err != nil {
		t.Fatalf("read hotkeys: %v", err)
	}
	if !strings.Contains(string(data), "device: keyboard") {
		t.Fatalf("persisted YAML does not retain the legacy device field:\n%s", data)
	}

	if err := LoadHotKeys(dir); err != nil {
		t.Fatalf("reload hotkeys: %v", err)
	}
	if got := GetHotKeys(); !reflect.DeepEqual(got, want) {
		t.Errorf("round trip mismatch:\ngot:  %#v\nwant: %#v", got, want)
	}
}
