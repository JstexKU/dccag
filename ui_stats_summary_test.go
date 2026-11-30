package main

import (
	"strings"
	"testing"
)

func TestExpeditionSummaryDistinguishesCurrentRunAndDefeat(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.Lang = LangEN
	m.MaxFloor, m.Floor, m.Gold, m.RestartCountdown = 8, 3, 1234, 7
	m.State = StateStatsManual
	current := stripANSI(m.View())
	if !strings.Contains(current, "CURRENT EXPEDITION") || !strings.Contains(current, "Deepest floor: 8") ||
		!strings.Contains(current, "Projected legacy: +185G") || !strings.Contains(current, "[S/Esc]") ||
		strings.Contains(current, "no fighters left standing") {
		t.Fatalf("incorrect current expedition summary:\n%s", current)
	}

	m.State = StateDefeat
	for _, hero := range m.Party {
		hero.IsDowned = true
		hero.CauseOfDeath = "Overcome by poison"
	}
	first := stripANSI(m.View())
	if !strings.Contains(first, "Overcome by poison") || !strings.Contains(first, "UNCONSCIOUS FIGHTERS") {
		t.Fatal("defeat history does not show the unconscious fighters")
	}
	m.StatsScroll = m.secondaryMaxScroll()
	defeat := stripANSI(m.View())
	for _, want := range []string{"DEFEAT", "no fighters left standing", "Deepest floor: 8", "Inherited gold: +185G", "7 sec.", "[R]", "[Q]"} {
		if !strings.Contains(defeat, want) {
			t.Fatalf("defeat lost %q while scrolling:\n%s", want, defeat)
		}
	}
	if strings.Contains(defeat, "[S/Esc]") || legacyAfterRun(m).TreasuryGold != 185 {
		t.Fatal("defeat exposed an invalid action or incorrect inheritance")
	}
}
