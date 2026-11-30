package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	dungeonFountainGlyph = '"'
	dungeonTrapGlyph     = '['
	dungeonBarrelGlyph   = ']'
	dungeonLoreGlyph     = '&'
)

// Move the camera anchor only when the party leaves its dead zone.
func cameraAxis(anchor, party, view, size int) (int, int) {
	deadZone := min(max(2, view/6), (view-1)/2)
	anchor = clampInt(anchor, party-deadZone, party+deadZone)
	origin := clampInt(anchor-view/2, 0, max(0, size-view))
	return anchor, origin
}

func (m *Model) updateCamera(viewW, viewH int) (int, int) {
	var x, y int
	m.CameraPos.X, x = cameraAxis(m.CameraPos.X, m.PartyPos.X, viewW, m.MapWidth)
	m.CameraPos.Y, y = cameraAxis(m.CameraPos.Y, m.PartyPos.Y, viewH, m.MapHeight)
	return x, y
}

type dungeonTerrain struct {
	glyph, prefix, suffix string
}

func newDungeonTerrain(glyph, color string) dungeonTerrain {
	rendered := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(glyph)
	// The final glyph occurs after any SGR parameters (which may contain
	// an ASCII floor glyph such as ';').
	start := strings.LastIndex(rendered, glyph)
	return dungeonTerrain{glyph: glyph, prefix: rendered[:start], suffix: rendered[start+len(glyph):]}
}

// Rendering-only palette. The biome table is also used by the engine;
// do not edit its values for a presentation change. Muted dense walls and
// light sparse floor marks have different silhouettes even without color.
type dungeonTerrainPalette struct {
	wall, floor string
}

func terrainPalette(b BiomeConfig) dungeonTerrainPalette {
	switch b.Name {
	case BiomeCatacombs:
		return dungeonTerrainPalette{"244", "250"}
	case BiomeGrotto:
		return dungeonTerrainPalette{"66", "116"}
	case BiomeInferno:
		return dungeonTerrainPalette{"131", "180"}
	case BiomeCrystal:
		return dungeonTerrainPalette{"103", "182"}
	case BiomeDeadwood:
		return dungeonTerrainPalette{"65", "150"}
	case BiomeFungal:
		return dungeonTerrainPalette{"101", "186"}
	case BiomeArchives:
		return dungeonTerrainPalette{"137", "223"}
	case BiomeMines:
		return dungeonTerrainPalette{"242", "249"}
	case BiomeSanctuary:
		return dungeonTerrainPalette{"95", "217"}
	case BiomeAstral:
		return dungeonTerrainPalette{"67", "153"}
	case BiomeAbyss:
		return dungeonTerrainPalette{"96", "181"}
	default:
		return dungeonTerrainPalette{b.WallColor,b.FloorColor}
	}
}

// Lift dark enemy colors for the map while retaining their hue and the
// original battle and bestiary palettes.
var dungeonEnemyColors = map[string]string{
	"29": "79", "31": "81", "35": "85", "65": "114", "69": "117",
	"89": "176", "93": "141", "94": "179", "102": "145", "106": "148",
	"125": "205", "130": "215", "135": "177", "137": "180", "161": "204",
	"238": "247", "243": "249",
}

func (m Model) renderMap(viewW, viewH int) string {
	if viewW <= 0 || viewH <= 0 {
		return ""
	}
	if m.InTown && m.Town != nil && m.TownWalking {
		return m.renderTownNavigationMap(viewW, viewH)
	}
	if m.InTown {
		return m.renderTownHub(viewW, viewH)
	}

	return m.renderDungeonMap(viewW,viewH,1)
}

func (m Model) renderDungeonMap(viewW,viewH,scale int) string {
	biome := getBiome(m.Floor)
	palette := terrainPalette(biome)
	wall := newDungeonTerrain(string(m.dungeonWallSymbol()), palette.wall)
	floor := newDungeonTerrain(string(m.dungeonFloorSymbol(biome)), palette.floor)
	styles := m.themeStyles()
	// Terrain and monsters retain biome-specific colors; only shared object
	// roles use the selected theme. Render fixed glyphs once per frame.
	partyGlyph := styles.Party.Render("@")
	// Objects retain one readable marker per world cell; only terrain
	// is repeated. Fog stays transparent at both scales.
	writeObject := func(sb *strings.Builder, glyph string) {
		if scale==1 {sb.WriteString(glyph)} else {sb.WriteString(padRightTruncate(glyph,scale))}
	}
	objects := map[Tile]string{
		TileChest:        styles.Gold.Render("$"),
		TileRelic:        styles.RelicTile.Render("*"),
		TileAltar:        styles.Altar.Render("_"),
		TileFountain:     styles.Fount.Render(string(dungeonFountainGlyph)),
		TileTrappedChest: styles.TrappedChest.Render(string(dungeonTrapGlyph)),
		TileBarrel:       styles.Barrel.Render(string(dungeonBarrelGlyph)),
		TileLore:         styles.Lore.Render(string(dungeonLoreGlyph)),
		TileEvent:        styles.EventTile.Render("?"),
		TileStairs:       styles.Passage.Render(">"),
		TileExit:         styles.Passage.Render("<"),
	}

	startX, startY := m.updateCamera(viewW, viewH)

	out := make([]string, viewH)
	for y := 0; y < viewH; y++ {
		mapY := startY + y
		var sb strings.Builder
		sb.Grow(viewW*scale)
		var terrain *dungeonTerrain
		writeTerrain := func(next *dungeonTerrain) {
			if terrain != next {
				if terrain != nil {
					sb.WriteString(terrain.suffix)
				}
				terrain = next
				if terrain != nil {
					sb.WriteString(terrain.prefix)
				}
			}
			if terrain != nil {
				for i:=0;i<scale;i++ {sb.WriteString(terrain.glyph)}
			}
		}
		for x := 0; x < viewW; x++ {
			mapX := startX + x
			if mapX >= m.MapWidth || mapY >= m.MapHeight {
				writeTerrain(nil)
				for i:=0;i<scale;i++ {sb.WriteByte(' ')}
				continue
			}
			if mapX == m.PartyPos.X && mapY == m.PartyPos.Y {
				writeTerrain(nil)
				writeObject(&sb,partyGlyph)
				continue
			}
			if !m.Explored[mapY][mapX] {
				writeTerrain(nil)
				for i:=0;i<scale;i++ {sb.WriteByte(' ')}
				continue
			}
			pos := Point{mapX, mapY}
			if pack, exists := m.Packs[pos]; exists {
				first := pack.GetFirstLiving()
				if first != nil {
					writeTerrain(nil)
					color := first.Color
					if brighter, ok := dungeonEnemyColors[color]; ok {
						color = brighter
					}
					packStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true)
					if pack.Chasing {
						packStyle = packStyle.Reverse(true) // стая заметила отряд и преследует его
					}
					writeObject(&sb,packStyle.Render(string(m.dungeonMonsterSymbol(first.Glyph))))
				} else {
					writeTerrain(&floor)
				}
				continue
			}
			switch m.Grid[mapY][mapX] {
			case TileWall:
				writeTerrain(&wall)
			case TileFloor:
				writeTerrain(&floor)
			default:
				writeTerrain(nil)
				tile := m.Grid[mapY][mapX]
				if glyph, ok := objects[tile]; ok {
					writeObject(&sb,glyph)
				} else {
					writeObject(&sb,string(rune(tile)))
				}
			}
		}
		writeTerrain(nil)
		out[y] = sb.String()
	}
	return strings.Join(out, "\n")
}
