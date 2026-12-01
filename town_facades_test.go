package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestTownArchitecturalFacades(t *testing.T) {
	if len(townFacadeRows)!=len(townSpecs) { t.Fatal("missing architectural facade") }
	for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
		m:=Model{}
		m.Symbols=symbols
		seen:=map[string]TownPhase{}
		for _,spec:=range townSpecs {
			rows,ok:=townFacadeRows[spec.Phase]
			if !ok { t.Fatalf("no facade for %v",spec.Phase) }
			var silhouette []string
			for y,row:=range rows {
				if len([]rune(row))!=townBldW || terminalCellWidth(row)!=townBldW {
					t.Fatalf("%v row %d: bad width %q",spec.Phase,y,row)
				}
				projected:=strings.Map(m.townDisplaySymbol,row)
				if terminalCellWidth(projected)!=townBldW { t.Fatal("symbol conversion changed width") }
				if symbols==SymbolASCII {
					for _,ch:=range projected { if ch>127 { t.Fatalf("unmapped architectural glyph %q",ch) } }
				}
				signRow:=y==townSignRow1 || y==townSignRow2 || y==townPlaqRow
				if spec.Phase==TownPhaseDepart {signRow=y<=2}
				if signRow {
					for x:=townSignFrom;x<townSignFrom+townSignLen;x++ {
						if []rune(row)[x]!=' ' { t.Fatal("facade overlaps reserved sign") }
					}
				}
				silhouette=append(silhouette,projected)
			}
			key:=strings.Join(silhouette,"\n")
			if other,ok:=seen[key];ok { t.Fatalf("%v and %v share facade in %s",spec.Phase,other,symbols) }
			seen[key]=spec.Phase
			door:=[]rune(rows[townBldH-1])[townDoorCol]
			want:=m.symbolRune('▥','D')
			if m.townDisplaySymbol(door)!=want { t.Fatal("door marker missing") }
			for _,ch:=range []rune{'▄','█','▓','║','═','░','▒'} {
				if m.townDisplaySymbol(ch)==want { t.Fatal("door indistinguishable from architecture or road") }
			}
		}
	}
	gate:=townFacadeRows[TownPhaseDepart]
	if !strings.Contains(gate[3],"╔═══════╗") || !strings.Contains(gate[4],"┬┬┬┬┬") || !strings.Contains(gate[5],"│││││") || !strings.Contains(gate[6],"║▒     ▒║") || !strings.Contains(gate[7],"║░     ░║") {
		t.Fatal("gate must have a stone arch, raised iron grille and continuous open passage")
	}
}

func TestTownArchitectureRenderPreservesMapAndEntries(t *testing.T) {
	m:=townRenderModel(t)
	m.State=StatePlaying
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	town:=m.Town
	original:=*town
	original.Buildings=append([]TownBuilding(nil),town.Buildings...)
	original.Cells=make([][]TownCell,len(town.Cells))
	for y,row:=range town.Cells { original.Cells[y]=append([]TownCell(nil),row...) }
	for _,profile:=range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
			m.Theme=theme
			for _,lang:=range SupportedLanguages {
				m.Lang=lang
				for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
					m.Symbols=symbols
					for i,b:=range town.Buildings {
						m.TownPos,m.TownPhase=b.Front,b.Phase
						before:=fingerprint(*m)
						for _,size:=range [][2]int{{40,12},{64,24},{90,44},{120,50}} {
							frame:=m.renderTownMap(size[0],size[1])
							label:=fmt.Sprintf("%v/%s/%s/%s/%d/%v",profile,theme,lang,symbols,i,size)
							if lipgloss.Width(frame)!=size[0] || lipgloss.Height(frame)!=size[1] { t.Fatalf("%s: wrong geometry",label) }
							vw,vh:=min(size[0],town.W),min(size[1],town.H)
							startX:=clampInt(m.TownPos.X-vw/2,0,town.W-vw)
							startY:=clampInt(m.TownPos.Y-vh/2,0,town.H-vh)
							rows:=strings.Split(stripANSI(frame),"\n")
							door:=[]rune(rows[b.Door.Y-startY])[b.Door.X-startX]
							if door!=m.symbolRune('▥','D') { t.Errorf("%s: door at %v is %q",label,b.Door,door) }
							if []rune(rows[b.Front.Y-startY])[b.Front.X-startX]!='@' { t.Errorf("%s: party marker lost",label) }
							assertThemeSGR(t,label,frame,profile)
						}
						if fingerprint(*m)!=before || !reflect.DeepEqual(*town,original) { t.Fatal("render changed expedition or map") }
						if !town.walkable(b.Door) || town.doorAt(b.Door)!=i { t.Fatal("entry changed") }
						if next,ok:=town.pathStep(b.Front,b.Door);!ok || next!=b.Door { t.Fatal("door route changed") }
					}
				}
			}
		}
	}
}


