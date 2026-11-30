package main

import (
	"strings"
	"testing"
)

func TestReferenceNavigationPreservesState(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.State = StateLibrary
	volumes := m.libraryVolumes()
	if len(volumes) < 2 {
		t.Fatal("need at least two volumes")
	}
	m.Legacy.UnlockedLore = NewUnlockedLoreStore()
	m.Legacy.UnlockedLore.Unlock(volumes[1].ID)
	press(&m, "f")
	if found := m.libraryVolumes(); len(found) != 1 || found[0].ID != volumes[1].ID {
		t.Fatal("filter must expose only unlocked volumes")
	}
	press(&m, "enter")
	if !m.LibraryState.ViewingDetails {
		t.Fatal("filtered volume cannot be read")
	}

	m.State, m.CodexTab = StateInfoBook, 2
	press(&m, "right")
	first := m.StatsScroll
	press(&m, "right")
	if first == 0 || m.StatsScroll <= first {
		t.Fatal("bestiary did not advance to the next biome")
	}
	press(&m, "left")
	if m.StatsScroll != first {
		t.Fatal("bestiary did not return to the previous biome")
	}

	m.State, m.InTown, m.TownVisit, m.ManualMode = StatePlaying, true, true, true
	m.TownPhase, m.GateState.Mode = TownPhaseDepart, gateModeFloors
	m.GateState.Floors = []GateFloorInfo{{Floor: 2, Biome: getBiome(2).Name, RecLevel: 3}, {Floor: 8, Biome: getBiome(8).Name, RecLevel: 9}}
	press(&m, "down")
	frame := stripANSI(m.View())
	if !strings.Contains(frame, "▶ 8") || !strings.Contains(strings.Join(strings.Fields(frame), " "), T(m.Lang, "gate.party_ready", 9)) ||
		!strings.Contains(frame, "[Enter]") || m.GateState.FloorCursor != 1 {
		t.Fatalf("gate selection or readiness missing: %q", frame)
	}
}
