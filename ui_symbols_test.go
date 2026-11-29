package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestSymbolProfileSelectionAndRestart(t *testing.T) {
	for _, want := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
		got, err := parseSymbolProfile(string(want))
		if err != nil || got != want {
			t.Fatalf("parse %q: %q %v", want, got, err)
		}
		m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
		before := fingerprint(m)
		m.Symbols = got
		if m.TerminalState.terminalStateForRestart(Point{}).Symbols != want || fingerprint(m) != before {
			t.Fatal("profile changed game state or was lost on restart")
		}
	}
	if _, err := parseSymbolProfile("invalid"); err == nil {
		t.Fatal("invalid profile accepted")
	}
	if SymbolProfile("").normalized() != SymbolUnicode {
		t.Fatal("zero value must preserve Unicode")
	}
}

func TestASCIIDungeonSymbolsAndFog(t *testing.T) {
	grid := []Tile{TileFloor, TileWall, TileChest, TileRelic, TileAltar,
		TileFountain, TileTrappedChest, TileBarrel, TileLore, TileEvent,
		TileStairs, TileExit, TileChest, TileFloor, TileFloor, TileFloor, TileFloor}
	explored := make([]bool, len(grid))
	for i := range explored {
		explored[i] = true
	}
	explored[0], explored[12], explored[13] = false, false, false
	living := &MonsterPack{Members: []*Monster{{Glyph: 'g', Color: "118", HP: 10}}, Chasing: true}
	dead := &MonsterPack{Members: []*Monster{{Glyph: 'd', Color: "196", IsDead: true}}}
	m := Model{
		MapWidth: len(grid), MapHeight: 1, Grid: [][]Tile{grid},
		Explored: [][]bool{explored}, PartyPos: Point{0, 0},
		Packs: map[Point]*MonsterPack{{13, 0}: living, {14, 0}: living, {15, 0}: dead},
	}
	m.Symbols = SymbolASCII
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	floors := []rune{'.', '-', '^', ':', ';', '%', '=', ',', '+', 96, '!'}
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for floor := 1; floor <= biomeCount; floor++ {
			m.Floor = floor
			biome := getBiome(floor)
			for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
				m.Theme = theme
				want := `@#$*_"[]&?><  g` + strings.Repeat(string(floors[floor-1]), 2)
				frame := m.renderMap(len(grid), 1)
				if stripANSI(frame) != want || terminalCellWidth(frame) != len(grid) {
					t.Errorf("%v/%s floor %d: %q want %q", profile, theme, floor, frame, want)
				}
				ground := lipgloss.NewStyle().Foreground(lipgloss.Color(biome.FloorColor)).Render(strings.Repeat(string(floors[floor-1]), 2))
				if !strings.HasSuffix(frame, ground) {
					t.Error("floor color or dead-pack rendering changed")
				}
				assertThemeSGR(t, "ascii map", frame, profile)
			}
		}
	}
	if explored[0] || explored[12] || explored[13] || !living.Chasing || !dead.Members[0].IsDead {
		t.Fatal("render modified fog or monsters")
	}
}

func TestASCIITownMapPreservesSignsAndGeometry(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.InTown, m.TownWalking = true, true
	m.TownPos = m.Town.Buildings[m.Town.Gate].Front
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, manual := range []bool{false, true} {
				m.ManualMode = manual
				before := fingerprint(m)
				m.Symbols = SymbolUnicode
				a := m.renderTownMap(110, 50)
				m.Symbols = SymbolASCII
				b := m.renderTownMap(110, 50)
				if lipgloss.Width(a) != lipgloss.Width(b) || lipgloss.Height(a) != lipgloss.Height(b) || !strings.Contains(stripANSI(b), "@") {
					t.Errorf("%s/%s: town geometry changed", lang, theme)
				}
				want := strings.Map(m.townDisplaySymbol, stripANSI(a))
				if stripANSI(b) != want {
					t.Errorf("%s/%s: town map did not preserve signs and tile positions", lang, theme)
				}
				if strings.ContainsAny(stripANSI(b), "▄█▀║│═─╚╝╔╗┼◘▓▒░·▲▼≈♣…") {
					t.Error("unmapped town graphics")
				}
				if fingerprint(m) != before {
					t.Fatal("render modified expedition")
				}
			}
		}
	}
}
