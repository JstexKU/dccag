package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestCodexThemesPreserveContent(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		labels := make([]string, len(codexTabIDs))
		for i, name := range codexTabNames(lang) {
			labels[i] = fmt.Sprintf(" %d.%s ", i+1, name)
		}
		for tab := 0; tab < codexTabCount; tab++ {
			m.CodexTab = tab
			for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
				m.TermWidth, m.TermHeight = size[0], size[1]
				for _, scroll := range []int{0, 12, 500} {
					m.StatsScroll = scroll
					m.Theme = ThemeClassic
					a := m.renderInfoBookScreen()
					m.Theme = ThemeDarkFantasy
					assertSameThemedScreen(t, "codex", a, m.renderInfoBookScreen())
				}
			}
			for _, width := range []int{1, 10, 40, 80, 160} {
				want := strings.Join(labels, " ")
				if terminalCellWidth(want) > width {
					want = truncatePlain(fmt.Sprintf("[%d/%d] %s", tab+1, codexTabCount, codexTabNames(lang)[tab]), width)
				}
				for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
					m.Theme = theme
					got := m.renderCodexTabBar(width)
					if stripANSI(got) != want || lipgloss.Width(got) > width {
						t.Errorf("codex tab bar %s/%s/%d: got %q want %q", lang, theme, width, stripANSI(got), want)
					}
				}
			}
		}
	}
}

func TestLibraryThemesPreserveUnlocksAndNavigation(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for cat := LoreCatMastery; cat <= LoreCatBestiary; cat++ {
			volumes := GetVolumesByCategory(cat)
			if len(volumes) == 0 {
				continue
			}
			for _, unlocked := range []bool{false, true} {
				m.Legacy.UnlockedLore = NewUnlockedLoreStore()
				if unlocked {
					m.Legacy.UnlockedLore.Unlock(volumes[0].ID)
				}
				for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
					for _, focus := range []bool{false, true} {
						m.LibraryState = LibraryState{ActiveCategory: cat, ViewingDetails: focus, TextScrollY: 1}
						before := m.LibraryState
						m.Theme = ThemeClassic
						a := m.renderLibraryScreen(size[0], size[1])
						m.Theme = ThemeDarkFantasy
						b := m.renderLibraryScreen(size[0], size[1])
						assertSameThemedScreen(t, "library", a, b)
						if m.LibraryState != before || m.Legacy.UnlockedLore.IsUnlocked(volumes[0].ID) != unlocked {
							t.Fatal("library render changed unlock or navigation state")
						}
						if !unlocked && size[0] == 160 && !strings.Contains(stripANSI(b), T(lang, "library.not_yet_found")) {
							t.Fatal("locked volume message missing")
						}
					}
				}
			}
		}
	}
}

func TestTacticsAndStatsThemesPreserveContent(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.Stats.FallenHeroes = []FallenHeroRecord{
		{FullName: "Arin", Class: ClassWarrior, Cause: "Test", Floor: 2},
		{FullName: "Beren", Class: ClassMage, Floor: 3, Revived: true},
	}
	m.RestartCountdown = 10
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
			m.TermWidth, m.TermHeight = size[0], size[1]
			for _, variant := range []bool{false, true} {
				m.Tactics = DefaultTactics()
				if variant {
					for i, r := range tacticRanges {
						m.Tactics.setValue(i, r.max)
					}
				}
				for i := 0; i < tacticsCount; i++ {
					m.TacticsSel = i
					before := m.Tactics
					m.Theme = ThemeClassic
					a := m.renderTacticsScreen()
					m.Theme = ThemeDarkFantasy
					assertSameThemedScreen(t, "tactics", a, m.renderTacticsScreen())
					if m.Tactics != before || m.TacticsSel != i {
						t.Fatal("render changed tactics")
					}
				}
			}
			for _, defeat := range []bool{false, true} {
				m.State = StateStatsManual
				if defeat {
					m.State = StateDefeat
				}
				for _, scroll := range []int{0, 12, 500} {
					m.StatsScroll = scroll
					m.Theme = ThemeClassic
					a := m.View()
					m.Theme = ThemeDarkFantasy
					assertSameThemedScreen(t, "stats/defeat", a, m.View())
				}
			}
		}
	}
}
