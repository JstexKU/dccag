package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var globalDebugReport = DebugReportData{
	ClassDeaths:        make(map[string]int),
	DeathCauses:        make(map[string]int),
	DeathsByFloor:      make(map[int]int),
	GoldSpentBreakdown: make(map[string]int),
	AverageAtk:         make(map[string]float64),
}

type DebugReportData struct {
	TotalRuns          int                `json:"total_runs"`
	MaxFloorReached    int                `json:"max_floor_reached"`
	TotalGoldSpent     int                `json:"total_gold_spent"`
	GoldSpentBreakdown map[string]int     `json:"gold_spent_breakdown"`
	ClassDeaths        map[string]int     `json:"class_deaths"`
	DeathCauses        map[string]int     `json:"death_causes"`
	DeathsByFloor      map[int]int        `json:"deaths_by_floor"`
	FleeAttempts       int                `json:"flee_attempts"`
	FleeSuccesses      int                `json:"flee_successes"`
	EmergencyRetreats int `json:"emergency_retreats"`
	DamageGuarded      int                `json:"damage_guarded_by_tanks"`
	EnrageProcs        int                `json:"enrage_triggered_count"`
	AverageAtk         map[string]float64 `json:"average_atk"`
}

// Накопители для честного среднего значения атаки по классам за все забеги.
var (
	atkSum   = map[string]float64{}
	atkCount = map[string]int{}
)

func (m *Model) accumulateDebugReport() {
	// Защита от двойного учёта рана.
	if m.RunCounted {
		return
	}
	m.RunCounted = true

	globalDebugReport.TotalRuns++
	globalDebugReport.MaxFloorReached = max(globalDebugReport.MaxFloorReached, max(m.MaxFloor, m.Floor))

	for category, amount := range m.Stats.GoldSpentBreakdown {
		globalDebugReport.GoldSpentBreakdown[category] += amount
		globalDebugReport.TotalGoldSpent += amount
	}
	globalDebugReport.FleeAttempts += m.Stats.FleeAttempts
	globalDebugReport.FleeSuccesses += m.Stats.FleeSuccesses
	globalDebugReport.EmergencyRetreats += m.Stats.EmergencyRetreats
	globalDebugReport.DamageGuarded += m.Stats.DamageGuarded
	globalDebugReport.EnrageProcs += m.Stats.EnrageProcs

	for _, fallen := range m.Stats.FallenHeroes {
		if fallen.Revived {
			continue
		}
		cause := fallen.CauseCode
		if cause == "" {
			cause = "unknown"
		}
		globalDebugReport.DeathCauses[cause]++
		globalDebugReport.ClassDeaths[string(fallen.Class)]++
		globalDebugReport.DeathsByFloor[fallen.Floor]++
	}

	for _, h := range m.Party {
		if !h.IsDead {
			c := string(h.Class)
			atkSum[c] += float64(h.TotalAtk())
			atkCount[c]++
			globalDebugReport.AverageAtk[c] = atkSum[c] / float64(atkCount[c])
		}
	}
}

func saveDebugReportToFile() {
	if !*debugReportFlag {
		return
	}
	const path = "dccag_report.json"
	if err := writeDebugReport(path, globalDebugReport); err != nil {
		fmt.Fprintf(os.Stderr, "[DEBUG] Cannot save telemetry report: %v\n", err)
		return
	}
	fmt.Println("\n[DEBUG] Telemetry report saved to: " + path)
}

func writeDebugReport(path string, report DebugReportData) error {
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return replaceSaveFile(path, raw)
}

// recordSpend records gross gold outflow for this expedition.
func (m *Model) recordSpend(category string, amount int) {
	if amount <= 0 {
		return
	}
	if m.Stats.GoldSpentBreakdown == nil {
		m.Stats.GoldSpentBreakdown = make(map[string]int)
	}
	m.Stats.GoldSpentBreakdown[category] += amount
}

// Категории трат золота в отчёте телеметрии. Значения — стабильные идентификаторы,
// не зависящие от языка; читаемые названия лежат в словарях под теми же ключами.
const (
	spendGear       = "spend.gear"
	spendMagistrate = "spend.magistrate"
	spendChurch     = "spend.church"
	spendTavernInn  = "spend.tavern_inn"
	spendTavernBarn = "spend.tavern_barn"
	spendRecruit    = "spend.recruit"
	spendForge      = "spend.forge"
	spendTannery    = "spend.tannery"
	spendBags       = "spend.bags"
	spendAlchemy    = "spend.alchemy"
	spendRetreat = "spend.retreat_penalty"
	spendMerchant = "spend.event_merchant"
)
