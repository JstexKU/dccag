package main

import (
	"reflect"
	"testing"
)

func assertSameStartup(t *testing.T, got, want Model) {
	t.Helper()
	if !reflect.DeepEqual(got.Party, want.Party) ||
		!reflect.DeepEqual(got.Grid, want.Grid) ||
		!reflect.DeepEqual(got.Packs, want.Packs) ||
		!reflect.DeepEqual(got.Town, want.Town) ||
		!reflect.DeepEqual(got.Relic, want.Relic) ||
		!reflect.DeepEqual(got.CurrentQuest, want.CurrentQuest) ||
		!reflect.DeepEqual(got.Legacy, want.Legacy) ||
		got.PartyPos != want.PartyPos || got.Gold != want.Gold ||
		got.Tactics != want.Tactics || got.Lang != want.Lang ||
		!reflect.DeepEqual(got.Logs, want.Logs) ||
		!reflect.DeepEqual(got.Blueprint, want.Blueprint) ||
		!reflect.DeepEqual(got.Companions, want.Companions) {
		t.Fatal("same seed and profile must produce identical initial gameplay state")
	}
}

func TestSavedStartupConsumesOnlyOneGeneration(t *testing.T) {
	useTempSave(t)
	hero := HeroBlueprint{Name: "Leader", Race: RaceElf, Class: ClassMage}
	companion := HeroBlueprint{Name: "Companion", Race: RaceHuman, Class: ClassWarrior}
	tactics := DefaultTactics()
	tactics.SkipTraps = true
	sd := SaveData{
		Lang: LangEN, Legacy: TownLegacy{TreasuryGold: 123, SmithyLevel: 2},
		Tactics: tactics, Hero: &hero, Companions: []HeroBlueprint{companion},
	}
	if err := writeSave(sd); err != nil {
		t.Fatal(err)
	}
	loaded, ok := loadSave()
	if !ok || loaded.Hero == nil || len(loaded.Companions) != 1 {
		t.Fatal("test profile must load with leader and companion")
	}

	const seed = 314159
	seedRNG(seed)
	want := initialModelWith(loaded.Legacy, loaded.Hero, loaded.Companions...)
	want.Lang, want.Tactics = loaded.Lang, loaded.Tactics
	want.relocalizeStart()
	wantNext := rng.Int63()

	seedRNG(seed)
	got := initialModelFromSave()
	gotNext := rng.Int63()

	assertSameStartup(t, got, want)
	if gotNext != wantNext {
		t.Fatal("startup consumed extra random numbers")
	}

	seedRNG(seed)
	again := initialModelFromSave()
	assertSameStartup(t, again, got)
	if rng.Int63() != gotNext {
		t.Fatal("saved startup random stream is not reproducible")
	}
}

func TestStartupWithoutSaveMatchesFreshGeneration(t *testing.T) {
	useTempSave(t)
	const seed = 271828
	seedRNG(seed)
	want := initialModel()
	wantNext := rng.Int63()

	seedRNG(seed)
	got := initialModelFromSave()
	assertSameStartup(t, got, want)
	if rng.Int63() != wantNext {
		t.Fatal("missing save changed the random stream")
	}

	if err := writeSave(SaveData{Lang: LangEN, Legacy: TownLegacy{TreasuryGold: 999}, Tactics: DefaultTactics()}); err != nil {
		t.Fatal(err)
	}
	saveEnabled = false
	seedRNG(seed)
	got = initialModelFromSave()
	assertSameStartup(t, got, want)
	if rng.Int63() != wantNext {
		t.Fatal("disabled save changed the random stream")
	}
}
