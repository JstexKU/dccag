package main

import "testing"

func TestOverlayBlocksManualTownWalking(t *testing.T) {
	m := townModel(t)
	m.ManualMode = true
	m.enterTown(RetreatNone)
	m.TownPos = m.Town.Buildings[0].Front
	before := m.TownPos
	for _, screen := range []GameState{StateArmory, StateInfoBook, StateStatsManual, StateLibrary, StateDefeat} {
		m.State = screen
		press(m, "right")
		if m.TownPos != before || m.TownVisit {
			t.Fatalf("screen %v leaked movement to town", screen)
		}
	}
	m.State = StatePlaying
	press(m, "right")
	if m.TownPos == before {
		t.Fatal("movement must work after returning to gameplay")
	}
}

func TestOverlayBlocksManualTownTransactions(t *testing.T) {
	m := townModel(t)
	m.ManualMode = true
	m.enterTown(RetreatNone)
	m.Gold = 1000
	m.Bag = []EquipItem{generateItemForClass(ClassRogue, 1)}
	m.enterBuilding(m.Town.buildingFor(TownPhaseSellLoot))
	m.State = StateArmory
	before, section := m.Gold, m.MarketState.Section
	press(m, "tab")
	press(m, "enter")
	if m.Gold != before || len(m.Bag) != 1 || m.MarketState.Section != section || !m.TownVisit {
		t.Fatal("armory input leaked to market")
	}
	press(m, "esc")
	if m.State != StatePlaying || !m.TownVisit || m.TownWalking {
		t.Fatal("first Esc must close armory, not the market")
	}
	press(m, "esc")
	if m.TownVisit || !m.TownWalking {
		t.Fatal("second Esc must leave the market")
	}
}

func TestPausedManualStepCannotAutoMove(t *testing.T) {
	m := newPlayingModel(t)
	m.ManualMode, m.AutoMode = true, false
	pos, steps := m.PartyPos, m.Stats.TotalSteps
	press(&m, "n")
	if m.PartyPos != pos || m.Stats.TotalSteps != steps {
		t.Fatal("N must not explore automatically in manual mode")
	}
	m.enterTown(RetreatNone)
	townPos, phase := m.TownPos, m.TownPhase
	press(&m, "n")
	if m.TownPos != townPos || m.TownPhase != phase || m.TownVisit {
		t.Fatal("N must not advance the manual town")
	}
}

func TestPausedAutoStepStartsDefeatCountdown(t *testing.T) {
	m := newPlayingModel(t)
	m.AutoMode = false
	for _, h := range m.Party {
		h.IsDead = true
		h.HP = 0
	}
	cmd := press(&m, "n")
	if m.State != StateDefeat || m.RestartCountdown != 10 || cmd == nil {
		t.Fatal("paused defeat must schedule the restart countdown")
	}
}
