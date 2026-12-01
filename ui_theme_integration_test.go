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


// The real-terminal audit found emoji width disagreements despite valid
// software geometry. Check the actual pre-padding rows for stable markers.
func TestAuditStableStatisticsAndTownMarkers(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 116, 41)
	m.Stats.FallenHeroes = []FallenHeroRecord{
		{FullName: "Arin", Class: ClassWarrior, Floor: 2},
		{FullName: "Mira", Class: ClassMage, Floor: 3, Revived: true},
	}
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
				m.Symbols = symbols
				for _, size := range [][2]int{{116, 41}, {40, 24}, {120, 40}} {
					m.TermWidth, m.TermHeight = size[0], size[1]
					m.State = StateStatsManual
					m.InTown = false
					body := stripANSI(strings.Join(m.secondaryBodyRows(), "\n"))
					if strings.Contains(body, "☠") || strings.Contains(body, "✨") ||
						!strings.Contains(body, "X ") || !strings.Contains(body, "* ") {
						t.Fatalf("%s/%v: unstable statistics headings: %s", lang, size, body)
					}
					before := fingerprint(m)
					frame := m.View()
					if lipgloss.Width(frame) > size[0] || lipgloss.Height(frame) > size[1] || fingerprint(m) != before {
						t.Fatalf("%s/%v: statistics geometry or state changed", lang, size)
					}
					m.State, m.InTown = StatePlaying, true
					context := stripANSI(strings.Join(m.renderRightContentLines(120, 8), "\n"))
					for _, prefix := range []string{"F ", "B ", "+ ", "T "} {
						if !strings.Contains(context, "\n"+prefix) {
							t.Fatalf("%s: missing stable town marker %q", lang, prefix)
						}
					}
					for _, icon := range []string{"⚒", "🎒", "🏛", "🍻", "\ufe0f"} {
						if strings.Contains(context, icon) {
							t.Fatalf("unstable town marker %q", icon)
						}
					}
					if !strings.Contains(context, T(lang, m.TownEst.ChurchKey)) {
						t.Fatal("church name lost")
					}
				}
			}
		}
	}
}

func TestAuditRelicDescriptionMarksOmittedRows(t *testing.T) {
	description := "Expanded vision through the fog of war and discovery of hidden caches"
	for _, width := range []int{12, 20, 32, 48, 100} {
		full := wrapScrollableRows([]string{description}, width)
		for room := 0; room <= len(full)+1; room++ {
			rows := boundedRelicDescription(description, width, room)
			if len(rows) != min(room, len(full)) {
				t.Fatalf("width=%d room=%d: unexpected row count %v", width, room, rows)
			}
			for _, row := range rows {
				if terminalCellWidth(row) > width {
					t.Fatalf("width=%d: overlong description %q", width, row)
				}
			}
			if room > 0 && room < len(full) && !strings.HasSuffix(rows[len(rows)-1], "...") {
				t.Fatal("omitted text not signaled")
			}
			if room >= len(full) && strings.Join(rows, "\n") != strings.Join(full, "\n") {
				t.Fatal("complete description changed")
			}
		}
	}
	m := benchmarkViewModel(t, "dungeon", 116, 41)
	m.Relic = &PartyRelic{Type: RelicObsidianAnvil, NameKey: "relic.obsidian_anvil.name.1", DescKey: "codex.relic_anvil_desc"}
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, width := range []int{32, 38, 56, 90} {
				frame := m.renderPartyBanner(width, CardCompact)
				if !strings.Contains(stripANSI(frame), "[H]") || lipgloss.Width(frame) > width || lipgloss.Height(frame) > cardOuterHeight(CardCompact) {
					t.Fatalf("%s/%d: invalid relic card", lang, width)
				}
			}
		}
	}
}


