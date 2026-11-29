package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestCompactPartyPreservesAllHeroesAndResources(t *testing.T) {
	m := benchmarkViewModel(t, "combat", 40, 24)
	m.ManualMode = true
	m.AutoMode = false
	if len(m.Party) != 5 {
		t.Fatal("expected five heroes")
	}
	for i, h := range m.Party {
		h.CustomName = fmt.Sprintf("Hero%d", i+1)
		h.TitleKey = ""
		h.IsLeader = i == 0
		h.HP, h.MaxHP = 12+i, 50+i
		h.MP, h.MaxMP = 20+i, 60+i
		h.Stress = 95+i*25
	}
	m.Party[1].IsDead, m.Party[1].HP = true, 0
	m.Party[2].IsDowned, m.Party[2].HP = true, 0
	// Rendering fixture with a known living active hero and a long wide name.
	m.Party[3].CustomName = strings.Repeat("漢", 16)
	for i, e := range m.Combat.TurnQueue {
		if e.HeroRef == m.Party[4] {
			m.Combat.TurnIdx = i
			break
		}
	}
	if m.pendingHero() != m.Party[4] {
		t.Fatal("fixture needs an active hero")
	}
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, lang := range SupportedLanguages {
				m.Lang = lang
				before := fingerprint(m)
				for _, width := range []int{40, 60, 80, 100} {
					p := m.planPlayingFrame(width, 24)
					if !p.CompactParty && width <= 100 {
						t.Fatalf("expected compact layout at %d×24", width)
					}
					for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
						m.Symbols = symbols
						frame := m.applySymbolProfile(m.renderCompactRoster(width, compactRosterHeight(len(m.Party))))
						rows := strings.Split(stripANSI(frame), "\n")
						if len(rows) != 7 || lipgloss.Width(frame) != width {
							t.Fatalf("invalid compact dimensions %d: %q", width, frame)
						}
						for _, title := range []string{"[H]", "HP", "MP", "ST"} {
							if !strings.Contains(rows[0], title) {
								t.Errorf("header missing %q: %q", title, rows[0])
							}
						}
						for i, h := range m.Party {
							row := rows[i+1]
							for _, stat := range []string{fmt.Sprintf("%d/%d",h.HP,h.MaxHP),fmt.Sprintf("%d/%d",h.MP,h.MaxMP),fmt.Sprintf("%d/200",h.Stress)} {
								if !strings.Contains(row, stat) {
									t.Errorf("%d/%s hero%d: missing %q in %q",width,lang,i+1,stat,row)
								}
							}
							if i != 3 && !strings.Contains(row,h.CustomName) {
								t.Errorf("missing hero %d: %q",i+1,row)
							}
						}
						leader, active := "★", "▶"
						if symbols == SymbolASCII {
							leader, active = "*", ">"
						}
						if !strings.HasPrefix(rows[1]," "+leader+" ") ||
							!strings.HasPrefix(rows[2],"  X") ||
							!strings.HasPrefix(rows[3],"  !") ||
							!strings.HasPrefix(rows[5],active) ||
							!strings.Contains(rows[6],T(lang,"ui.dead")) ||
							!strings.Contains(rows[6],T(lang,"ui.downed")) {
							t.Errorf("status markers/legend lost: %q", rows)
						}
						if symbols == SymbolASCII {
							assertASCIIGraphics(t,"compact roster",frame)
						}
						assertThemeSGR(t,"compact roster",frame,profile)
						if fingerprint(m) != before {
							t.Fatal("compact rendering mutated expedition")
						}
					}
				}
			}
		}
	}
}

func TestCompactPartyKeepsMapSpaceAndHeroNavigation(t *testing.T) {
	m := benchmarkViewModel(t,"dungeon",40,24)
	m.AutoMode = false
	for _, size := range [][2]int{{40,24},{80,24},{80,30},{120,40},{160,50},{60,80}} {
		p := m.planPlayingFrame(size[0],size[1])
		b := p.Budget
		if b.MapRows < minMapRows || b.LogRows < minLogRows {
			t.Fatalf("mandatory space lost: %+v", p)
		}
		if size[1] == 24 && !p.CompactParty {
			t.Fatalf("compact mode missing: %v", size)
		}
		if size[1] >= 40 && p.CompactParty {
			t.Fatalf("full cards should fit: %v", size)
		}
		if p.CompactParty {
			extra := 0
			if p.ContextStrip { extra = 1 }
			if b.PartyRows != compactRosterHeight(len(m.Party))+extra {
				t.Fatalf("incomplete compact roster: %+v",p)
			}
		}
	}
	next,_ := m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune{'h'}})
	m=next.(Model)
	if m.State!=StateCharacter {
		t.Fatal("hero details not reachable via H")
	}
	for i:=range m.Party {
		next,_=m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune{rune('1'+i)}})
		m=next.(Model)
		if m.State!=StateCharacter || m.CharIndex!=i {
			t.Fatalf("hero %d not selectable",i+1)
		}
	}
	next,_=m.Update(tea.KeyMsg{Type:tea.KeyEsc})
	if next.(Model).State!=StatePlaying {
		t.Fatal("cannot return to compact party")
	}
}
