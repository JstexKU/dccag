package main

import (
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
	// Explicit visual expectations: wall/floor palettes are presentation-only.
	// Keep this independent of terrainPalette so accidental palette changes
	// remain detectable along with object positions and fog.
	palettes := [biomeCount][2]string{
		{"244", "250"}, {"66", "116"}, {"131", "180"},
		{"103", "182"}, {"65", "150"}, {"101", "186"},
		{"137", "223"}, {"242", "249"}, {"95", "217"},
		{"67", "153"}, {"96", "181"},
	}
	for floor := 1; floor <= biomeCount; floor++ {
		m.Floor = floor
		colors := palettes[floor-1]
		want := `@▒$*_"[]&?><  !··`
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			frame := m.renderMap(len(grid), 1)
			if got := stripANSI(frame); got != want {
				t.Fatalf("floor %d theme %s: got %q want %q", floor, theme, got, want)
			}
			// Expected terrain/monster styles are independent of the theme.
			wall := lipgloss.NewStyle().Foreground(lipgloss.Color(colors[0])).Render("▒")
			ground := lipgloss.NewStyle().Foreground(lipgloss.Color(colors[1])).Render("··")
			pack := lipgloss.NewStyle().Foreground(lipgloss.Color("118")).Bold(true).Reverse(true).Render("!")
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


// Light-background terrain is a presentation override shared by the map
// and its legend. Dense walls and sparse floor marks stay unchanged.
func TestLightDungeonTerrainContrast(t *testing.T) {
	for floor := 1; floor <= biomeCount; floor++ {
		b := getBiome(floor)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m := Model{TerminalState: TerminalState{Theme: theme}}
			if got := m.dungeonPalette(b); got != terrainPalette(b) {
				t.Fatalf("floor %d: dark terrain changed", floor)
			}
			m.LightBackground = true
			p := m.dungeonPalette(b)
			for _, background := range []string{"#F5F3EA", "#FFFFFF"} {
				if got := referenceContrast(t, p.wall, background); got < 4.5 {
					t.Errorf("floor %d wall against %s: %.2f", floor, background, got)
				}
				if got := referenceContrast(t, p.floor, background); got < 4.0 {
					t.Errorf("floor %d floor against %s: %.2f", floor, background, got)
				}
			}
			m.Floor = floor
			m.MapWidth, m.MapHeight = 5, 1
			m.Grid = [][]Tile{{TileFloor, TileWall, TileFloor, TileWall, TileFloor}}
			m.Explored = [][]bool{{true, true, true, false, false}}
			m.PartyPos = Point{0, 0}
			for _, scale := range []int{1, 2} {
				m.LightBackground = false
				dark := m.renderDungeonMap(5, 1, scale)
				m.LightBackground = true
				light := m.renderDungeonMap(5, 1, scale)
				if stripANSI(dark) != stripANSI(light) || lipgloss.Width(light) != 5*scale {
					t.Fatalf("floor %d scale %d: changed glyphs or geometry", floor, scale)
				}
			}
		}
	}
}


func TestLightDungeonEnemyInk(t *testing.T) {
	m := Model{}
	colors := []string{"196", "89", "245", "unknown"}
	for _, b := range biomeTable {
		colors = append(colors, b.MiniBoss.Color)
		for _, mob := range b.Mobs {
			colors = append(colors, mob.Color)
		}
	}
	for _, color := range colors {
		m.LightBackground = false
		want := color
		if lifted, ok := dungeonEnemyColors[color]; ok {
			want = lifted
		}
		if m.dungeonEnemyInk(color) != want {
			t.Fatalf("dark enemy ink changed for %s", color)
		}
		m.LightBackground = true
		ink := m.dungeonEnemyInk(color)
		if color != "unknown" && ink == "#50555A" {
			t.Errorf("missing explicit ink for %s", color)
		}
		for _, bg := range []string{"#F5F3EA", "#FFFFFF"} {
			if got := referenceContrast(t, ink, bg); got < 4.5 {
				t.Errorf("enemy %s against %s: %.2f", color, bg, got)
			}
		}
	}
}


func TestDungeonThreatMarkersWithoutColor(t *testing.T) {
	for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
		m := Model{TerminalState: TerminalState{Symbols: symbols}}
		for _, tc := range []struct {
			boss, mini, chasing bool
			one, two string
		}{
			{false,false,false,"g","g"},
			{false,false,true,"!","g!"},
			{false,true,false,"B","B"},
			{false,true,true,"H","B!"},
			{true,false,false,"Q","Q"},
			{true,false,true,"Z","Q!"},
		} {
			mob := &Monster{Glyph:'g', Color:"118", HP:10}
			pack := &MonsterPack{Members:[]*Monster{mob},IsBoss:tc.boss,IsMiniBoss:tc.mini,Chasing:tc.chasing}
			m.Floor=5
			m.MapWidth,m.MapHeight=4,1
			m.Grid=[][]Tile{{TileFloor,TileFloor,TileFloor,TileFloor}}
			m.Explored=[][]bool{{true,true,false,true}}
			m.PartyPos=Point{0,0}
			m.Packs=map[Point]*MonsterPack{{1,0}:pack,{2,0}:pack}
			for _, scale := range []int{1,2} {
				want:=tc.one
				if scale==2 {want=tc.two}
				frame:=stripANSI(m.renderDungeonMap(4,1,scale))
				marker:=[]rune(frame)[scale:2*scale]
				if string(marker)!=padRight(want,scale) || lipgloss.Width(frame)!=4*scale || string([]rune(frame)[2*scale:3*scale])!=padRight("",scale) {
					t.Fatalf("%s scale %d: unexpected marker or fog in %q",symbols,scale,frame)
				}
				if pack.Chasing!=tc.chasing || pack.IsBoss!=tc.boss || pack.IsMiniBoss!=tc.mini || mob.Glyph!='g' {t.Fatal("render mutated pack")}
			}
		}
	}
	for _, b:=range biomeTable {
		for _, mob:=range b.Mobs {
			if mob.Glyph=='B'||mob.Glyph=='Q'||mob.Glyph=='H'||mob.Glyph=='Z'||mob.Glyph=='!' {t.Fatal("reserved marker collides with ordinary monster")}
		}
		mat:=biomeMaterial(b.Name)
		if mat.floor=='!'||mat.asciiFloor=='!' {t.Fatal("pursuit marker collides with terrain")}
	}
}
