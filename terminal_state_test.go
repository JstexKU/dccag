package main

import (
	"reflect"
	"testing"
)

func TestTerminalStateDefaults(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	if m.TermWidth != 120 || m.TermHeight != 36 || m.CameraPos != m.PartyPos {
		t.Fatal("initial presentation state must preserve the default viewport and camera")
	}
	if m.StatsScroll != 0 || m.LogScroll != 0 || m.CodexTab != 0 {
		t.Fatal("initial presentation state must start with default navigation")
	}
}

func TestExpeditionResetSeparatesViewportState(t *testing.T) {
	useTempSave(t)
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State = StateDefeat
	m.TermWidth, m.TermHeight = 91, 27
	m.StatsScroll, m.LogScroll, m.CodexTab = 7, 8, 3
	m.CharIndex, m.TacticsSel = 1, 2
	m.MenuConfirmRemove = true
	m.LibraryState.Cursor = 4
	m.ManualMode = true
	m.TickGen, m.MenuGen = 11, 5

	fresh, cmd := resetGameStatic(m)
	want := TerminalState{TermWidth: 91, TermHeight: 27, CameraPos: fresh.PartyPos}
	if !reflect.DeepEqual(fresh.TerminalState, want) {
		t.Fatalf("unexpected presentation after restart: %+v", fresh.TerminalState)
	}
	if cmd == nil || fresh.State != StateMenu || !fresh.ManualMode ||
		fresh.TickGen != 12 || fresh.MenuGen != 6 ||
		fresh.random != m.random {
		t.Fatal("restart must retain gameplay settings, RNG and timer invalidation")
	}
	if m.StatsScroll != 7 || m.LogScroll != 8 || !m.MenuConfirmRemove {
		t.Fatal("reset must not overwrite the previous presentation state")
	}
}

func TestTerminalStateValueCopy(t *testing.T) {
	m := Model{TerminalState: newTerminalState()}
	copy := m
	copy.TermWidth = 80
	copy.LogScroll = 3
	if m.TermWidth != 120 || m.LogScroll != 0 {
		t.Fatal("presentation scalar fields must retain model value-copy semantics")
	}
}
