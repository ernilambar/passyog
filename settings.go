package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

const defaultLength = 20

// Settings describes the password a user asked for, remembered between launches.
type Settings struct {
	Length       int  `json:"length"`
	Lowercase    bool `json:"lowercase"`
	Uppercase    bool `json:"uppercase"`
	Digits       bool `json:"digits"`
	Symbols      bool `json:"symbols"`
	SafeSymbols  bool `json:"safeSymbols"`
	NoLookalikes bool `json:"noLookalikes"`
	RequireEach  bool `json:"requireEach"`
}

func defaultSettings() Settings {
	return Settings{
		Length:       defaultLength,
		Lowercase:    true,
		Uppercase:    true,
		Digits:       true,
		Symbols:      true,
		NoLookalikes: true,
		RequireEach:  true,
	}
}

func (s Settings) passwordOptions() PasswordOptions {
	return PasswordOptions{
		Length:       clampLength(s.Length),
		Lowercase:    s.Lowercase,
		Uppercase:    s.Uppercase,
		Digits:       s.Digits,
		Symbols:      s.Symbols,
		SafeSymbols:  s.SafeSymbols,
		NoLookalikes: s.NoLookalikes,
		RequireEach:  s.RequireEach,
	}
}

func (s Settings) hasCharacterType() bool {
	return s.Lowercase || s.Uppercase || s.Digits || s.Symbols
}

func clampLength(value int) int {
	return min(maxLength, max(minLength, value))
}

// loadSettings reads saved settings, keeping defaults for missing or invalid
// values. Anything unreadable falls back to the defaults.
func loadSettings(path string) Settings {
	settings := defaultSettings()
	if path == "" {
		return settings
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return settings
	}
	var saved map[string]json.RawMessage
	if err := json.Unmarshal(data, &saved); err != nil {
		return settings
	}

	if raw, ok := saved["length"]; ok {
		var value *float64
		if json.Unmarshal(raw, &value) == nil && value != nil && !math.IsNaN(*value) && !math.IsInf(*value, 0) {
			settings.Length = clampLength(int(math.Round(*value)))
		}
	}
	for key, field := range map[string]*bool{
		"lowercase":    &settings.Lowercase,
		"uppercase":    &settings.Uppercase,
		"digits":       &settings.Digits,
		"symbols":      &settings.Symbols,
		"safeSymbols":  &settings.SafeSymbols,
		"noLookalikes": &settings.NoLookalikes,
		"requireEach":  &settings.RequireEach,
	} {
		raw, ok := saved[key]
		if !ok {
			continue
		}
		var value *bool
		if json.Unmarshal(raw, &value) == nil && value != nil {
			*field = *value
		}
	}
	return settings
}

func saveSettings(path string, settings Settings) error {
	if path == "" {
		return nil
	}
	settings.Length = clampLength(settings.Length)
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'))
}

// configPaths returns where settings and window state live, or empty paths
// when the user config folder cannot be found.
func configPaths() (settingsPath, windowPath string) {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return "", ""
	}
	base := filepath.Join(dir, "Passyog")
	return filepath.Join(base, "settings.json"), filepath.Join(base, "window.json")
}

// writeFileAtomic replaces path as a whole, so being interrupted mid-write
// leaves the last complete file.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	name := file.Name()
	if _, err := file.Write(data); err != nil {
		file.Close()
		os.Remove(name)
		return err
	}
	if err := file.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}
