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

// Light terminal backgrounds need darker material inks. Keep biome hues,
// dense wall and sparse floor glyphs, and the historical dark palette.
func (m Model) dungeonPalette(b BiomeConfig) dungeonTerrainPalette {
	if !m.LightBackground {
		return terrainPalette(b)
	}
	switch b.Name {
	case BiomeCatacombs:
		return dungeonTerrainPalette{"#55514D", "#756E64"}
	case BiomeGrotto:
		return dungeonTerrainPalette{"#285B61", "#48777C"}
	case BiomeInferno:
		return dungeonTerrainPalette{"#8B4135", "#9B6740"}
	case BiomeCrystal:
		return dungeonTerrainPalette{"#514878", "#77658C"}
	case BiomeDeadwood:
		return dungeonTerrainPalette{"#3D6044", "#657B40"}
	case BiomeFungal:
		return dungeonTerrainPalette{"#635831", "#827141"}
	case BiomeArchives:
		return dungeonTerrainPalette{"#785338", "#8D7045"}
	case BiomeMines:
		return dungeonTerrainPalette{"#494C51", "#6B7178"}
	case BiomeSanctuary:
		return dungeonTerrainPalette{"#784453", "#985E70"}
	case BiomeAstral:
		return dungeonTerrainPalette{"#365B83", "#55749A"}
	case BiomeAbyss:
		return dungeonTerrainPalette{"#573D70", "#795A85"}
	default:
		return dungeonTerrainPalette{"#55514D", "#756E64"}
	}
}

// Every material uses the same dense-wall/sparse-floor grammar. Accent
// glyphs are deliberately disjoint from the object and monster alphabet.
// They are render-only and do not introduce new tile types.
type dungeonMaterial struct {
	wall, floor, asciiFloor rune
	floorPeriod int
}

func biomeMaterial(b BiomeType) dungeonMaterial {
	switch b {
	case BiomeCatacombs:
		return dungeonMaterial{'▓', ':', ':', 13} // staggered stone joints
	case BiomeGrotto:
		return dungeonMaterial{'▓', '~', '~', 9} // ripples
	case BiomeInferno:
		return dungeonMaterial{'█', '≈', '~', 11} // fractured lava crust
	case BiomeCrystal:
		return dungeonMaterial{'▓', '◊', ':', 13} // crystal facets
	case BiomeDeadwood:
		return dungeonMaterial{'▓', ',', '\'', 9} // roots and leaf litter
	case BiomeFungal:
		return dungeonMaterial{'▓', '∷', ';', 11} // spore clusters
	case BiomeArchives:
		return dungeonMaterial{'█', '≡', '=', 11} // shelves and inlaid slabs
	case BiomeMines:
		return dungeonMaterial{'▓', '∴', ',', 9} // ore clusters and gravel
	case BiomeSanctuary:
		return dungeonMaterial{'█', '†', '+', 15} // carved masonry
	case BiomeAstral:
		return dungeonMaterial{'▓', '¤', ':', 13} // astral motes
	case BiomeAbyss:
		return dungeonMaterial{'█', '╱', '/', 13} // fractured ground
	default:
		return dungeonMaterial{'▓', ',', ',', 13}
	}
}

// Patterns are anchored to world coordinates, not the viewport or RNG.
// Distinct periodic rhythms suggest masonry, strata, roots or facets.
func dungeonWallMotif(b BiomeType, x,y int) bool {
	switch b {
	case BiomeCatacombs: return (x+3*(y%2))%6==0 || (y%4==0 && x%3!=0)
	case BiomeGrotto: return (y+(x/4)%2)%5==0
	case BiomeInferno: return (x+2*y)%9==0 || (x+3*y)%17==0
	case BiomeCrystal: return (x-y+100000)%7==0 || (x+y)%13==0
	case BiomeDeadwood: return (x+y/3+(y*y+3*y)%7+(x/11)*2)%7==0 || (x*17+y*13+x*y)%29==1
	case BiomeFungal: return (x*13+y*7+x*y)%11<2
	case BiomeArchives: return y%4==1 && x%6<5
	case BiomeMines: return (y+x/5)%6==0 || (x*7+y*11)%19==0
	case BiomeSanctuary: return x%8==2 || (y%6==3 && x%4==0)
	case BiomeAstral: return (x*17+y*11+x*y)%17<2
	case BiomeAbyss: return (x+3*y)%11==0 || (2*x+y)%17==0
	default: return false
	}
}

// Never use an unexplored neighbor's terrain to draw a visible motif.
// Keep boundary cells and narrow corridors in the base glyph; accents
// only occur in the interior of a known, continuous material.
func (m *Model) dungeonMaterialInterior(p Point, tile Tile) bool {
	if p.X<=0 || p.Y<=0 || p.X>=m.MapWidth-1 || p.Y>=m.MapHeight-1 {return false}
	for _,q:=range [4]Point{{p.X-1,p.Y},{p.X+1,p.Y},{p.X,p.Y-1},{p.X,p.Y+1}} {
		if !m.Explored[q.Y][q.X] || m.Grid[q.Y][q.X]!=tile {return false}
	}
	return true
}

func dungeonFloorMotif(mat dungeonMaterial,x,y int) bool {
	return (x*11+y*7+x*y*3)%mat.floorPeriod==0
}

// Lift dark enemy colors for the map while retaining their hue and the
// original battle and bestiary palettes.
var dungeonEnemyColors = map[string]string{
	"29": "79", "31": "81", "35": "85", "65": "114", "69": "117",
	"89": "176", "93": "141", "94": "179", "102": "145", "106": "148",
	"125": "205", "130": "215", "135": "177", "137": "180", "161": "204",
	"238": "247", "243": "249",
}

