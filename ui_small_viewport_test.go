package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestSmallViewportFitsAndKeepsExit(t *testing.T) {
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
				m.Symbols = symbols
				for _, lang := range SupportedLanguages {
					m.Lang = lang
					for _, state := range []GameState{StateMenu, StatePlaying, StateCreator, StateLibrary, StateDefeat} {
						m.State = state
						for _, size := range [][2]int{{39, 24}, {40, 23}, {80, 12}, {20, 4}, {5, 2}, {1, 1}, {0, 24}, {40, 0}, {-1, -1}} {
							m.TermWidth, m.TermHeight = size[0], size[1]
							before := fingerprint(m)
							frame := m.View()
							if fingerprint(m) != before {
								t.Fatal("view changed expedition")
							}
							if size[0] <= 0 || size[1] <= 0 {
								if frame != "" {
									t.Fatalf("nonempty zero-area frame: %q", frame)
								}
								continue
							}
							if lipgloss.Width(frame) > size[0] || lipgloss.Height(frame) > size[1] || !strings.Contains(stripANSI(frame), "Q") {
								t.Fatalf("%v %s %s %v: invalid small frame %q", size, theme, lang, state, frame)
							}
							if size[0] >= 39 && size[1] >= 4 {
								for _, key := range []string{"viewport.small.title", "viewport.small.quit"} {
									if !strings.Contains(stripANSI(frame), T(lang, key)) {
										t.Errorf("%v: missing %s", size, key)
									}
								}
								if !strings.Contains(stripANSI(frame), "40x24") {
									t.Error("minimum size missing")
								}
							}
							assertThemeSGR(t, "small viewport", frame, profile)
						}
					}
				}
			}
		}
	}
}

func TestSmallViewportResizeKeepsCombatAndCreator(t *testing.T) {
	m := benchmarkViewModel(t, "combat", 120, 40)
	m.ManualMode = true
	m.AutoMode = false
	before, target := fingerprint(m), m.pickTarget()
	normal := m.View()
	next, cmd := m.Update(tea.WindowSizeMsg{Width: 39, Height: 24})
	small := next.(Model)
	if cmd != nil || small.View() == normal || fingerprint(small) != before || small.pickTarget() != target {
		t.Fatal("resize changed combat")
	}
	next, cmd = small.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if cmd != nil || fingerprint(next.(Model)) != before {
		t.Fatal("hidden attack accepted")
	}
	next, cmd = small.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	restored := next.(Model)
	if cmd != nil || fingerprint(restored) != before || restored.pickTarget() != target || restored.View() != normal {
		t.Fatal("restore changed combat or view")
	}
	m = initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.openCreator()
	m.TermWidth, m.TermHeight = 40, 23
	draft := m.Creator
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if cmd != nil || next.(Model).Creator != draft {
		t.Fatal("hidden creator changed draft")
	}
	for _, key := range []tea.KeyMsg{{Type: tea.KeyCtrlC}, {Type: tea.KeyRunes, Runes: []rune{'q'}}, {Type: tea.KeyRunes, Runes: []rune{'й'}}} {
		next, cmd = m.Update(key)
		if cmd == nil {
			t.Fatal("exit blocked")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok || next.(Model).Creator != draft {
			t.Fatal("unexpected exit command or draft change")
		}
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}, Paste: true})
	if cmd != nil || next.(Model).Creator != draft {
		t.Fatal("pasted quit key must not exit or modify hidden draft")
	}
}

func TestSmallViewportSavedHeroAndDraftReturn(t *testing.T) {
	for _, lang := range SupportedLanguages {
		m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
		m.Lang = lang
		m.Blueprint = &HeroBlueprint{Name: "Edan", Gender: GenderMale, Race: RaceElf, Class: ClassMage, Calling: CallingMentor}
		m.TermWidth, m.TermHeight = 40, 24
		for _, creator := range []bool{false, true} {
			if creator {
				m.openCreator()
				m.Creator.Draft = *m.Blueprint
			}
			if !strings.Contains(stripANSI(m.View()), "Edan") {
				t.Fatalf("%s creator=%v: saved hero missing at supported minimum", lang, creator)
			}
			draft := m.Creator
			state := m.State
			bp := *m.Blueprint
			next, cmd := m.Update(tea.WindowSizeMsg{Width: 38, Height: 20})
			small := next.(Model)
			visible := stripANSI(small.View())
			if cmd != nil || !strings.Contains(visible, T(lang, "viewport.small.title")) ||
				!strings.Contains(visible, "40x24") || !strings.Contains(visible, "Q") ||
				strings.Contains(visible, "Edan") {
				t.Fatalf("%s creator=%v: expected small-window warning: %q", lang, creator, visible)
			}
			next, cmd = small.Update(tea.WindowSizeMsg{Width: 40, Height: 24})
			m = next.(Model)
			if cmd != nil || m.State != state || m.Creator != draft || *m.Blueprint != bp ||
				!strings.Contains(stripANSI(m.View()), "Edan") {
				t.Fatalf("%s creator=%v: saved hero or draft not restored", lang, creator)
			}
		}
	}
}
