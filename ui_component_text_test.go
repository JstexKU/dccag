package main

import (
	"fmt"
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
		// Every category must remain visible, not just the first tab of
		// the former clipped strip. The compact strip is a fixed row.
		for _, cat := range []LoreCategory{LoreCatMastery, LoreCatGenesis, LoreCatEthnography, LoreCatBellesLettres, LoreCatDiaries, LoreCatBestiary} {
			m.LibraryState = LibraryState{ActiveCategory: cat}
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
					tab := lines[2]
					active := fmt.Sprintf("[%d/6] %s", int(cat)+1, libraryCategoryNames(lang)[int(cat)])
					if !strings.Contains(tab, m.themeStyles().Accent.Render(active)) {
						t.Errorf("%s/%d/%v/%s: active tab style lost: %q", lang, cat, profile, theme, tab)
					}
					assertThemeSGR(t, "narrow library tabs", tab, profile)
					if terminalCellWidth(tab) != 40 || strings.TrimSpace(stripANSI(tab)) != active {
						t.Errorf("expected complete active category on fixed-width row: %q", tab)
					}
					visible := stripANSI(frame)
					if baseline == "" {
						baseline = visible
					}
					if visible != baseline || m.LibraryState != before {
						t.Errorf("%s/%d/%v/%s: theme/profile changed text or navigation", lang, cat, profile, theme)
					}
				}
			}
		}
	}
}

func TestLogPrefixFitsAndRetainsTone(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.Logs = []logEntry{{Tone: logDanger, Language: LangRU, Raw: "abcdefghijklmnopqrstu"}}
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			frame := m.renderLogBox(18, 5)
			want := "> " + m.themeStyles().Danger.Render("[Опасность] abc…")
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

func TestTruncatePlainLeftWideGraphemeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		input string
		width int
		want string
	}{
		{"ABC", 0, ""},
		{"ABC", 1, "…"},
		{"ABC", 2, "…C"},
		{"ABC", 3, "ABC"},
		{"漢字漢", 2, "…"},
		{"漢字漢", 3, "…漢"},
		{"漢字漢", 4, "…漢"},
		{"漢字漢", 5, "…字漢"},
		{"漢字漢", 6, "漢字漢"},
		{"abc漢z", 4, "…漢z"},
		{"abce\u0301", 2, "…e\u0301"},
		{"abc👩‍🚀", 3, "…👩‍🚀"},
		{"abc🇪🇪", 3, "…🇪🇪"},
		{"abc⚔️", 2, "…"},
		{"abc⚔️", 3, "…⚔️"},
	} {
		got := truncatePlainLeft(tc.input, tc.width)
		if got != tc.want || terminalCellWidth(got) > tc.width {
			t.Errorf("suffix(%q, %d) = %q width=%d, want %q", tc.input, tc.width, got, terminalCellWidth(got), tc.want)
		}
	}
	// Both odd and even budgets must hold for repeated wide graphemes.
	for _, glyph := range []string{"漢", "👩‍🚀", "🇪🇪", "⚔️", "👍🏽"} {
		input := strings.Repeat(glyph, 16)
		for width := 1; width < 32; width++ {
			want := "…" + strings.Repeat(glyph, (width-1)/2)
			if got := truncatePlainLeft(input, width); got != want {
				t.Errorf("%q width=%d: got %q want %q", glyph, width, got, want)
			}
		}
	}
}