func TestPartyGridFillsExactOuterBudget(t *testing.T) {
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, size := range [][2]int{{40, 24}, {80, 24}, {100, 35}, {116, 41}, {120, 40}, {160, 50}, {240, 65}, {320, 75}, {60, 80}} {
			m := benchmarkViewModel(t, "dungeon", size[0], size[1])
			for _, lang := range SupportedLanguages {
				m.Lang = lang
				for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
					m.Theme = theme
					p := m.planPlayingFrame(size[0], size[1])
					if p.CompactParty {
						continue
					}
					before := fingerprint(m)
					frame := m.renderFullPartyRows(p)
					lines := strings.Split(stripANSI(frame), "\n")
					wantHeight := ((len(m.Party)+1+p.Columns-1)/p.Columns)*cardOuterHeight(p.CardMode)
					if len(lines) != wantHeight {
						t.Fatalf("%v: party height %d, want %d", size, len(lines), wantHeight)
					}
					for _, row := range lines {
						if terminalCellWidth(row) != p.Budget.Width {
							t.Fatalf("%v/%s/%v: party row %d, want %d: %q", size, lang, theme, terminalCellWidth(row), p.Budget.Width, row)
						}
					}
					for start := 0; start < len(m.Party)+1; start += p.Columns {
						n := min(p.Columns, len(m.Party)+1-start)
						widths := partyCardRowWidths(p.Budget.Width, n)
						offset := 0
						top := []rune(lines[(start/p.Columns)*cardOuterHeight(p.CardMode)])
						for j, w := range widths {
							if w < p.Budget.Width/n || w > p.Budget.Width/n+1 ||
								top[offset] != '╭' || top[offset+w-1] != '╮' {
								t.Fatalf("%v: card %d not at allocated boundary", size, start+j)
							}
							var want string
							if start+j < len(m.Party) {
								want = m.renderHeroCard(m.Party[start+j], w, p.CardMode)
							} else {
								want = m.renderPartyBanner(w, p.CardMode)
							}
							if lipgloss.Width(want) != w {
								t.Fatalf("%v: actual card width %d, allocated %d", size, lipgloss.Width(want), w)
							}
							// The joined name row must contain the same card
							// text in the same position, including the banner.
							actualRow := lines[(start/p.Columns)*cardOuterHeight(p.CardMode)+1]
							wantRow := strings.Split(stripANSI(want), "\n")[1]
							if !strings.Contains(actualRow, wantRow) {
								t.Fatalf("%v: card %d contents lost", size, start+j)
							}
							offset += w
						}
						if offset != p.Budget.Width {
							t.Fatal("unallocated right edge")
						}
					}
					if fingerprint(m) != before {
						t.Fatal("party view changed expedition")
					}
				}
			}
		}
	}
}

func TestPartyCardAdaptiveBarAndClass(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 116, 41)
	h := m.Party[0]
	h.Class = ClassPaladin
	h.HP, h.MaxHP, h.MP, h.MaxMP = 35, 35, 20, 35
	h.Stress = 185
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		last := 0
		for _, width := range []int{20, 30, 38, 56, 90} {
			frame := stripANSI(m.renderHeroCard(h, width, CardCompact))
			rows := strings.Split(frame, "\n")
			if len(rows) != cardOuterHeight(CardCompact) || lipgloss.Width(frame) != width {
				t.Fatalf("%s/%d: invalid dimensions", lang, width)
			}
			barCells := 0
			for _, row := range rows {
				if strings.Contains(row, "HP [") {
					left, right := strings.Index(row, "["), strings.Index(row, "]")
					if left >= 0 && right > left {
						barCells = terminalCellWidth(row[left+1:right])
					}
				}
			}
			if barCells <= last && width > 20 {
				t.Fatalf("%s/%d: HP bar did not grow: %d <= %d", lang, width, barCells, last)
			}
			last = barCells
			if !strings.Contains(frame, "35/35") || !strings.Contains(frame, "20/35") || !strings.Contains(frame, "185/200!") {
				t.Fatalf("%s/%d: resource value lost", lang, width)
			}
			if width >= 38 && !strings.Contains(frame, T(lang, "class.paladin.name")) {
				t.Fatalf("%s/%d: full class omitted", lang, width)
			}
		}
	}
}


// Reproduce the compact six-column banner regression at the exact
// allocated widths, rather than relying only on the overall frame width.
func TestEqualWidthCompactBannerKeepsRelicLevel(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 120, 40)
	m.Relic = &PartyRelic{Type: RelicObsidianAnvil, NameKey: "relic.obsidian_anvil.name.1", DescKey: "codex.relic_anvil_desc"}
	m.Legacy.TreasuryGold, m.Gold = 321, 100
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, width := range []int{19, 20, 38} {
				for _, count := range []int{0, m.currentBagCapacity(), m.currentBagCapacity()+3} {
					m.Bag = make([]EquipItem, count)
					frame := m.renderPartyBanner(width, CardCompact)
					plain := stripANSI(frame)
					for _, want := range append(strings.Fields(m.partyRelicName()),
						"[H]", fmt.Sprintf("%s: %d/%d", T(lang, "ui.bag"), count, m.currentBagCapacity()), "321G", "+15G") {
						if !strings.Contains(plain, want) {
							t.Fatalf("%s/%d: missing %q in %q", lang, width, want, plain)
						}
					}
					if lipgloss.Width(frame) != width || lipgloss.Height(frame) != cardOuterHeight(CardCompact) {
						t.Fatalf("%s/%d: banner dimensions changed", lang, width)
					}
				}
			}
		}
	}
}