func TestTownFacadeLowerSilhouettesDiffer(t *testing.T) {
	for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
		m:=Model{}
		m.Symbols=symbols
		seen:=map[string]TownPhase{}
		for phase,rows:=range townFacadeRows {
			var lower []string
			for _,row:=range rows[4:] {lower=append(lower,strings.Map(m.townDisplaySymbol,row))}
			key:=strings.Join(lower,"\n")
			if other,ok:=seen[key];ok {t.Fatalf("%s: identical lower facades %v/%v",symbols,phase,other)}
			seen[key]=phase
		}
	}
}

func TestTownScalePairUsesSingleVerticalAndConnectedCorners(t *testing.T) {
	m:=townRenderModel(t)
	town:=m.Town
	b:=town.Buildings[0]
	for _,tc:=range []struct{ r rune; right bool; want string }{
		{'║',false,"║ "},{'║',true," ║"},{'│',false,"│ "},{'│',true," │"},
		{'╔',false,"╔═"},{'╗',true,"═╗"},{'╚',false,"╚═"},{'╝',true,"═╝"},
		{'└',false,"└─"},{'┘',true,"─┘"},{'□',false,"□ "},{'X',true," X"},{'┴',false,"┴─"},{'┴',true,"─┴"},{'┬',false,"┬─"},{'┬',true,"─┬"},{'/',false," /"},{'\\',true,"\\ "},
		{'█',false,"██"},{'═',true,"══"},
	} {
		x:=b.X+1
		if tc.right {x=b.X+b.W-2}
		p:=Point{x,b.Y+6}
		c:=town.Cells[p.Y][p.X]
		g:=townGlyph{r:tc.r,fg:250}
		a,z:=townScaleGlyphPair(town,c,p,g)
		if string([]rune{a.r,z.r})!=tc.want || a.fg!=g.fg || z.fg!=g.fg {t.Fatalf("%q: got %q/%q",tc.r,a.r,z.r)}
	}
}


func TestTownGateRenderSlotsDoNotCoverPassage(t *testing.T) {
	m:=townRenderModel(t)
	town:=m.Town
	b:=town.Buildings[town.Gate]
	m.TownPos,m.TownPhase=b.Front,b.Phase
	for y:=0;y<b.H;y++ {
		for x:=0;x<b.W;x++ {
			p:=Point{b.X+x,b.Y+y}
			original:=town.Cells[p.Y][p.X]
			rendered:=townRenderCell(town,p)
			want:=uint8(0)
			if x>=townSignFrom && x<townSignFrom+townSignLen {
				switch y {case 0:want=3;case 1:want=1;case 2:want=2}
			}
			if rendered.Slot!=want || (want!=0 && int(rendered.SlotX)!=x-townSignFrom) {t.Fatalf("gate slot at %v: %+v",p,rendered)}
			rendered.Slot,rendered.SlotX=original.Slot,original.SlotX
			if rendered!=original || town.Cells[p.Y][p.X]!=original {t.Fatal("gate projection changed logical cell")}
			if y>=3 && x>=townSignFrom && x<townSignFrom+townSignLen {
				g:=m.townGlyphAt(town,nil,-1,p)
				if g.bg!=0 || g.fg==93 {t.Fatal("gate opening covered by sign or purple window")}
			}
		}
	}
	for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
		m.Symbols=symbols
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			for _,scale:=range []int{1,2} {
				before:=fingerprint(*m)
				frame:=m.renderTownMapScaled(town.W,town.H,scale)
				lines:=strings.Split(stripANSI(frame),"\n")
				first,second:=m.townBuildingType(b)
				for i,name:=range []string{m.townPlaque(b),first,second} {
					if name!="" && !strings.Contains(lines[b.Y+i],name) {t.Fatalf("gate label missing above opening: %q",name)}
				}
				if []rune(lines[b.Door.Y])[b.Door.X*scale]!=m.symbolRune('▥','D') || fingerprint(*m)!=before {t.Fatal("gate marker moved or render changed expedition")}
			}
		}
	}
}


