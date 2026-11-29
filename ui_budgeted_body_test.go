package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestBudgetedBodyFitsAndPreservesFrames(t *testing.T) {
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, scenario := range []string{"dungeon", "combat", "town"} {
			m := benchmarkViewModel(t, scenario, 120, 40)
			m.Logs = []logEntry{{Tone: logDanger, Raw: "Budget log entry"}}
			for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
				m.Theme = theme
				for _, lang := range SupportedLanguages {
					m.Lang = lang
					for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
						m.Symbols = symbols
						for _, size := range [][2]int{{40,24},{60,30},{80,24},{100,35},{120,40},{160,50},{240,65},{60,80}} {
							m.TermWidth, m.TermHeight = size[0], size[1]
							before := fingerprint(m)
							p := m.planPlayingFrame(size[0],size[1])
							body,b := m.renderBudgetedBody(size[0],size[1])
							label := fmt.Sprintf("%s/%s/%s/%v/%v", scenario,theme,lang,symbols,size)
							rows := strings.Split(stripANSI(body), "\n")
							want := b.Height-b.ControlRows-b.TargetRows
							if len(rows) != want {
								t.Fatalf("%s: body rows=%d want=%d",label,len(rows),want)
							}
							for _, row := range rows {
								if terminalCellWidth(row)>b.Width {
									t.Errorf("%s: wide body row %q",label,row)
								}
							}
							// Body is still Unicode before View applies the
							// ASCII transform, so inspect physical border rows.
							if !strings.HasPrefix(rows[1],"╭") || !strings.HasPrefix(rows[b.MapRows],"╰") {
								t.Errorf("%s: open map frame",label)
							}
							logStart := len(rows)-b.LogRows
							if !strings.HasPrefix(rows[logStart],"╭") || !strings.HasPrefix(rows[len(rows)-1],"╰") || !strings.Contains(body,"Budget log entry") {
								t.Errorf("%s: incomplete log or missing entry",label)
							}
							if p.CompactParty {
								for i, hero := range m.Party {
									if !strings.Contains(stripANSI(body),hero.FullName(m.Lang)) {
										t.Errorf("%s: roster omits hero %d",label,i+1)
									}
								}
							}
							frame := m.View()
							if lipgloss.Height(frame)!=b.Height || lipgloss.Width(frame)>b.Width || fingerprint(m)!=before {
								t.Errorf("%s: invalid final frame or changed expedition",label)
							}
						}
					}
				}
			}
		}
	}
}

func TestLogBoxUsesExactOuterHeight(t *testing.T) {
	m := benchmarkViewModel(t,"dungeon",80,24)
	m.Logs=[]logEntry{{Tone:logDanger,Raw:"Last log"}}
	for h:=minLogRows;h<=12;h++ {
		box:=m.renderLogBox(38,h)
		rows:=strings.Split(stripANSI(box),"\n")
		if len(rows)!=h || lipgloss.Width(box)!=40 || !strings.HasPrefix(rows[0],"╭") || !strings.HasPrefix(rows[h-1],"╰") || !strings.Contains(box,"Last log") {
			t.Errorf("height %d: %q",h,box)
		}
	}
}
