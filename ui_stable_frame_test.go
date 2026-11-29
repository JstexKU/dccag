package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestPlayingFrameAnchorsStayFixedDuringCombat(t *testing.T) {
	m:=benchmarkViewModel(t,"combat",240,65)
	combat:=m.Combat
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	for _,profile:=range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
			m.Theme=theme
			for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
				m.Symbols=symbols
				for _,lang:=range SupportedLanguages {
					m.Lang=lang
					for _,size:=range [][2]int{{40,24},{60,30},{80,24},{100,35},{120,40},{160,50},{240,65},{320,75},{60,80}} {
						m.TermWidth,m.TermHeight=size[0],size[1]
						m.Combat=nil
						before:=fingerprint(m)
						p:=m.planPlayingFrame(size[0],size[1])
						idle:=strings.Split(stripANSI(m.View()),"\n")
						if fingerprint(m)!=before {t.Fatal("idle render changed expedition")}
						m.Combat=combat
						before=fingerprint(m)
						q:=m.planPlayingFrame(size[0],size[1])
						fight:=strings.Split(stripANSI(m.View()),"\n")
						if p!=q || p.Budget.TargetRows!=2 {t.Fatalf("%v: encounter moved panels: %+v vs %+v",size,p,q)}
						b:=p.Budget
						logStart:=size[1]-b.ControlRows-b.TargetRows-b.LogRows
						top:=m.applySymbolProfile("╭")
						bottom:=m.applySymbolProfile("╰")
						for _,rows:=range [][]string{idle,fight} {
							if len(rows)!=size[1] || !strings.HasPrefix(rows[1],top) || !strings.HasPrefix(rows[b.MapRows],bottom) || !strings.HasPrefix(rows[logStart],top) {t.Fatalf("%v: lost fixed frame anchors",size)}
							for _,row:=range rows {
								if terminalCellWidth(row)>b.Width {t.Fatalf("%v: frame overflow",size)}
							}
						}
						if size[0]>=80 && b.Width!=size[0]-1 {t.Fatal("missing rightmost-column guard")}
						if strings.TrimSpace(idle[len(idle)-4])+strings.TrimSpace(idle[len(idle)-3])!="" {t.Fatal("stale combat status outside combat")}
						if strings.TrimSpace(fight[len(fight)-3])=="" {t.Fatal("missing focused enemy")}
						if fingerprint(m)!=before {t.Fatal("combat render changed expedition")}
					}
				}
			}
		}
	}
}