func TestTownRoofMaterialsRemainDistinctAndRenderOnly(t *testing.T) {
	m:=townRenderModel(t)
	seen:=map[uint8]bool{}
	for _,b:=range m.Town.Buildings {
		roof:=townRoofMaterial(b)
		if seen[roof] {t.Fatalf("duplicate material color %d",roof)}
		seen[roof]=true
		if roof==b.Roof || roof==208 || roof==135 || roof==202 || roof==124 {t.Fatalf("legacy saturated roof %d",roof)}
		for y:=0;y<4;y++ {
			for x:=0;x<b.W;x++ {
				p:=Point{b.X+x,b.Y+y}
				c:=m.Town.Cells[p.Y][p.X]
				g:=townFacadeGlyph(b,c,p)
				if g.bg!=0 || m.Town.Cells[p.Y][p.X]!=c {t.Fatal("roof changed logical cell or filled background")}
			}
		}
	}
}

func TestTownGateGrilleScale(t *testing.T) {
	m := townRenderModel(t)
	m.ManualMode = true
	town := m.Town
	gate := town.Buildings[town.Gate]
	m.TownPos, m.TownPhase = gate.Front, gate.Phase
	original := *town
	original.Buildings = append([]TownBuilding(nil), town.Buildings...)
	original.Cells = make([][]TownCell, len(town.Cells))
	for y, row := range town.Cells {
		original.Cells[y] = append([]TownCell(nil), row...)
	}
	before := fingerprint(*m)

	for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
		m.Symbols = symbols
		for _, scale := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/%dx", symbols, scale), func(t *testing.T) {
				frame := m.renderTownMapScaled(town.W, town.H, scale)
				rows := strings.Split(stripANSI(frame), "\n")
				left, right := gate.X*scale, (gate.X+gate.W)*scale
				want := []string{
					"▓▓╔═══════╗▓▓",
					`▓▓║/┬┬┬┬┬\║▓▓`,
					"▓▓║ │││││ ║▓▓",
					"▓▓║▒     ▒║▓▓",
					"▓▓║░     ░║▓▓",
				}
				if scale == 2 {
					want = []string{
						"▓▓▓▓╔════════════════╗▓▓▓▓",
						`▓▓▓▓║  /┬──┬──┬──┬\  ║▓▓▓▓`,
						"▓▓▓▓║   │  │  │  │   ║▓▓▓▓",
						"▓▓▓▓║ ▒▒          ▒▒ ║▓▓▓▓",
						"▓▓▓▓║ ░░          ░░ ║▓▓▓▓",
					}
				}
				for y, line := range want {
					expected := strings.Map(m.townDisplaySymbol, line)
					got := string([]rune(rows[gate.Y+3+y])[left:right])
					if got != expected {
						t.Errorf("facade row %d = %q, want %q", y+3, got, expected)
					}
				}
				if got := []rune(rows[gate.Door.Y])[gate.Door.X*scale]; got != m.symbolRune('▥', 'D') {
					t.Errorf("door marker = %q at %v", got, gate.Door)
				}
				if got := []rune(rows[gate.Front.Y])[gate.Front.X*scale]; got != '@' {
					t.Errorf("party marker = %q at the approach %v", got, gate.Front)
				}
			})
		}
	}
	if !reflect.DeepEqual(*town, original) || fingerprint(*m) != before {
		t.Fatal("render mutated town or expedition")
	}
	if next, ok := town.pathStep(gate.Front, gate.Door); !ok || next != gate.Door || town.doorAt(gate.Door) != town.Gate {
		t.Fatal("gate approach or door changed")
	}
}
