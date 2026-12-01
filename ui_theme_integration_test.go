package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Exercise actual views under explicit color profiles, rather than relying on
// the CI terminal's automatic no-color detection. The ANSI truncation and
// small-window geometry issues documented in UX-003/004 are separate work.
func TestThemeViewSmokeAcrossProfiles(t *testing.T) {
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			for _, lang := range SupportedLanguages {
				m := benchmarkViewModel(t, "dungeon", 120, 40)
				m.Theme, m.Lang = theme, lang
				for _, scenario := range []string{"menu", "dungeon", "combat", "town", "character", "armory", "creator", "codex", "library", "tactics", "stats", "defeat"} {
					switch scenario {
					case "menu":
						m.State = StateMenu
					case "dungeon", "combat", "town":
						m = benchmarkViewModel(t, scenario, 120, 40)
						m.Theme, m.Lang = theme, lang
					case "character":
						m.State = StateCharacter
					case "armory":
						m.State = StateArmory
					case "creator":
						m.openCreator()
					case "codex":
						m.State = StateInfoBook
					case "library":
						m.State = StateLibrary
					case "tactics":
						m.State = StateTactics
					case "stats":
						m.State = StateStatsManual
					case "defeat":
						m.State = StateDefeat
					}
					for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
						m.TermWidth, m.TermHeight = size[0], size[1]
						before := fingerprint(m)
						frame := m.View()
						label := fmt.Sprintf("%v/%s/%s/%s/%v", profile, theme, lang, scenario, size)
						if strings.TrimSpace(stripANSI(frame)) == "" {
							t.Errorf("%s: empty visible frame", label)
						}
						if profile == termenv.Ascii && strings.Contains(frame, "\x1b") {
							t.Errorf("%s: no-color frame emitted escape", label)
						}
						if fingerprint(m) != before {
							t.Fatalf("%s: view modified expedition", label)
						}
					}
				}
			}
		}
	}
}

func TestLightBackgroundViewPreservesTextAndGameState(t *testing.T) {
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			for _, scenario := range []string{"dungeon", "combat", "town", "menu", "character"} {
				for _, size := range [][2]int{{40, 24}, {120, 40}} {
					fixture := scenario
					if scenario == "menu" || scenario == "character" {
						fixture = "dungeon"
					}
					m := benchmarkViewModel(t, fixture, size[0], size[1])
					m.Theme = theme
					if scenario == "menu" {
						m.State = StateMenu
					} else if scenario == "character" {
						m.State = StateCharacter
					}
					dark := m.View()
					m.LightBackground = true
					before := fingerprint(m)
					light := m.View()
					label := fmt.Sprintf("%v/%s/%s/%v", profile, theme, scenario, size)
					if stripANSI(dark) != stripANSI(light) ||
						lipgloss.Width(dark) != lipgloss.Width(light) ||
						lipgloss.Height(dark) != lipgloss.Height(light) {
						t.Fatalf("%s: background selection changed visible content or geometry", label)
					}
					if profile == termenv.Ascii && strings.Contains(light, "\x1b") {
						t.Errorf("%s: no-color frame emitted escape", label)
					}
					if fingerprint(m) != before {
						t.Fatalf("%s: light view changed expedition", label)
					}
				}
			}
		}
	}
}


func TestPolishedPartyBannerAndTacticsDetails(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 120, 40)
	m.Relic = &PartyRelic{Type: RelicObsidianAnvil, NameKey: "relic.obsidian_anvil.name.1", DescKey: "codex.relic_anvil_desc"}
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, count := range []int{0, m.currentBagCapacity(), m.currentBagCapacity()+3} {
				m.Bag = make([]EquipItem, count)
				for _, size := range [][2]int{{120,40},{160,50}} {
					p := m.planPlayingFrame(size[0], size[1])
					frame := m.renderFullPartyRows(p)
					if lipgloss.Width(frame)>p.Budget.Width || lipgloss.Height(frame)>p.Budget.PartyRows {
						t.Fatalf("%s %v: party exceeds budget", lang,size)
					}
					plain := stripANSI(frame)
					if !strings.Contains(plain, "[H]") || !strings.Contains(plain, fmt.Sprintf("%d/%d",count,m.currentBagCapacity())) {
						t.Fatalf("%s %v: missing inventory capacity or details",lang,size)
					}
					for _, word := range strings.Fields(m.partyRelicName()) {
						if !strings.Contains(plain,word) {
							t.Fatalf("%s %v: missing relic name part %q",lang,size,word)
						}
					}
				}
			}
			m.State, m.TermWidth, m.TermHeight = StateTactics, 40, 24
			for i,r := range tacticRanges {
				if r.isBool {continue}
				m.TacticsSel=i
				before:=m.Tactics
				unit:=""
				if r.isPct {unit="%"}
				want:=T(lang,"tactics.range",r.min,r.max,unit,r.step,unit)
				if !strings.Contains(stripANSI(m.renderTacticsScreen()),want) || m.Tactics!=before {
					t.Fatalf("%s tactic %d: missing bounds or mutated settings",lang,i)
				}
			}
		}
	}
}
