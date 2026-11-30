package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestFinalReferenceFrameMatrix(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.Legacy.UnlockedLore = NewUnlockedLoreStore()
	m.Legacy.UnlockedLore.Unlock(m.libraryVolumes()[0].ID)
	sizes := [][2]int{{40, 24}, {60, 30}, {80, 24}, {100, 35}, {120, 40}, {160, 50}, {240, 65}, {60, 80}, {39, 23}, {89, 24}, {90, 24}, {105, 35}, {106, 35}, {240, 100}}
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	count := 0
	for _, color := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(color)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			for _, lang := range SupportedLanguages {
				for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
					for _, size := range sizes {
						for _, screen := range []string{"hero", "armory", "creator", "library", "reading", "bestiary", "tactics", "gate", "current", "defeat"} {
							f := m
							f.TermWidth, f.TermHeight, f.Theme, f.Lang, f.Symbols = size[0], size[1], theme, lang, symbols
							switch screen {
							case "hero":
								f.State = StateCharacter
							case "armory":
								f.State = StateArmory
							case "creator":
								f.openCreator()
							case "library", "reading":
								f.State, f.LibraryState.ViewingDetails = StateLibrary, screen == "reading"
							case "bestiary":
								f.State, f.CodexTab = StateInfoBook, 2
							case "tactics":
								f.State = StateTactics
							case "gate":
								f.InTown, f.TownVisit, f.ManualMode = true, true, true
								f.TownPhase, f.GateState.Mode = TownPhaseDepart, gateModeFloors
								f.GateState.Floors = []GateFloorInfo{{Floor: 8, Biome: getBiome(8).Name, RecLevel: 9}}
							case "current":
								f.State = StateStatsManual
							case "defeat":
								f.State, f.RestartCountdown = StateDefeat, 10
							}
							before := fingerprint(f)
							frame := f.View()
							rows := strings.Split(frame, "\n")
							if strings.Contains(frame, "%!") || len(rows) > size[1] ||
								(size[0] >= minFrameWidth && len(rows) != size[1]) || fingerprint(f) != before {
								t.Fatalf("%s %v %s %s %v: invalid frame", screen, size, lang, theme, color)
							}
							for _, row := range rows {
								if terminalCellWidth(row) > size[0] {
									t.Fatalf("%s %v %s %s %v: row exceeds width: %q", screen, size, lang, theme, color, row)
								}
							}
							count++
						}
					}
				}
			}
		}
	}
	t.Logf("%d View frames", count)
}

func TestFinalGatePickerConfirmationMatchesVisibleChoice(t *testing.T) {
	for _, key := range []string{"enter", " "} {
		t.Run(fmt.Sprintf("%q", key), func(t *testing.T) {
			m := transactionFixture(t, TownPhaseDepart)
			m.MaxFloor, m.GateState.Mode = 20, gateModeFloors
			for floor := 1; floor < 20; floor++ {
				m.GateState.Floors = append(m.GateState.Floors, GateFloorInfo{Floor: floor, Biome: getBiome(floor).Name, RecLevel: recommendedLevel(floor)})
			}
			m.GateState.FloorCursor = len(m.GateState.Floors) - 1
			resizeTransaction(m, 39, 23)
			press(m, key)
			if !m.InTown {
				t.Fatal("hidden choice triggered a transition")
			}
			resizeTransaction(m, 40, 24)
			view := stripANSI(m.View())
			if !strings.Contains(view, "▶ 19") || !strings.Contains(view, "[Enter]") || m.blockHiddenTownTransaction(key) {
				t.Fatalf("floor 19 is not visibly available:\n%s", view)
			}
			press(m, key)
			if m.InTown || m.Floor != 19 || !m.Training {
				t.Fatal("confirmation did not use the visible floor")
			}
		})
	}
}

func TestFinalBestiaryKeepsHeadingAcrossResize(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.State, m.CodexTab, m.Lang = StateInfoBook, 2, LangBE
	for range 6 {
		press(&m, "right")
	}
	want := stripANSI(m.codexBodyRows()[m.StatsScroll])
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	if got := stripANSI(m.codexBodyRows()[m.StatsScroll]); got != want {
		t.Fatalf("resizing moved from %q to %q", want, got)
	}
}

func TestFinalMaterialLegendAndCompactResources(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for floor := 1; floor <= biomeCount; floor++ {
			m.Floor = floor
			b := getBiome(floor)
			material := biomeMaterial(b.Name)
			for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
				m.Symbols = symbols
				expected := T(lang, "map.legend.materials", T(lang, "biome."+string(b.Name)),
					string(m.symbolRune(material.wall, '%')), string(m.symbolRune(material.floor, material.asciiFloor)))
				if !strings.Contains(stripANSI(m.renderCodexTabWorld()), expected) {
					t.Fatalf("floor %d, %s/%s: missing material legend", floor, lang, symbols)
				}
			}
		}
	}
	m.Lang = LangEN
	m.Bag = make([]EquipItem, m.currentBagCapacity())
	body := stripANSI(m.renderCompactRoster(40, compactRosterHeight(len(m.Party))))
	if !strings.Contains(body, "[H] Details") || !strings.Contains(body, fmt.Sprintf("%s %d/%d", T(m.Lang, "ui.bag"), len(m.Bag), m.currentBagCapacity())) {
		t.Fatalf("compact bag or H label missing: %q", body)
	}
}
