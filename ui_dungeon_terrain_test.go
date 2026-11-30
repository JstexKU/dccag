package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestDungeonTerrainReadabilityAllBiomes(t *testing.T) {
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	m:=Model{MapWidth:9,MapHeight:2,
		Grid:[][]Tile{
			{TileWall,TileFloor,TileWall,TileFloor,TileChest,TileWall,TileFloor,TileWall,TileFloor},
			{TileWall,TileFloor,TileFloor,TileWall,TileWall,TileFloor,TileWall,TileFloor,TileWall},
		},
		Explored:[][]bool{{true,true,true,true,true,true,true,false,false},{true,true,true,true,true,true,true,true,true}},
		PartyPos:Point{3,0},
	}
	seen:=map[dungeonTerrainPalette]bool{}
	for floor:=1;floor<=biomeCount;floor++ {
		m.Floor=floor
		colors:=terrainPalette(getBiome(floor))
		if colors.wall==colors.floor || seen[colors] {t.Fatalf("biome %d: indistinct palette %+v",floor,colors)}
		seen[colors]=true
		for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
			m.Theme=theme
			for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
				m.Symbols=symbols
				w,f:=string(m.dungeonWallSymbol()),string(m.dungeonFloorSymbol(getBiome(floor)))
				if w==f || w==" " || f==" " || terminalCellWidth(w)!=1 || terminalCellWidth(f)!=1 {t.Fatal("ambiguous terrain")}
				for _,profile:=range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
					r.SetColorProfile(profile)
					for _,scale:=range []int{1,2} {
						frame:=m.renderDungeonMap(9,2,scale)
						want:=strings.Repeat(w,scale)+strings.Repeat(f,scale)+strings.Repeat(w,scale)+padRight("@",scale)+padRight("$",scale)+strings.Repeat(w,scale)+strings.Repeat(f,scale)+strings.Repeat(" ",2*scale)
						second:=strings.Repeat(w,scale)+strings.Repeat(f,2*scale)+strings.Repeat(w,2*scale)+strings.Repeat(f,scale)+strings.Repeat(w,scale)+strings.Repeat(f,scale)+strings.Repeat(w,scale)
						if stripANSI(frame)!=want+"\n"+second {t.Fatalf("floor %d %s %s %v scale %d: wrong geometry or markers: %q",floor,theme,symbols,profile,scale,stripANSI(frame))}
						if lipgloss.Width(frame)!=9*scale || lipgloss.Height(frame)!=2 {t.Fatal("wrong projected size")}
						assertThemeSGR(t,"dungeon terrain",frame,profile)
					}
				}
			}
		}
	}
	if m.Explored[0][7] || m.Explored[0][8] || m.Grid[0][4]!=TileChest || m.Grid[0][0]!=TileWall || m.Grid[0][1]!=TileFloor {t.Fatal("presentation modified terrain or fog")}
}
