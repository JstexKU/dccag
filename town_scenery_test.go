package main

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestTownSceneryRespectsExistingGeometry(t *testing.T) {
	m := Model{}
	for seed := int64(1); seed <= 60; seed++ {
		random := rand.New(rand.NewSource(seed))
		control := rand.New(rand.NewSource(seed))
		town := generateTownWithRNG(random)
		original := generateTownWithRNG(control)
		gate := town.Buildings[town.Gate]
		paved, lamps, fountains, roads := 0, 0, 0, 0
		for y, row := range town.Cells {
			for x, c := range row {
				p := Point{x,y}
				g := townSceneryGlyph(town,c,p)
				if terminalCellWidth(string(g.r)) != 1 || g.bg != 0 {
					t.Fatalf("seed %d cell %v: invalid glyph or background: %+v",seed,p,g)
				}
				if c.Bld >= 0 || c.Door || c.Slot != 0 {
					if g != (townGlyph{r:c.R,fg:c.Color,bold:c.Bold}) {
						t.Fatalf("seed %d: scenery overwrote building at %v",seed,p)
					}
				}
				switch g.r {
				case '▫','▪':
					paved++
					if c.Block || absInt(x-gate.Front.X)>5 || y<gate.Front.Y || y>gate.Front.Y+1 { t.Fatal("false walkable plaza") }
				case '░','∙':
					roads++
					if c.Block { t.Fatal("blocked cell rendered as road") }
				case '†':
					lamps++
					if !c.Block || absInt(x-gate.Front.X)!=5 || y!=gate.Front.Y+2 { t.Fatal("lantern blocks street") }
				case '◉':
					fountains++
					if !c.Block || c.R!='≈' { t.Fatal("fountain moved") }
				}
				if !c.Block && !c.Door && g.r!='▫' && g.r!='▪' && g.r!='░' && g.r!='∙' {
					t.Fatalf("walkable cell %v not recognizable as paving: %q",p,g.r)
				}
				m.Symbols = SymbolASCII
				if a:=m.townDisplaySymbol(g.r); a<32 || a>126 || terminalCellWidth(string(a))!=1 {
					t.Fatalf("seed %d: unhandled scenery glyph %q -> %q",seed,g.r,a)
				}
			}
		}
		if paved!=22 || lamps!=2 || fountains!=2 || roads==0 {
			t.Fatalf("seed %d: expected 22 gate pavers, 2 lamps, 2 fountains and roads; got %d/%d/%d/%d",seed,paved,lamps,fountains,roads)
		}
		for p,want:=range map[Point]rune{{0,0}:'╔',{town.W-1,0}:'╗',{0,town.H-1}:'╚',{town.W-1,town.H-1}:'╝'} {
			if g:=townSceneryGlyph(town,town.Cells[p.Y][p.X],p);g.r!=want { t.Fatalf("wall corner %v = %q",p,g.r) }
		}
		if !reflect.DeepEqual(town,original) || random.Int63()!=control.Int63() {
			t.Fatalf("seed %d: scenery mutated town or RNG",seed)
		}
	}
}

func TestTownSceneryWorldAnchoredInViewport(t *testing.T) {
	m := townRenderModel(t)
	m.ManualMode = true
	m.State = StatePlaying
	town := m.Town
	gate := town.Buildings[town.Gate]
	renderer:=lipgloss.DefaultRenderer()
	old:=renderer.ColorProfile()
	t.Cleanup(func(){ renderer.SetColorProfile(old) })
	for _,profile:=range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
		renderer.SetColorProfile(profile)
		for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
			m.Theme=theme
			for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
				m.Symbols=symbols
				m.TownPos=gate.Front
				full:=strings.Split(stripANSI(m.renderTownMap(town.W,town.H)),"\n")
				for _,pos:=range []Point{gate.Front,{gate.Front.X+1,gate.Front.Y},{gate.Front.X-1,gate.Front.Y}} {
					m.TownPos=pos
					before:=fingerprint(*m)
					for _,size:=range [][2]int{{40,12},{60,24},{80,30},{120,50}} {
						frame:=m.renderTownMap(size[0],size[1])
						if lipgloss.Width(frame)!=size[0] || lipgloss.Height(frame)!=size[1] { t.Fatal("wrong viewport dimensions") }
						vw,vh:=min(size[0],town.W),min(size[1],town.H)
						startX:=clampInt(pos.X-vw/2,0,town.W-vw)
						startY:=clampInt(pos.Y-vh/2,0,town.H-vh)
						rows:=strings.Split(stripANSI(frame),"\n")
						for y:=0;y<vh;y++ {
							got,want:=[]rune(rows[y]),[]rune(full[startY+y])
							for x:=0;x<vw;x++ {
								p:=Point{startX+x,startY+y}
								if p==pos || p==gate.Front { continue }
								if got[x]!=want[startX+x] { t.Fatalf("world glyph drift at %v: %q != %q",p,got[x],want[startX+x]) }
							}
						}
						assertThemeSGR(t,"town scenery",frame,profile)
					}
					if fingerprint(*m)!=before { t.Fatal("render changed expedition") }
				}
			}
		}
	}
	m.Symbols=SymbolASCII
	if m.townDisplaySymbol('▥')==m.townDisplaySymbol('▓') || m.townDisplaySymbol('▥')==m.townDisplaySymbol('▫') || m.townDisplaySymbol('†')==m.townDisplaySymbol('░') { t.Fatal("monochrome scenery semantics collapsed") }
}


func TestTownMaterialsAndSceneryForegroundOnly(t *testing.T) {
	town:=generateTownWithRNG(rand.New(rand.NewSource(42)))
	grass,visibleGrass,trees,roads:=0,0,0,0
	for y,row:=range town.Cells {
		for x,c:=range row {
			p:=Point{x,y}
			g:=townSceneryGlyph(town,c,p)
			if g.bg!=0 {t.Fatal("scenery background fill")}
			if c.Grass && c.R!=' ' {
				grass++
				if g.r!=' ' {visibleGrass++}
			}
			if c.R=='♣' && c.Bld<0 && g.r!='†' {
				trees++
				if g.r!='♣' || g.fg!=65 || g.bold {t.Fatal("tree must remain a muted foliage marker")}
			}
			if !c.Block && !c.Door && (g.r=='░' || g.r=='∙') {
				roads++
				if g.r=='░' && g.fg!=249 || g.r=='∙' && g.fg!=247 {t.Fatal("road contrast lost")}
			}
			if c.Block && c.Bld<0 && c.R=='≈' && (g.r!='◉' || g.fg!=109) {t.Fatal("fountain palette lost")}
		}
	}
	if grass==0 || visibleGrass==0 || visibleGrass*2>=grass || trees==0 || roads==0 {t.Fatalf("unexpected scenery density: %d/%d trees=%d roads=%d",visibleGrass,grass,trees,roads)}
}
