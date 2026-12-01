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


func TestDungeonMaterialMotifsKeepTerrainAndObjectsDistinct(t *testing.T) {
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	r.SetColorProfile(termenv.Ascii)
	t.Cleanup(func(){r.SetColorProfile(old)})
	const w,h=64,40
	m:=Model{MapWidth:w,MapHeight:h,PartyPos:Point{40,20},TerminalState:TerminalState{CameraPos:Point{40,20}}}
	for y:=0;y<h;y++ {
		row:=make([]Tile,w)
		seen:=make([]bool,w)
		for x:=0;x<w;x++ {
			row[x]=TileWall
			if x>=w/2 {row[x]=TileFloor}
			seen[x]=true
		}
		m.Grid=append(m.Grid,row)
		m.Explored=append(m.Explored,seen)
	}
	m.Grid[12][45]=TileChest
	m.Explored[12][46]=false
	m.Packs=map[Point]*MonsterPack{{48,12}: {Members:[]*Monster{{Glyph:'g',Color:"118",HP:10}}}}
	for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
		m.Symbols=symbols
		patterns:=map[string]bool{}
		for n:=1;n<=biomeCount;n++ {
			m.Floor=n
			biome:=getBiome(n)
			mat:=biomeMaterial(biome.Name)
			wall,wa:=m.dungeonWallSymbol(),m.symbolRune(mat.wall,'%')
			floor,fa:=m.dungeonFloorSymbol(biome),m.symbolRune(mat.floor,mat.asciiFloor)
			if wall==wa || floor==fa || wall==floor || wall==fa || wa==floor || wa==fa {t.Fatal("ambiguous material glyphs")}
			for _,g:=range []rune{wall,wa,floor,fa} {
				if terminalCellWidth(string(g))!=1 || strings.ContainsRune("@$*_\"[]&?><abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ ",g) {t.Fatalf("material collides with object: %q",g)}
			}
			frame:=stripANSI(m.renderDungeonMap(w,h,1))
			scaled:=stripANSI(m.renderDungeonMap(w,h,2))
			if patterns[frame] {t.Fatalf("biome %d has duplicate texture",n)}
			patterns[frame]=true
			rows,rows2:=strings.Split(frame,"\n"),strings.Split(scaled,"\n")
			wallCount,floorCount,wallAccents,floorAccents:=0,0,0,0
			for y,line:=range rows {
				rr,rr2:=[]rune(line),[]rune(rows2[y])
				if len(rr)!=w || len(rr2)!=2*w {t.Fatal("material changed map dimensions")}
				for x,g:=range rr {
					p:=Point{x,y}
					first,second:=g,g
					switch {
					case p==m.PartyPos: if g!='@' {t.Fatal("party overwritten")};second=' '
					case !m.Explored[y][x]: if g!=' ' {t.Fatal("fog leak")}
					case m.Grid[y][x]==TileChest: if g!='$' {t.Fatal("chest overwritten")};second=' '
					case m.Packs[p]!=nil: if g!='g' {t.Fatal("enemy overwritten")};second=' '
					case m.Grid[y][x]==TileWall:
						wallCount++
						if g!=wall && g!=wa {t.Fatal("wall became floor")}
						if g==wa {first=wall;wallAccents++;if !m.dungeonMaterialInterior(p,TileWall) {t.Fatal("wall boundary lost")}}
					default:
						floorCount++
						if g!=floor && g!=fa {t.Fatal("floor became wall")}
						if g==fa {first=floor;floorAccents++;if !m.dungeonMaterialInterior(p,TileFloor) {t.Fatal("passage boundary lost")}}
					}
					if rr2[2*x]!=first || rr2[2*x+1]!=second {t.Fatalf("scale changed material or duplicated object at %v",p)}
				}
			}
			if wallAccents==0 || wallAccents*2>=wallCount || floorAccents==0 || floorAccents*4>=floorCount {t.Fatalf("biome %d accent density %d/%d walls %d/%d floors",n,wallAccents,wallCount,floorAccents,floorCount)}
			// Moving the camera must only crop, never shift the material.
			copyModel:=m
			sx,sy:=copyModel.updateCamera(24,16)
			crop:=strings.Split(stripANSI(m.renderDungeonMap(24,16,1)),"\n")
			for y,line:=range crop {
				if line!=string([]rune(rows[sy+y])[sx:sx+24]) {t.Fatalf("biome %d unstable world pattern",n)}
			}
			// Hidden terrain must not affect any visible cell even if the
			// hidden neighbor changes from floor to wall.
			m.Grid[12][46]=TileWall
			if stripANSI(m.renderDungeonMap(w,h,1))!=frame {t.Fatal("hidden terrain influenced visible texture")}
			m.Grid[12][46]=TileFloor
		}
	}
}


// Distinct material marks must not be confused with the common passage
// dot, another targeted material, or the reserved pursuit marker.
func TestDungeonDistinctBiomeFloorAccents(t *testing.T) {
	for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
		m:=Model{TerminalState:TerminalState{Symbols:symbols}}
		seen:=map[rune]bool{}
		for _,b:=range []BiomeType{BiomeCatacombs,BiomeDeadwood,BiomeFungal,BiomeMines,BiomeAbyss} {
			mat:=biomeMaterial(b)
			g:=m.symbolRune(mat.floor,mat.asciiFloor)
			if seen[g] || g=='!' || g==m.symbolRune('·','.') || terminalCellWidth(string(g))!=1 {
				t.Fatalf("%s biome %v: ambiguous material %q",symbols,b,g)
			}
			seen[g]=true
		}
	}
	// The mine's old modular formula yielded very sparse details.
	// Keep its replacement visible but subordinate to the base passage.
	mat:=biomeMaterial(BiomeMines)
	count:=0
	const size=128
	for y:=0;y<size;y++ {
		for x:=0;x<size;x++ {
			if dungeonFloorMotif(mat,x,y) {count++}
		}
	}
	if count*16<size*size || count*4>=size*size {
		t.Fatalf("mine floor detail density %d/%d",count,size*size)
	}
}
