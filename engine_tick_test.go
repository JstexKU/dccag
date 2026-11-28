package main

import "testing"

func TestEngineAutomaticTickPolicy(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State = StatePlaying
	m.TickGen = 5
	before := m.Stats.TotalSteps
	if r := m.advanceAutomaticTick(4); r.action != tickStop || m.Stats.TotalSteps != before {
		t.Fatal("stale tick must not advance the engine")
	}
	m.State = StateArmory
	if r := m.advanceAutomaticTick(5); r.action != tickStop || m.Stats.TotalSteps != before {
		t.Fatal("overlay must stop gameplay ticks")
	}
	m.State = StatePlaying
	m.AutoMode = false
	if r := m.advanceAutomaticTick(5); r.action != tickStop || m.Stats.TotalSteps != before {
		t.Fatal("paused game must stop gameplay ticks")
	}
	m.AutoMode = true
	m.ManualMode = true
	if r := m.advanceAutomaticTick(5); r.action != tickContinue || r.delayMS != m.SpeedMs || m.Stats.TotalSteps != before {
		t.Fatal("manual exploration must wait for input")
	}
	m.ManualMode = false
	if r := m.advanceAutomaticTick(5); r.action != tickContinue || m.Stats.TotalSteps != before+1 {
		t.Fatal("active automatic tick must perform one step")
	}
}

func TestEngineMenuAndDefeatCountdown(t *testing.T) {
	m := Model{State: StateMenu, MenuGen: 3, MenuCountdown: 2, SpeedMs: 120}
	if r := m.advanceMenuTick(2); r.action != tickStop || m.MenuCountdown != 2 {
		t.Fatal("stale menu tick must be ignored")
	}
	if r := m.advanceMenuTick(3); r.action != tickMenu || m.MenuCountdown != 1 {
		t.Fatal("menu must schedule its next logical tick")
	}
	if r := m.advanceMenuTick(3); r.action != tickStartGame || r.delayMS != 120 || m.State != StatePlaying {
		t.Fatal("menu expiry must start gameplay")
	}
	m.State, m.RestartCountdown = StateDefeat, 2
	if r := m.advanceDefeatTick(); r.action != tickDefeat || m.RestartCountdown != 1 {
		t.Fatal("defeat must continue countdown")
	}
	if r := m.advanceDefeatTick(); r.action != tickReset {
		t.Fatal("defeat expiry must request reset")
	}
}

func TestEnginePausedStepPolicy(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State, m.AutoMode, m.ManualMode = StatePlaying, false, true
	before := m.Stats.TotalSteps
	if r := m.advancePausedStep(); r.action != tickStop || m.Stats.TotalSteps != before {
		t.Fatal("manual movement must not be automated by paused step")
	}
	m.ManualMode = false
	if r := m.advancePausedStep(); r.action != tickStop || m.Stats.TotalSteps != before+1 {
		t.Fatal("paused automatic step must execute exactly once without scheduling")
	}
	for _, h := range m.Party {
		h.IsDead = true
	}
	if r := m.advancePausedStep(); r.action != tickDefeat || m.State != StateDefeat {
		t.Fatal("paused step must request defeat countdown")
	}
}