// Preserve the original enemy identity and dark map palette. Light inks
// are selected from the original monster color, not the lifted dark ink.
func (m Model) dungeonEnemyInk(color string) string {
	if m.LightBackground {
		switch color {
		case "29":
			return "#176447"
		case "31":
			return "#12579A"
		case "35":
			return "#176447"
		case "43":
			return "#126B50"
		case "51":
			return "#00626D"
		case "65":
			return "#386344"
		case "69":
			return "#365B83"
		case "75":
			return "#245E91"
		case "83":
			return "#28642F"
		case "89":
			return "#722B69"
		case "93":
			return "#71348C"
		case "94":
			return "#765000"
		case "102":
			return "#565D65"
		case "106":
			return "#626A24"
		case "118":
			return "#386500"
		case "125":
			return "#85265E"
		case "130":
			return "#86471C"
		case "135":
			return "#774090"
		case "137":
			return "#805534"
		case "141":
			return "#69448E"
		case "142":
			return "#706020"
		case "159":
			return "#286776"
		case "161":
			return "#98254E"
		case "178":
			return "#795A08"
		case "183":
			return "#74508A"
		case "196":
			return "#A21B1B"
		case "208":
			return "#9A4300"
		case "221":
			return "#805100"
		case "238":
			return "#343A40"
		case "243":
			return "#555B60"
		case "245":
			return "#62666B"
		case "252":
			return "#52565A"
		default:
			return "#50555A"
		}
	}
	if brighter, ok := dungeonEnemyColors[color]; ok {
		return brighter
	}
	return color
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
	palette := m.dungeonPalette(biome)
	wall := newDungeonTerrain(string(m.dungeonWallSymbol()), palette.wall)
	floor := newDungeonTerrain(string(m.dungeonFloorSymbol(biome)), palette.floor)
	mat := biomeMaterial(biome.Name)
	wallAccent := newDungeonTerrain(string(m.symbolRune(mat.wall,'%')),palette.wall)
	floorAccent := newDungeonTerrain(string(m.symbolRune(mat.floor,mat.asciiFloor)),palette.floor)
	// Project each interior accent as base + accent at double width.
	// Keep the base silhouette and the existing shared SGR runs.
	if scale == 2 {
		wallAccent.glyph = wall.glyph + wallAccent.glyph
		floorAccent.glyph = floor.glyph + floorAccent.glyph
	}
	wall.glyph = strings.Repeat(wall.glyph, scale)
	floor.glyph = strings.Repeat(floor.glyph, scale)
	if scale != 2 {
		wallAccent.glyph = strings.Repeat(wallAccent.glyph, scale)
		floorAccent.glyph = strings.Repeat(floorAccent.glyph, scale)
	}
	terrainAt:=func(p Point,tile Tile) *dungeonTerrain {
		if tile==TileWall {
			if dungeonWallMotif(biome.Name,p.X,p.Y) && m.dungeonMaterialInterior(p,tile) {return &wallAccent}
			return &wall
		}
		if dungeonFloorMotif(mat,p.X,p.Y) && m.dungeonMaterialInterior(p,TileFloor) {return &floorAccent}
		return &floor
	}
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

	// One buffer per frame avoids allocating a buffer for every row and
	// then copying all rows again during the final join.
	var sb strings.Builder
	sb.Grow(viewW * scale * viewH)
	blankCell := strings.Repeat(" ", scale)
	type enemyStyleKey struct {
		color, marker string
		chasing bool
	}
	enemyGlyphs := make(map[enemyStyleKey]string)
	for y := 0; y < viewH; y++ {
		if y > 0 {sb.WriteByte('\n')}
		mapY := startY + y
		var terrain *dungeonTerrain
		writeTerrain := func(next *dungeonTerrain) {
			if terrain != next {
				// Different glyphs of the same material share one SGR
				// run; avoid a style reset at every decorative accent.
				if terrain==nil || next==nil || terrain.prefix!=next.prefix || terrain.suffix!=next.suffix {
					if terrain != nil {sb.WriteString(terrain.suffix)}
					if next != nil {sb.WriteString(next.prefix)}
				}
				terrain = next
			}
			if terrain != nil {
				sb.WriteString(terrain.glyph)
			}
		}
		for x := 0; x < viewW; x++ {
			mapX := startX + x
			if mapX >= m.MapWidth || mapY >= m.MapHeight {
				writeTerrain(nil)
				sb.WriteString(blankCell)
				continue
			}
			if mapX == m.PartyPos.X && mapY == m.PartyPos.Y {
				writeTerrain(nil)
				writeObject(&sb,partyGlyph)
				continue
			}
			if !m.Explored[mapY][mapX] {
				writeTerrain(nil)
				sb.WriteString(blankCell)
				continue
			}
			pos := Point{mapX, mapY}
			if pack, exists := m.Packs[pos]; exists {
				first := pack.GetFirstLiving()
				if first != nil {
					writeTerrain(nil)
					key := enemyStyleKey{m.dungeonEnemyInk(first.Color), m.dungeonPackMarker(pack, first, scale), pack.Chasing}
					glyph, ok := enemyGlyphs[key]
					if !ok {
						packStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(key.color)).Bold(true)
						if key.chasing {
							packStyle = packStyle.Reverse(true)
						}
						glyph = packStyle.Render(key.marker)
						if scale != 1 {glyph = padRightTruncate(glyph, scale)}
						enemyGlyphs[key] = glyph
					}
					sb.WriteString(glyph)
				} else {
					writeTerrain(terrainAt(pos,TileFloor))
				}
				continue
			}
			switch m.Grid[mapY][mapX] {
			case TileWall:
				writeTerrain(terrainAt(pos,TileWall))
			case TileFloor:
				writeTerrain(terrainAt(pos,TileFloor))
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
	}
	return sb.String()
}
