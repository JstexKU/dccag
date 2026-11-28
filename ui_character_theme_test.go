package main

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func assertSameThemedScreen(t *testing.T, label, a, b string) {
	t.Helper()
	if stripANSI(a) != stripANSI(b) ||
		lipgloss.Width(a) != lipgloss.Width(b) ||
		lipgloss.Height(a) != lipgloss.Height(b) {
		t.Errorf("%s: theme changed text or dimensions", label)
	}
}

func TestCharacterAndArmoryThemesPreserveContent(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
			m.TermWidth, m.TermHeight = size[0], size[1]
			for _, state := range []string{"alive", "downed", "dead", "lost"} {
				h := m.Party[0]
				h.IsDowned, h.IsDead, h.LostInAbyss = state == "downed", state == "dead", state == "lost"
				h.Stress = 90
				h.PoisonTurns = 2
				h.ExpElixirPct = 10
				for _, idx := range []int{0, len(m.Party)-1} {
					m.CharIndex = idx
					for _, scroll := range []int{0, 12, 500} {
						m.StatsScroll = scroll
						m.Theme = ThemeClassic
						before := fingerprint(m)
						a := m.renderCharacterScreen()
						armory := m.renderArmoryScreen()
						lines := m.charSheetLines(m.Party[idx])
						m.Theme = ThemeDarkFantasy
						assertSameThemedScreen(t, "character", a, m.renderCharacterScreen())
						assertSameThemedScreen(t, "armory", armory, m.renderArmoryScreen())
						if other := m.charSheetLines(m.Party[idx]); len(lines) != len(other) {
							t.Error("sheet line count changed")
						} else {
							for i := range lines {
								assertSameThemedScreen(t, "sheet line", lines[i], other[i])
							}
						}
						if fingerprint(m) != before || m.StatsScroll != scroll {
							t.Fatal("render modified expedition or scroll")
						}
					}
				}
			}
		}
	}
}

func TestCreatorThemesPreserveDraft(t *testing.T) {
	a, b := newSessionRNG(42), newSessionRNG(42)
	m := initialModelWithRNG(a, TownLegacy{}, nil)
	_ = initialModelWithRNG(b, TownLegacy{}, nil)
	m.openCreator()
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
			m.TermWidth, m.TermHeight = size[0], size[1]
			for _, slot := range []int{0, 1, partySize-1} {
				m.switchSlot(slot)
				m.Creator.Draft.Name = "Arin"
				for _, row := range []int{rowName, rowRace, rowConfirm} {
					m.Creator.Row = row
					m.Creator.Err = "creator.err.name"
					before := m.Creator
					m.Theme = ThemeClassic
					classic := m.renderCreatorScreen()
					m.Theme = ThemeDarkFantasy
					assertSameThemedScreen(t, "creator", classic, m.renderCreatorScreen())
					if !reflect.DeepEqual(m.Creator, before) {
						t.Fatal("creator render modified draft")
					}
				}
			}
		}
	}
	if a.Int63() != b.Int63() {
		t.Fatal("creator preview consumed session RNG")
	}
}

func TestCharacterResourceThemeRoles(t *testing.T) {
	for _, tc := range []struct {
		id ThemeID
		p ThemePalette
	}{{ThemeClassic, classicPalette()}, {ThemeDarkFantasy, darkFantasyPalette()}} {
		m := Model{TerminalState: TerminalState{Theme: tc.id}}
		s := m.themeStyles()
		if s.SheetHPColor != tc.p.SheetHP || s.SheetStressColor != tc.p.SheetStress ||
			s.ExperienceColor != tc.p.Experience {
			t.Errorf("%s: incorrect sheet resource colors", tc.id)
		}
	}
}
