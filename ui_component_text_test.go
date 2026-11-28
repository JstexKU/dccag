package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestCreatorNameFieldCellWidth(t *testing.T) {
	const fieldWidth = creatorNameMax + 5
	for _, name := range []string{"", "Arin", "Макс漢e", strings.Repeat("漢", creatorNameMax), "e\u0301", "👩‍🚀"} {
		for _, active := range []bool{false, true} {
			field := creatorNameField(name, active)
			if terminalCellWidth(field) != fieldWidth || !strings.HasPrefix(field, "[ ") || !strings.HasSuffix(field, " ]") {
				t.Errorf("name field %q active=%v: %q width=%d", name, active, field, terminalCellWidth(field))
			}
			if active && !strings.Contains(field, "_") {
				t.Errorf("cursor hidden: %q", field)
			}
			if active && terminalCellWidth(name) > creatorNameMax && !strings.Contains(field, "…"+strings.Repeat("漢", 7)+"_") {
				t.Errorf("long name tail or cursor lost: %q", field)
			}
		}
	}
}

func TestCreatorWideNameDraftUnchanged(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.openCreator()
	m.handleCreatorKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(strings.Repeat("漢", creatorNameMax+1))})
	want := strings.Repeat("漢", creatorNameMax)
	if m.Creator.Draft.Name != want {
		t.Fatal("name input limit changed")
	}
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
				m.TermWidth, m.TermHeight = size[0], size[1]
				before := m.Creator
				frame := stripANSI(m.renderCreatorScreen())
				if !strings.Contains(frame, creatorNameField(want, true)) {
					t.Errorf("%s/%s/%v: name field missing", lang, theme, size)
				}
				if m.Creator != before {
					t.Fatal("render modified draft")
				}
			}
		}
	}
	m.handleCreatorKey(tea.KeyMsg{Type: tea.KeyBackspace})
	if m.Creator.Draft.Name != strings.Repeat("漢", creatorNameMax-1) {
		t.Fatal("backspace altered input behavior")
	}
}

func TestVIS003LibraryNarrowRetainsActiveTabColor(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State = StateLibrary
	m.TermWidth, m.TermHeight = 40, 24
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		m.LibraryState = LibraryState{ActiveCategory: LoreCatMastery}
		var baseline string
		for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
			r.SetColorProfile(profile)
			for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
				m.Theme = theme
				before := m.LibraryState
				frame := m.View()
				lines := strings.Split(frame, "\n")
				if len(lines) != 24 {
					t.Fatalf("unexpected library height: %d", len(lines))
				}
				tab := lines[3]
				// The first active tab fits, but the full six-tab row
				// exceeds 40 cells. Its Accent SGR must survive clipping.
				active := "[1] " + T(lang, "library.cat.mastery")
				if !strings.Contains(tab, m.themeStyles().Accent.Render(active)) {
					t.Errorf("%s/%v/%s: active tab style lost: %q", lang, profile, theme, tab)
				}
				assertThemeSGR(t, "narrow library tabs", tab, profile)
				if terminalCellWidth(tab) != 40 || !strings.Contains(stripANSI(tab), "…") {
					t.Errorf("expected clipped fixed-width row: %q", tab)
				}
				visible := stripANSI(frame)
				if baseline == "" {
					baseline = visible
				}
				if visible != baseline || m.LibraryState != before {
					t.Errorf("%s/%v/%s: theme/profile changed text or navigation", lang, profile, theme)
				}
			}
		}
	}
}

func TestLogPrefixFitsAndRetainsTone(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.Logs = []logEntry{{Tone: logDanger, Raw: "abcdefghijklmnopqrstu"}}
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			frame := m.renderLogBox(18, 5)
			want := "> " + m.themeStyles().Danger.Render("abcdefghijklmno…")
			if !strings.Contains(frame, want) {
				t.Errorf("%v/%s: log text or tone lost: %q", profile, theme, frame)
			}
			for _, line := range strings.Split(frame, "\n") {
				if terminalCellWidth(line) != 20 {
					t.Errorf("log row width %d != 20: %q", terminalCellWidth(line), line)
				}
			}
		}
	}
}
