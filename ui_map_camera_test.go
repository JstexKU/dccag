package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDungeonCameraFollowsUpdatesAndKeepsItsDeadZone(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State, m.ManualMode, m.AutoMode = StatePlaying, true, false
	m.PartyPos = Point{m.MapWidth / 2, m.MapHeight / 2}
	m.CameraPos = m.PartyPos
	m.Packs = nil
	for y, row := range m.Grid {
		for x := range row {
			m.Grid[y][x] = TileFloor
		}
	}

	next, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: 24})
	m = next.(Model)
	initial := m.CameraPos
	budget := m.planPlayingFrame(m.TermWidth, m.TermHeight).Budget
	width, height := budget.MapColumns-2, budget.MapRows-2
	deadZone := max(2, width/6)

	for range deadZone {
		press(&m, "right")
		if m.CameraPos != initial {
			t.Fatalf("camera moved inside dead zone: %+v", m.CameraPos)
		}
	}
	press(&m, "right")
	moved := m.CameraPos
	if moved != (Point{initial.X + 1, initial.Y}) {
		t.Fatalf("camera did not persist its new anchor: %+v", moved)
	}
	press(&m, "left")
	if m.CameraPos != moved {
		t.Fatal("reversing one step pulled the camera back")
	}
	frame := m.renderMap(width, height)
	if !strings.Contains(stripANSI(frame), "@") || frame != m.renderMap(width, height) || m.CameraPos != moved {
		t.Fatal("rendering hid the party or changed camera state")
	}

	for range 2*deadZone - 1 {
		press(&m, "left")
		if m.CameraPos != moved {
			t.Fatal("camera moved before reaching the opposite edge of the dead zone")
		}
	}
	press(&m, "left")
	if m.CameraPos != initial {
		t.Fatalf("camera did not follow across the opposite edge: %+v", m.CameraPos)
	}

	for _, size := range [][2]int{{120, 40}, {39, 23}, {40, 24}, {60, 80}} {
		before := fingerprint(m)
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(Model)
		if fingerprint(m) != before {
			t.Fatal("resize changed the expedition")
		}
		if size[0] >= minFrameWidth && !strings.Contains(stripANSI(m.View()), "@") {
			t.Fatalf("%v: party disappeared during resize", size)
		}
	}
}

func TestCameraAxisKeepsPartyInBounds(t *testing.T) {
	const world = 63
	for _, viewport := range []int{1, 2, 3, 4, 5, 38, world, world + 10} {
		for _, anchor := range []int{0, world / 2, world - 1} {
			for party := range world {
				_, origin := cameraAxis(anchor, party, viewport, world)
				if origin < 0 || origin > max(0, world-viewport) || party < origin || party >= origin+viewport {
					t.Fatalf("view=%d anchor=%d party=%d origin=%d", viewport, anchor, party, origin)
				}
			}
		}
	}
}

func TestDungeonLegendUsesCurrentBiomeAndSymbolProfile(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State, m.TermWidth, m.TermHeight = StateInfoBook, 120, 40
	m.Floor = 6 // Fungal Swamps: the floor previously shared the lore glyph.
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
			m.Symbols = symbols
			frame := stripANSI(m.View())
			floor := string(m.dungeonFloorSymbol(getBiome(m.Floor)))
			for _, text := range []string{
				T(lang, "map.legend.title"),
				m.applySymbolProfile(T(lang, "map.legend.terrain", "@", string(m.dungeonWallSymbol()), floor, "<", ">")),
				string(dungeonLoreGlyph),
			} {
				if !strings.Contains(frame, text) {
					t.Fatalf("%s/%s: legend missing %q", lang, symbols, text)
				}
			}
		}
	}
}
