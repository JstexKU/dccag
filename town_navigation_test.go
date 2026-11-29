package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestTownNavigationMapHints(t *testing.T) {
	m := townRenderModel(t)
	m.State = StatePlaying
	town := m.Town
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	for _,profile := range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _,theme := range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
			m.Theme=theme
			for _,lang:=range SupportedLanguages {
				m.Lang=lang
				for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
					m.Symbols=symbols
					for i,b:=range town.Buildings {
						for _,manual:=range []bool{false,true} {
							m.ManualMode=manual
							m.TownPhase=b.Phase
							m.TownPos=b.Front
							if !manual { m.TownPos=town.Buildings[(i+1)%len(town.Buildings)].Front }
							before:=fingerprint(*m)
							for _,size:=range [][2]int{{38,4},{40,12},{60,24},{90,44},{120,50}} {
								frame:=m.renderMap(size[0],size[1])
								if lipgloss.Width(frame)!=size[0] || lipgloss.Height(frame)!=size[1] { t.Fatalf("navigation frame wrong size %v",size) }
								rows:=strings.Split(stripANSI(frame),"\n")
								if !strings.Contains(rows[0],m.townNavigationName(b)) || !strings.Contains(rows[0],townDirection(m.TownPos,b.Door)) { t.Fatalf("missing navigation %q",rows[0]) }
								if !strings.Contains(strings.Join(rows[1:],"\n"),"@") { t.Fatal("camera lost party") }
								assertThemeSGR(t,"navigation map",frame,profile)
							}
							if fingerprint(*m)!=before { t.Fatal("navigation rendering changed expedition") }
						}
					}
				}
			}
		}
	}
}

func TestTownNavigationTargetBrackets(t *testing.T) {
	m := townRenderModel(t)
	town:=m.Town
	m.TownPos=town.Buildings[town.Gate].Front
	for i,b:=range town.Buildings {
		for _,side:=range []struct{ x int; glyph rune }{{b.X,'>'},{b.X+b.W-1,'<'}} {
			p:=Point{side.x,b.Y+townSignRow1}
			if town.walkable(p) || town.Cells[p.Y][p.X].Slot!=0 { t.Fatal("invalid bracket location") }
			if g:=m.townGlyphAt(town,nil,i,p);g.r!=side.glyph { t.Fatalf("target %d bracket missing: %q",i,g.r) }
			if g:=m.townGlyphAt(town,nil,-1,p);g.r==side.glyph { t.Fatal("manual mode shows stale target") }
		}
	}
}

func TestTownNavigationDirectionAndManualLegend(t *testing.T) {
	for _,tc:=range []struct{ to Point; want string }{
		{Point{0,0},"@"},{Point{-1,0},"←"},{Point{1,0},"→"},{Point{0,-1},"↑"},{Point{0,1},"↓"},{Point{-1,1},"←↓"},
	} {
		if got:=townDirection(Point{},tc.to);got!=tc.want { t.Fatalf("direction %v: %q",tc.to,got) }
	}
	m:=townRenderModel(t)
	m.ManualMode=true
	m.TownPos=Point{4,12}
	for _,lang:=range SupportedLanguages {
		m.Lang=lang
		for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
			m.Symbols=symbols
			text:=m.townNavigationText()
			if !strings.Contains(text,"@") || !strings.Contains(text,string(m.symbolRune('▥','D'))) { t.Fatalf("legend missing: %q",text) }
		}
	}
}
