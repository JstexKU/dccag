package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestMapProjectionScaleAndCenter(t *testing.T) {
	m:=benchmarkViewModel(t,"town",240,65)
	p:=m.planMapPresentation(200,50)
	if p.scale!=2 || p.width!=90 || p.height!=44 || p.left!=10 || p.top!=2 || !p.navigation {
		t.Fatalf("wide town plan: %+v",p)
	}
	m.MapScale=MapScaleOne
	p=m.planMapPresentation(200,50)
	if p.scale!=1 || p.left!=55 {t.Fatalf("centered town: %+v",p)}
	m.MapScale=MapScaleTwo
	if p=m.planMapPresentation(38,4);p.scale!=1 || p.height!=3 {t.Fatalf("compact fallback: %+v",p)}
	if p=m.planMapPresentation(80,20);p.scale!=2 || p.width!=40 || p.height!=19 {t.Fatalf("manual crop: %+v",p)}
}

func TestTownProjectionPreservesNamesAndDoors(t *testing.T) {
	m:=benchmarkViewModel(t,"town",240,65)
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	for _,profile:=range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
			m.Theme=theme
			for _,lang:=range SupportedLanguages {
				m.Lang=lang
				for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
					m.Symbols=symbols
					before:=fingerprint(m)
					frame:=m.renderPlayingMap(200,50)
					if lipgloss.Width(frame)!=200 || lipgloss.Height(frame)!=50 {t.Fatal("projection outside budget")}
					rows:=strings.Split(stripANSI(frame),"\n")
					for _,b:=range m.Town.Buildings {
						a,z:=m.townBuildingType(b)
						for i,name:=range []string{a,z} {
							signRow:=townSignRow1+i
							if b.Phase==TownPhaseDepart {signRow=1+i}
							row:=rows[1+2+b.Y+signRow]
							if name!="" && !strings.Contains(row,name) {t.Fatalf("%s: scaled sign missing %q",lang,name)}
						}
						x,y:=10+b.Door.X*2,3+b.Door.Y
						if []rune(rows[y])[x]!=m.symbolRune('▥','D') {t.Fatalf("scaled door misplaced at %v",b.Door)}
					}
					if strings.Count(strings.Join(rows[1:],"\n"),"@")!=1 {t.Fatal("party duplicated or hidden")}
					if fingerprint(m)!=before {t.Fatal("projection mutated gameplay")}
					assertThemeSGR(t,"scaled town",frame,profile)
				}
			}
		}
	}
}

func TestDungeonProjectionAndZoomRouting(t *testing.T) {
	m:=benchmarkViewModel(t,"dungeon",240,65)
	m.AutoMode=false
	m.ManualMode=true
	before:=fingerprint(m)
	for _,want:=range []MapScale{MapScaleOne,MapScaleTwo,MapScaleAuto} {
		press(&m,"z")
		if m.MapScale!=want || fingerprint(m)!=before {t.Fatal("zoom changed expedition or failed to cycle")}
	}
	for _,scale:=range []MapScale{MapScaleAuto,MapScaleOne,MapScaleTwo} {
		m.MapScale=scale
		for _,size:=range [][2]int{{40,24},{60,80},{80,24},{120,40},{240,65}} {
			next,_:=m.Update(tea.WindowSizeMsg{Width:size[0],Height:size[1]})
			m=next.(Model)
			b:=m.planPlayingFrame(size[0],size[1]).Budget
			frame:=m.renderPlayingMap(b.MapColumns-2,b.MapRows-2)
			if lipgloss.Width(frame)!=b.MapColumns-2 || lipgloss.Height(frame)!=b.MapRows-2 || strings.Count(stripANSI(frame),"@")!=1 {t.Fatalf("scale %d size %v: bad projection",scale,size)}
			if fingerprint(m)!=before {t.Fatal("resize changed expedition")}
			if lipgloss.Width(m.View())>size[0] || lipgloss.Height(m.View())>size[1] {t.Fatal("frame overflow")}
		}
	}
	m.MapScale=MapScaleTwo
	if m.TerminalState.terminalStateForRestart(Point{}).MapScale!=MapScaleTwo {t.Fatal("lost session scale")}
	m.State=StateInfoBook
	press(&m,"z")
	if m.MapScale!=MapScaleTwo {t.Fatal("zoom intercepted secondary screen")}
}
