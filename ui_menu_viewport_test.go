package main

import (
	"strings"
	"testing"
)

func TestMenuViewportAtLayoutBoundaries(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State = StateMenu
	bp := defaultBlueprint()
	bp.Name = strings.Repeat("漢", creatorNameMax)
	m.Blueprint = &bp
	m.Companions = []HeroBlueprint{bp, bp, bp, bp}

	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, size := range [][2]int{{40, 24}, {65, 24}, {66, 24}, {119, 28}, {120, 27}, {120, 28}, {160, 50}} {
			m.TermWidth, m.TermHeight = size[0], size[1]
			for _, confirm := range []bool{false, true} {
				m.MenuConfirmRemove = confirm
				frame := stripANSI(m.renderMenuScreen())
				lines := strings.Split(frame, "\n")
				if len(lines) != size[1] {
					t.Fatalf("%v %v: height = %d", lang, size, len(lines))
				}
				for _, line := range lines {
					if terminalCellWidth(line) != size[0] {
						t.Fatalf("%v %v: invalid width for %q", lang, size, line)
					}
				}
				launch, _, _ := strings.Cut(T(lang, "menu.launch"), "]")
				for _, text := range []string{launch + "]", "[Q]", "[X]", "[L]", "[+/-]", T(lang, "menu.countdown", m.MenuCountdown), bp.Name} {
					if !strings.Contains(frame, text) {
						t.Fatalf("%v %v: missing %q", lang, size, text)
					}
				}
				if size[0] == 40 && !strings.Contains(frame, "◖║◗") && !strings.Contains(frame, strings.TrimSpace(compactMenuArt[3])) {
					t.Fatal("configured party hid the compact illustration")
				}
				if !confirm && !strings.Contains(frame, "[C]") {
					t.Fatalf("%v %v: edit shortcut missing", lang, size)
				}
			}
		}
	}
}

func TestMenuArtUsesResponsiveVariants(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	for _, tc := range []struct {
		width, height int
		art           []string
	}{{40, 24, compactMenuArt}, {65, 24, compactMenuArt}, {66, 24, mediumMenuArt},
		{120, 27, mediumMenuArt}, {120, 28, wideMenuArt}, {160, 50, wideMenuArt}} {
		m.TermWidth, m.TermHeight = tc.width, tc.height
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			m.Symbols = SymbolASCII
			plain := stripANSI(m.View())
			for _, row := range tc.art {
				if !strings.Contains(plain, strings.TrimSpace(row)) {
					t.Fatalf("%dx%d %s/%s: missing illustration row %q", tc.width, tc.height, theme, m.Symbols, row)
				}
			}
			assertASCIIGraphics(t, "menu", plain)
		}
	}
}

func TestUnicodeMenuGateFitsAvailableSpace(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.Symbols = SymbolUnicode
	m.TermWidth, m.TermHeight = 40, 24
	for _, tc := range []struct {
		width, height int
		artWidth      int
		art           []string
	}{
		{19, 12, 19, compactUnicodeMenuArt},
		{60, 22, 35, mediumUnicodeMenuArt},
		{61, 21, 35, mediumUnicodeMenuArt},
		{61, 22, 61, largeUnicodeMenuArt},
		{18, 22, 0, nil},
		{61, 4, 0, nil},
	} {
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			art := m.menuArt(tc.width, tc.height)
			if len(art) != len(tc.art) {
				t.Fatalf("%dx%d %s: got %d art rows, want %d", tc.width, tc.height, theme, len(art), len(tc.art))
			}
			for i, row := range art {
				plain := stripANSI(row)
				if terminalCellWidth(plain) != tc.artWidth || strings.TrimRight(plain, " ") != tc.art[i] {
					t.Fatalf("%dx%d %s: wrong art row %q", tc.width, tc.height, theme, plain)
				}
			}
		}
	}
}

func TestMenuRefreshesSettingsWithoutRestartingCountdown(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.TermWidth, m.TermHeight = 40, 24
	m.Lang = LangEN
	count, generation := m.MenuCountdown, m.MenuGen
	press(&m, "+")
	if m.SpeedMs != 230 || !strings.Contains(stripANSI(m.View()), "230 ms/tick") {
		t.Fatal("menu did not reflect the speed shortcut")
	}
	press(&m, "2")
	if m.SpeedMs != 120 || !strings.Contains(stripANSI(m.View()), "120 ms/tick") {
		t.Fatal("menu did not reflect the fast preset")
	}
	press(&m, "m")
	press(&m, "l")
	if !m.ManualMode || m.Lang != LangBE || m.MenuCountdown != count || m.MenuGen != generation {
		t.Fatal("settings changed the countdown or failed to update")
	}
	for _, key := range []string{"enter", " "} {
		copy := m
		cmd := press(&copy, key)
		if cmd == nil || copy.State != StatePlaying || !copy.ManualMode || copy.SpeedMs != 120 {
			t.Fatalf("launch with %q did not preserve the chosen settings", key)
		}
	}
}
