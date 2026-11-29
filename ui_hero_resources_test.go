package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestHeroResourceThresholds(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	h := m.Party[0]
	h.HP, h.MaxHP, h.MP, h.MaxMP = 20, 80, 12, 30
	h.Level, h.Exp = 2, 153
	h.PoisonTurns, h.ChilledTurns, h.IsGuarding = 2, 3, true
	for _, stress := range []struct {
		value int
		mark  string
	}{{99, ""}, {100, "!"}, {199, "!"}, {200, "!!"}} {
		h.Stress = stress.value
		want := fmt.Sprintf("%d/200%s", stress.value, stress.mark)
		cards := []string{
			m.renderHeroCard(h, 20, CardCompact), m.renderHeroCard(h, 30, CardMedium),
			m.renderHeroCard(h, 40, CardWide), strings.Join(m.charSheetLines(h), "\n"),
		}
		for i, card := range cards {
			plain := stripANSI(card)
			for _, text := range []string{"20/80!", "12/30", "153/300", want} {
				if !strings.Contains(plain, text) || strings.Contains(plain, want+"!") {
					t.Errorf("stress %d surface %d: expected %q in %q", stress.value, i, text, plain)
				}
			}
			if i < 3 && !strings.Contains(plain, "+3") {
				t.Errorf("surface %d hides concurrent effects: %q", i, plain)
			}
		}
	}
	h.HP++
	if hp := heroResources(h, m.themeStyles())[0]; hp.marker != "" {
		t.Fatal("HP above the critical threshold is marked")
	}
	h.HP, h.IsDowned = 0, true
	if hp := heroResources(h, m.themeStyles())[0]; hp.marker != "" {
		t.Fatal("downed state uses its own indicator")
	}
}

func TestPartyContextDetailsAndCompactResources(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.Lang = LangEN
	h := m.Party[0]
	h.PoisonTurns, h.ChilledTurns = 2, 3
	m.Legacy.TreasuryGold, m.Gold = 321, 100
	width := 40
	frame := stripANSI(m.renderCompactRoster(width, compactRosterHeight(len(m.Party))))
	for _, text := range []string{"+2", "321G +15G", "ST !100 !!200"} {
		if !strings.Contains(frame, text) {
			t.Errorf("compact roster missing %q", text)
		}
	}
	wider := stripANSI(m.renderCompactRoster(60, compactRosterHeight(len(m.Party))))
	if !strings.Contains(wider, "XP") || !strings.Contains(wider, fmt.Sprintf("%d/%d", h.Exp, h.NextLevelExp())) {
		t.Fatal("wider roster omits experience")
	}
	sheet := stripANSI(strings.Join(m.charSheetLines(h), "\n"))
	for _, text := range []string{T(m.Lang, "char.sec.equipment"), T(m.Lang, m.Relic.DescKey), "321G (+15G)", T(m.Lang, "char.state.chill", 3)} {
		if !strings.Contains(sheet, text) {
			t.Errorf("character sheet missing %q", text)
		}
	}
}
