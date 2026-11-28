package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestThemeSelectionMenuAndRestart(t *testing.T) {
	useTempSave(t)
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	before := fingerprint(m)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	chosen := next.(Model)
	if cmd != nil || chosen.Theme != ThemeDarkFantasy || !chosen.ThemeDirty {
		t.Fatal("menu theme key did not select Dark Fantasy")
	}
	if m.Theme.normalized() != ThemeClassic || fingerprint(chosen) != before ||
		chosen.MenuCountdown != m.MenuCountdown || chosen.MenuGen != m.MenuGen {
		t.Fatal("theme selection changed the old model or expedition/menu state")
	}
	for _, lang := range SupportedLanguages {
		chosen.Lang = lang
		for _, size := range [][2]int{{140, 46}, {90, 30}, {50, 22}} {
			chosen.TermWidth, chosen.TermHeight = size[0], size[1]
			if !strings.Contains(stripANSI(chosen.View()), T(lang, "menu.theme", T(lang, "theme.dark_fantasy"))) {
				t.Fatalf("theme hint missing for %s at %v", lang, size)
			}
		}
	}
	restarted := chosen.TerminalState.terminalStateForRestart(Point{})
	if restarted.Theme != ThemeDarkFantasy || !restarted.ThemeDirty {
		t.Fatal("restart lost theme preference")
	}
	chosen.toggleTheme()
	if chosen.Theme != ThemeClassic {
		t.Fatal("second toggle did not restore Classic")
	}
}

func TestThemePreferenceRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "theme.txt")
	if id, err := readThemePreference(path); err != nil || id != ThemeClassic {
		t.Fatalf("missing preference: %v %v", id, err)
	}
	for _, want := range []ThemeID{ThemeDarkFantasy, ThemeClassic} {
		if err := writeThemePreference(path, want); err != nil {
			t.Fatal(err)
		}
		if got, err := readThemePreference(path); err != nil || got != want {
			t.Fatalf("preference round trip: %v %v", got, err)
		}
	}
	if err := os.WriteFile(path, []byte("unknown"), 0o600); err != nil {
		t.Fatal(err)
	}
	if id, err := readThemePreference(path); err == nil || id != ThemeClassic {
		t.Fatal("invalid preference must fall back to Classic")
	}
}

func TestThemeOverrideAndNoSave(t *testing.T) {
	if got, err := initialTheme("", false); err != nil || got != ThemeClassic {
		t.Fatal("no-save default must be Classic")
	}
	if got, err := initialTheme("dark-fantasy", false); err != nil || got != ThemeDarkFantasy {
		t.Fatal("explicit theme must work with no-save")
	}
	if _, err := initialTheme("invalid", false); err == nil {
		t.Fatal("invalid CLI theme must be rejected")
	}
}

func TestThemePaletteColorProfiles(t *testing.T) {
	for _, profile := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		r := lipgloss.NewRenderer(io.Discard)
		r.SetColorProfile(profile)
		for _, p := range []ThemePalette{classicPalette(), darkFantasyPalette()} {
			frame := r.NewStyle().Foreground(p.Title).Render("DCCAG")
			if stripANSI(frame) != "DCCAG" || lipgloss.Width(frame) != 5 {
				t.Fatalf("profile %v changed visible text", profile)
			}
			if profile == termenv.Ascii && strings.Contains(frame, "\x1b") {
				t.Fatal("ASCII color profile emitted ANSI escapes")
			}
			if profile != termenv.Ascii && !strings.Contains(frame, "\x1b") {
				t.Fatalf("profile %v did not emit a color", profile)
			}
		}
	}
}
