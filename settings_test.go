package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	want := Settings{
		Length:       42,
		Lowercase:    true,
		Uppercase:    false,
		Digits:       true,
		Symbols:      false,
		SafeSymbols:  true,
		NoLookalikes: true,
		RequireEach:  false,
	}
	if err := saveSettings(path, want); err != nil {
		t.Fatalf("saveSettings: %v", err)
	}
	if got := loadSettings(path); got != want {
		t.Fatalf("loadSettings = %+v, want %+v", got, want)
	}
}

func TestLoadSettingsFallsBackToDefaults(t *testing.T) {
	dir := t.TempDir()
	if got := loadSettings(filepath.Join(dir, "missing.json")); got != defaultSettings() {
		t.Fatalf("missing file: got %+v, want defaults", got)
	}
	broken := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(broken, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(broken); got != defaultSettings() {
		t.Fatalf("broken file: got %+v, want defaults", got)
	}
}

func TestLoadSettingsMergesValidValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	data := `{
		"length": 999,
		"lowercase": false,
		"uppercase": "no",
		"digits": true,
		"symbols": null,
		"safeSymbols": true
	}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	got := loadSettings(path)
	if got.Length != maxLength {
		t.Errorf("Length = %d, want %d", got.Length, maxLength)
	}
	if got.Lowercase {
		t.Error("Lowercase = true, want false")
	}
	if !got.Uppercase {
		t.Error("Uppercase = false, want default true for a non-boolean value")
	}
	if !got.Digits {
		t.Error("Digits = false, want true")
	}
	if !got.Symbols {
		t.Error("Symbols = false, want default true for null")
	}
	if !got.SafeSymbols {
		t.Error("SafeSymbols = false, want true")
	}
	if !got.NoLookalikes || !got.RequireEach {
		t.Errorf("missing options lost their defaults: %+v", got)
	}
}

func TestLoadSettingsClampsLength(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"length": 2.6}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(path).Length; got != minLength {
		t.Fatalf("Length = %d, want %d", got, minLength)
	}
}

func TestWindowStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	want := WindowState{X: -120, Y: 40, Width: 640, Height: 800, Maximised: true}
	if err := saveWindowState(path, want); err != nil {
		t.Fatalf("saveWindowState: %v", err)
	}
	got, ok := loadWindowState(path)
	if !ok || got != want {
		t.Fatalf("loadWindowState = %+v, %v, want %+v, true", got, ok, want)
	}
}

func TestWindowOnScreens(t *testing.T) {
	screens := []*application.Screen{{
		WorkArea: application.Rect{X: 0, Y: 0, Width: 1512, Height: 944},
	}}
	tests := map[string]struct {
		state WindowState
		want  bool
	}{
		"on screen":       {WindowState{X: 100, Y: 100, Width: 500, Height: 760}, true},
		"off to the left": {WindowState{X: -600, Y: 100, Width: 500, Height: 760}, false},
		"off below":       {WindowState{X: 100, Y: 1000, Width: 500, Height: 760}, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := windowOnScreens(test.state, screens); got != test.want {
				t.Fatalf("windowOnScreens = %v, want %v", got, test.want)
			}
		})
	}
}
