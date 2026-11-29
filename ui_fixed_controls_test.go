package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestFixedControlsAndFocusAcrossResize(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State, m.AutoMode = StatePlaying, false
	for i := 0; i < 10000 && m.Combat == nil && m.State == StatePlaying; i++ {
		m.advancePausedStep()
	}
	if m.Combat == nil {
		t.Fatal("first encounter missing")
	}
	m.ManualMode = true
	living := m.livingMobs()
	if len(living) < 2 {
		t.Fatal("expected multiple enemies")
	}
	target := living[len(living)-1]
	m.Combat.Focus = target
	// Keep the normal pending turn if it is a hero; otherwise select an
	// existing hero queue entry for a rendering-only command fixture.
	if m.pendingHero() == nil {
		for i, e := range m.Combat.TurnQueue {
			if e.Type == CombatantHero && e.HeroRef != nil && !e.HeroRef.IsDead {
				m.Combat.TurnIdx = i
				break
			}
		}
	}
	if !m.awaitingCommand() {
		t.Fatal("expected pending hero command")
	}
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
				m.Symbols = symbols
				for _, lang := range SupportedLanguages {
					m.Lang = lang
					before, turn, hero := fingerprint(m), m.Combat.TurnIdx, m.pendingHero()
					combat, queue, tactics := m.Combat, slices.Clone(m.Combat.TurnQueue), m.Tactics
					for _, size := range [][2]int{{120, 40}, {39, 24}, {40, 23}, {40, 24}, {60, 30}, {80, 24}, {100, 35}, {160, 50}, {240, 65}, {60, 80}, {120, 40}} {
						next, cmd := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
						m = next.(Model)
						if cmd != nil || fingerprint(m) != before || m.pickTarget() != target || m.Combat != combat || !slices.Equal(m.Combat.TurnQueue, queue) || m.Combat.TurnIdx != turn || m.pendingHero() != hero || m.Tactics != tactics {
							t.Fatal("resize changed combat")
						}
						frame := m.View()
						rows := strings.Split(frame, "\n")
						if size[0] < minFrameWidth || size[1] < minFrameHeight {
							if len(rows) > size[1] || !strings.Contains(stripANSI(frame), "[Q]") {
								t.Fatalf("%v: invalid small viewport", size)
							}
							for _, row := range rows {
								if terminalCellWidth(row) > size[0] {
									t.Fatalf("%v: small viewport row too wide", size)
								}
							}
							continue
						}
						if len(rows) != size[1] {
							t.Fatalf("%v: frame height=%d", size, len(rows))
						}
						for _, row := range rows {
							if terminalCellWidth(row) > size[0] {
								t.Errorf("%v: frame row too wide: %q", size, row)
							}
						}
						budget := m.planPlayingFrame(size[0], size[1]).Budget
						top := stripANSI(m.applySymbolProfile("╭"))
						bottom := stripANSI(m.applySymbolProfile("╰"))
						if !strings.HasPrefix(stripANSI(rows[1]), top) || !strings.HasPrefix(stripANSI(rows[budget.MapRows]), bottom) {
							t.Fatalf("%v/%s: map frame missing", size, lang)
						}
						focus := stripANSI(rows[len(rows)-3])
						if !strings.Contains(focus, m.monsterName(target)) || !strings.HasSuffix(focus, fmt.Sprintf(" %d/%d", target.HP, target.MaxHP)) {
							t.Errorf("%v/%s: target missing: %q", size, lang, focus)
						}
						footer := stripANSI(strings.Join(rows[len(rows)-2:], " "))
						for _, key := range []string{"[A]", "[Space]", "[D]", "[P]", "[F]", "[H]", "[M]", "[Q]"} {
							if !strings.Contains(footer, key) {
								t.Errorf("%v/%s: lost %s: %q", size, lang, key, footer)
							}
						}
						if fingerprint(m) != before {
							t.Fatal("render changed expedition")
						}
					}
				}
			}
		}
	}
	combat, turn, hero := m.Combat, m.Combat.TurnIdx, m.pendingHero()
	next, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: 24})
	m = next.(Model)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = next.(Model)
	for i := range m.Party {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{rune('1' + i)}})
		m = next.(Model)
		if m.State != StateCharacter || m.CharIndex != i {
			t.Fatalf("hero %d is unavailable during combat at 40x24", i+1)
		}
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = next.(Model)
	if m.State != StatePlaying || m.Combat != combat || m.Combat.TurnIdx != turn || m.pendingHero() != hero {
		t.Fatal("examining the party changed the pending combat turn")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = next.(Model)
	if m.Combat != nil && m.Combat.TurnIdx == turn {
		t.Fatal("A did not consume the hero's turn after restoring the original size")
	}
}

func TestCompactFooterBindingsFit(t *testing.T) {
	for _, lang := range SupportedLanguages {
		for _, key := range []string{"combat.1", "combat.2", "wait.1", "wait.2", "explore.1", "explore.2", "town.1", "town.2", "auto.1", "auto.2", "shop"} {
			s := T(lang, "ctl.fixed."+key)
			if terminalCellWidth(s) > minFrameWidth {
				t.Errorf("%s/%s: too wide: %q", lang, key, s)
			}
		}
	}
	for _, scenario := range []string{"dungeon", "town", "combat"} {
		m := benchmarkViewModel(t, scenario, 40, 24)
		for _, lang := range SupportedLanguages {
			m.Lang = lang
			for _, manual := range []bool{false, true} {
				m.ManualMode = manual
				rows := m.fixedControlRows(40)
				if len(rows) != 2 || !strings.Contains(stripANSI(strings.Join(rows, " ")), "[Q]") {
					t.Fatalf("%s/%s: missing exit: %q", scenario, lang, rows)
				}
				for _, row := range rows {
					if terminalCellWidth(row) > 40 {
						t.Errorf("%s/%s: wide footer: %q", scenario, lang, row)
					}
				}
			}
		}
	}
}
