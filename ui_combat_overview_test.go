package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCombatOverviewShowsWholePackAndKeepsControls(t *testing.T) {
	m := benchmarkViewModel(t, "combat", 40, 24)
	m.Lang, m.ManualMode, m.AutoMode = LangEN, true, false
	m.Combat.Pack = &MonsterPack{}
	m.Combat.TurnQueue = []TurnOrderEntry{{Type: CombatantHero, HeroRef: m.Party[0]}}
	m.Combat.TurnIdx = 0
	for i := 0; i < 9; i++ {
		mob := &Monster{NameKey: "mob.orc", HP: 110 + i, MaxHP: 999, Affix: AffixPoison}
		m.Combat.Pack.Members = append(m.Combat.Pack.Members, mob)
		m.Combat.TurnQueue = append(m.Combat.TurnQueue, TurnOrderEntry{Type: CombatantMonster, MonsterRef: mob})
	}
	m.Combat.Focus = m.Combat.Pack.Members[8]
	m.addEvent(logAccent, "combat.log.start", 9)
	m.addEvent(logHeal, "ctl.guard", m.Party[0].DisplayName(m.Lang))
	action := m.latestCombatAction()
	m.addEvent(logAccent, "ctl.mode_manual")
	before := fingerprint(m)
	press(&m, "o")
	if !m.CombatOverview || !m.awaitingCommand() || fingerprint(m) != before {
		t.Fatal("opening the overview changed the pending encounter")
	}
	for _, size := range [][2]int{{40, 24}, {80, 24}, {120, 40}} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(Model)
		for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
			m.Symbols = symbols
			frame := stripANSI(m.View())
			rows := strings.Split(frame, "\n")
			if len(rows) != size[1] {
				t.Fatalf("%v: height = %d", size, len(rows))
			}
			for _, row := range rows {
				if terminalCellWidth(row) > size[0] {
					t.Fatalf("%v: oversized row %q", size, row)
				}
			}
			for i := 0; i < 9; i++ {
				if !strings.Contains(frame, fmt.Sprintf("E%d ", i+1)) || !strings.Contains(frame, fmt.Sprintf("%d/999", 110+i)) {
					t.Fatalf("%v: enemy %d absent", size, i+1)
				}
			}
			for _, text := range []string{"Your turn", "[A]", "[Q]", "H1", "Last action", m.applySymbolProfile(action)} {
				if !strings.Contains(strings.Join(strings.Fields(frame), " "), strings.Join(strings.Fields(text), " ")) {
					t.Fatalf("%v: missing %q", size, text)
				}
			}
		}
	}
	press(&m, "left")
	if m.pickTarget() != m.Combat.Pack.Members[7] {
		t.Fatal("overview intercepted enemy selection")
	}
	press(&m, "o")
	if m.CombatOverview || !m.awaitingCommand() {
		t.Fatal("closing the overview changed the pending turn")
	}
}

func TestCombatControlHintsMatchModeAndPotionRecipient(t *testing.T) {
	m := benchmarkViewModel(t, "combat", 40, 24)
	m.Lang, m.ManualMode, m.AutoMode = LangEN, true, false
	hero := m.Party[0]
	m.Combat.TurnQueue = []TurnOrderEntry{{Type: CombatantHero, HeroRef: hero}}
	m.Combat.TurnIdx, m.Combat.FleeCooldown = 0, 3
	hero.Potions = []*Potion{{Type: PotionHP}, nil, {Type: PotionMP}}
	press(&m, "p")
	press(&m, "right")
	recipient := m.Combat.PotionTo
	footer := func() string { return stripANSI(strings.Join(m.fixedControlRows(40), " ")) }
	for _, hint := range []string{"[1]", "[3]", recipient.DisplayName(m.Lang), "[Esc]", "[M]", "[Q]"} {
		if !strings.Contains(footer(), hint) {
			t.Fatalf("potion menu missing %q: %q", hint, footer())
		}
	}
	if recipient == hero || strings.Contains(footer(), "[2]") || strings.Contains(footer(), "[A]") {
		t.Fatal("empty slot or attack advertised in the potion menu")
	}
	press(&m, "esc")
	if m.Combat.PotionMenu || !strings.Contains(footer(), "F:3") || strings.Contains(footer(), "[F]") {
		t.Fatal("flee cooldown or cancel state is ambiguous")
	}
	press(&m, "m")
	if m.ManualMode || !strings.Contains(footer(), "[Space] Pause") || strings.Contains(footer(), "[A]") {
		t.Fatal("auto state advertises manual commands")
	}
	press(&m, " ")
	if !strings.Contains(footer(), "[Space] Resume") {
		t.Fatal("paused auto state does not display the resume binding")
	}
}

func TestCombatOverviewDoesNotPauseAutopilot(t *testing.T) {
	m := benchmarkViewModel(t, "combat", 40, 24)
	m.ManualMode, m.AutoMode = false, true
	press(&m, "o")
	before, turn := fingerprint(m), m.Combat.TurnIdx
	next, cmd := m.Update(TickMsg{Gen: m.TickGen})
	m = next.(Model)
	if cmd == nil || (m.Combat != nil && m.Combat.TurnIdx == turn && fingerprint(m) == before) {
		t.Fatal("overview paused the automatic combat tick")
	}
	if m.Combat != nil && !m.CombatOverview {
		t.Fatal("a combat tick closed the overview")
	}
}
