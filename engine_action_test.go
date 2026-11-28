package main

import "testing"

func TestEngineManualActionGuardsState(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State, m.ManualMode = StateArmory, true
	pos, steps := m.PartyPos, m.Stats.TotalSteps
	if _, handled := m.performManualAction(actionInput{kind: actionRight}); handled {
		t.Fatal("overlay must reject dungeon movement")
	}
	if m.PartyPos != pos || m.Stats.TotalSteps != steps {
		t.Fatal("overlay changed gameplay state")
	}
	m.State, m.ManualMode = StatePlaying, false
	if _, handled := m.performManualAction(actionInput{kind: actionCamp}); handled {
		t.Fatal("automatic mode must reject manual camp")
	}
}

func TestEngineManualGuardAndPotion(t *testing.T) {
	m := newManualCombat(t, ClassMage, ClassWarrior)
	hero := m.pendingHero()
	hero.HP = 1
	p := createPotion(PotionHP, SizeMedium, 1)
	hero.Potions = []*Potion{&p}

	if _, handled := m.performManualAction(actionInput{kind: actionPotionMenu}); !handled || !m.Combat.PotionMenu {
		t.Fatal("typed potion action must open the menu")
	}
	before := m.Combat.TurnIdx
	if _, handled := m.performManualAction(actionInput{kind: actionSelectPotion, index: -1}); !handled || m.Combat.TurnIdx != before || len(hero.Potions) != 1 {
		t.Fatal("invalid potion index must not consume a turn")
	}
	if _, handled := m.performManualAction(actionInput{kind: actionSkill}); !handled || m.Combat.TurnIdx != before || !m.Combat.PotionMenu {
		t.Fatal("skill input must not escape the potion menu")
	}
	if _, handled := m.performManualAction(actionInput{kind: actionSelectPotion, index: 0}); !handled || hero.HP <= 1 || len(hero.Potions) != 0 || m.Combat.PotionMenu {
		t.Fatal("typed potion action must heal and consume the potion")
	}

	m = newManualCombat(t, ClassMage)
	hero = m.pendingHero()
	hero.Race = RaceHuman
	hero.MP = 0
	if _, handled := m.performManualAction(actionInput{kind: actionGuard}); !handled || !hero.IsGuarding || hero.MP != min(hero.MaxMP, 3) {
		t.Fatal("typed guard action must execute the guard turn")
	}
}

func TestEngineTownWalkAction(t *testing.T) {
	m := townModel(t)
	m.ManualMode = true
	m.enterTown(RetreatNone)
	b := m.Town.Buildings[0]
	m.TownPos = b.Front
	m.State = StateArmory
	if m.performTownWalkAction(actionInput{kind: actionUp}) || m.TownPos != b.Front || m.TownVisit {
		t.Fatal("overlay must reject town movement")
	}
	m.State = StatePlaying
	if !m.performTownWalkAction(actionInput{kind: actionUp}) || !m.TownVisit || m.TownPos != b.Door {
		t.Fatal("typed town movement must enter the building")
	}
	if m.performTownWalkAction(actionInput{kind: actionDown}) {
		t.Fatal("town walking must not handle input inside a building")
	}
}
