package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func isolateDebugReport(t *testing.T) {
	t.Helper()
	oldReport, oldSum, oldCount := globalDebugReport, atkSum, atkCount
	t.Cleanup(func() {
		globalDebugReport, atkSum, atkCount = oldReport, oldSum, oldCount
	})
	globalDebugReport = DebugReportData{
		ClassDeaths: make(map[string]int),
		DeathCauses: make(map[string]int),
		DeathsByFloor: make(map[int]int),
		GoldSpentBreakdown: make(map[string]int),
		AverageAtk: make(map[string]float64),
	}
	atkSum = make(map[string]float64)
	atkCount = make(map[string]int)
}

func TestTelemetryAggregatesExpeditionsOnce(t *testing.T) {
	isolateDebugReport(t)
	a := Model{Floor: 2, MaxFloor: 9, Gold: 1000, Stats: newStats()}
	b := Model{Floor: 4, MaxFloor: 4, Stats: newStats()}
	a.recordSpend(spendGear, 60)
	a.recordSpend(spendMerchant, 20)
	b.recordSpend(spendGear, 15)
	b.recordSpend(spendRetreat, 5)
	b.recordSpend(spendChurch, 0)
	a.Stats.FleeAttempts, a.Stats.FleeSuccesses = 3, 2
	b.Stats.EmergencyRetreats = 1
	a.Stats.DamageGuarded = 42
	b.Stats.EnrageProcs = 3
	a.Stats.FallenHeroes = []FallenHeroRecord{
		{Class: ClassMage, Floor: 5, Cause: "first language", CauseCode: "dungeon.death.trap"},
		{Class: ClassWarrior, Floor: 5, Cause: "revived", Revived: true},
	}
	b.Stats.FallenHeroes = []FallenHeroRecord{
		{Class: ClassMage, Floor: 4, Cause: "second language", CauseCode: "dungeon.death.trap"},
	}
	if globalDebugReport.TotalGoldSpent != 0 || len(globalDebugReport.GoldSpentBreakdown) != 0 {
		t.Fatal("unfinished expeditions must not mutate the aggregated report")
	}
	a.accumulateDebugReport()
	b.accumulateDebugReport()
	a.accumulateDebugReport()
	r := globalDebugReport
	if r.TotalRuns != 2 || r.MaxFloorReached != 9 || r.TotalGoldSpent != 100 ||
		r.GoldSpentBreakdown[spendGear] != 75 || r.GoldSpentBreakdown[spendMerchant] != 20 ||
		r.GoldSpentBreakdown[spendRetreat] != 5 || r.FleeAttempts != 3 || r.FleeSuccesses != 2 ||
		r.EmergencyRetreats != 1 || r.DamageGuarded != 42 || r.EnrageProcs != 3 {
		t.Fatalf("incorrect expedition aggregation: %+v", r)
	}
	if len(r.DeathCauses) != 1 || r.DeathCauses["dungeon.death.trap"] != 2 ||
		r.ClassDeaths[string(ClassMage)] != 2 || r.ClassDeaths[string(ClassWarrior)] != 0 ||
		r.DeathsByFloor[5] != 1 || r.DeathsByFloor[4] != 1 {
		t.Fatalf("incorrect death aggregation: %+v", r)
	}
}

func TestWriteDebugReport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report.json")
	want := DebugReportData{TotalRuns: 2, MaxFloorReached: 9}
	if err := writeDebugReport(path, want); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got DebugReportData
	if err := json.Unmarshal(raw, &got); err != nil || got.TotalRuns != 2 || got.MaxFloorReached != 9 {
		t.Fatalf("invalid report: %+v, %v", got, err)
	}
	blocked := filepath.Join(dir, "blocked")
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeDebugReport(blocked, want); err == nil {
		t.Fatal("directory destination must return a write error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("temporary files left after write: %v, %v", entries, err)
	}
}

func TestTelemetryDeathCodePreservedInRecord(t *testing.T) {
	m := Model{Floor: 3, Stats: newStats()}
	h := &Hero{Class: ClassMage, CauseOfDeath: "translated trap", DeathCauseCode: "dungeon.death.trap"}
	m.recordFallenHero(h)
	if len(m.Stats.FallenHeroes) != 1 || m.Stats.FallenHeroes[0].CauseCode != h.DeathCauseCode ||
		m.Stats.FallenHeroes[0].Cause != h.CauseOfDeath {
		t.Fatal("death record must retain both stable code and display text")
	}
}
