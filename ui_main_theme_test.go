package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestDungeonThemePreservesBiomeAndFog(t *testing.T) {
	// All shared objects, two hidden cells, a living pack, a dead pack,
	// the party and a visible floor tile. No procedural generation needed.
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
	for floor := 1; floor <= biomeCount; floor++ {
		m.Floor = floor
		biome := getBiome(floor)
		want := `@#$*_"[]&?><  g` + strings.Repeat(string(biome.FloorRune), 2)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			frame := m.renderMap(len(grid), 1)
			if got := stripANSI(frame); got != want {
				t.Fatalf("floor %d theme %s: got %q want %q", floor, theme, got, want)
			}
			// Expected terrain/monster styles are independent of the theme.
			wall := lipgloss.NewStyle().Foreground(lipgloss.Color(biome.WallColor)).Render("#")
			ground := lipgloss.NewStyle().Foreground(lipgloss.Color(biome.FloorColor)).Render(strings.Repeat(string(biome.FloorRune), 2))
			pack := lipgloss.NewStyle().Foreground(lipgloss.Color("118")).Bold(true).Reverse(true).Render("g")
			s := m.themeStyles()
			expected := s.Party.Render("@") + wall + s.Gold.Render("$") + s.RelicTile.Render("*") +
				s.Altar.Render("_") + s.Fount.Render(string(dungeonFountainGlyph)) + s.TrappedChest.Render(string(dungeonTrapGlyph)) +
				s.Barrel.Render(string(dungeonBarrelGlyph)) + s.Lore.Render(string(dungeonLoreGlyph)) + s.EventTile.Render("?") +
				s.Passage.Render(">") + s.Passage.Render("<") + "  " + pack + ground
			if frame != expected {
				t.Fatalf("floor %d theme %s: glyph styling changed", floor, theme)
			}
			if explored[0] || explored[12] || explored[13] || !living.Chasing || !dead.Members[0].IsDead {
				t.Fatal("render mutated exploration or monster state")
			}
		}
	}
}

func TestMainScreenThemeRoles(t *testing.T) {
	for _, tc := range []struct {
		id ThemeID
		p  ThemePalette
	}{{ThemeClassic, classicPalette()}, {ThemeDarkFantasy, darkFantasyPalette()}} {
		m := Model{TerminalState: TerminalState{Theme: tc.id}}
		s := m.themeStyles()
		if s.Lore.GetForeground() != tc.p.Lore || s.Passage.GetForeground() != tc.p.Passage ||
			s.PaneBorder != tc.p.PaneBorder || s.LogBorder != tc.p.LogBorder {
			t.Errorf("%s: incorrect main-screen color roles", tc.id)
		}
		entry := logEntry{Tone: logDanger, Raw: "Длинная запись журнала"}
		want := shortenItemName(entry.Raw, 10)
		if got := renderShortLogEntry(entry, 10, s); got != s.Danger.Render(want) || stripANSI(got) != want {
			t.Errorf("%s: journal truncation lost text or style", tc.id)
		}
	}
}
