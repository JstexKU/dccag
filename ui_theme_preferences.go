package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Appearance is stored separately from save.json. No gameplay schema change
// or profile migration is necessary, and old binaries ignore this file.
func themePreferencePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "dccag", "theme.txt"), nil
}

func readThemePreference(path string) (ThemeID, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ThemeClassic, nil
	}
	if err != nil {
		return ThemeClassic, err
	}
	id, ok := parseThemeID(strings.TrimSpace(string(raw)))
	if !ok {
		return ThemeClassic, fmt.Errorf("unknown theme in %s", path)
	}
	return id, nil
}

func writeThemePreference(path string, id ThemeID) error {
	if id == "" {
		id = ThemeClassic
	}
	id, ok := parseThemeID(string(id))
	if !ok {
		return fmt.Errorf("unknown theme")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return replaceSaveFile(path, []byte(string(id)+"\n"))
}

func initialTheme(override string, preferencesEnabled bool) (ThemeID, error) {
	if override != "" {
		id, ok := parseThemeID(override)
		if !ok {
			return ThemeClassic, fmt.Errorf("invalid -theme %q: use classic or dark-fantasy", override)
		}
		return id, nil
	}
	if !preferencesEnabled {
		return ThemeClassic, nil
	}
	path, err := themePreferencePath()
	if err == nil {
		var id ThemeID
		id, err = readThemePreference(path)
		if err == nil {
			return id, nil
		}
	}
	fmt.Fprintf(os.Stderr, "Cannot load theme preference (using Classic): %v\n", err)
	return ThemeClassic, nil
}

func persistTheme(id ThemeID) error {
	path, err := themePreferencePath()
	if err != nil {
		return err
	}
	return writeThemePreference(path, id)
}
