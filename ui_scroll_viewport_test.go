package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestScrollableRowsRetainStyles(t *testing.T) {
	input := "\x1b[31mabcdefghijklmno\x1b[0m"
	rows := wrapScrollableRows([]string{input},5)
	if len(rows)!=3 {
		t.Fatalf("expected three rows: %q", rows)
	}
	for _, row := range rows {
		if terminalCellWidth(row)>5 || !strings.HasPrefix(row,"\x1b[31m") || !strings.HasSuffix(row,"\x1b[0m") {
			t.Errorf("unbalanced wrapped row: %q",row)
		}
	}
	if strings.Join(rowsPlain(rows),"")!="abcdefghijklmno" {
		t.Fatal("wrapping discarded text")
	}
}

func rowsPlain(rows []string) []string {
	out:=make([]string,len(rows))
	for i,row:=range rows { out[i]=stripANSI(row) }
	return out
}

func TestCharacterViewportGeometryAndNavigation(t *testing.T) {
	m := benchmarkViewModel(t,"dungeon",120,40)
	m.AutoMode=false
	m.openCharacterSheet()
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
					for _,size:=range [][2]int{{40,24},{47,64},{48,64},{60,30},{80,24},{120,40},{160,50},{60,80}} {
						next,cmd:=m.Update(tea.WindowSizeMsg{Width:size[0],Height:size[1]})
						m=next.(Model)
						if cmd!=nil {t.Fatal("unexpected resize command")}
						for _,idx:=range []int{0,len(m.Party)-1} {
							m.CharIndex=idx
							maxScroll:=m.charMaxScroll()
							for _,scroll:=range []int{0,maxScroll,maxScroll+30} {
								m.StatsScroll=scroll
								frame:=m.View()
								plain:=stripANSI(frame)
								label:=fmt.Sprintf("%v/%s/%s/%s/%v/%d/%d",profile,theme,lang,symbols,size,idx,scroll)
								if lipgloss.Width(frame)!=size[0] || lipgloss.Height(frame)!=size[1] {
									t.Errorf("%s: frame %dx%d",label,lipgloss.Width(frame),lipgloss.Height(frame))
								}
								rows := strings.Split(plain, "\n")
								if len(rows) != size[1] {
									continue
								}
								top, bottom, side := "╔", "╚", "║"
								topEnd, bottomEnd := "╗", "╝"
								if symbols == SymbolASCII {
									top, bottom, side, topEnd, bottomEnd = "+", "+", "|", "+", "+"
								}
								if !strings.HasPrefix(rows[0], top) || !strings.HasSuffix(rows[0], topEnd) ||
									!strings.HasPrefix(rows[len(rows)-1], bottom) || !strings.HasSuffix(rows[len(rows)-1], bottomEnd) {
									t.Errorf("%s: broken frame corners", label)
								}
								for _, row := range rows[1:len(rows)-1] {
									if terminalCellWidth(row) != size[0] || !strings.HasPrefix(row, side) || !strings.HasSuffix(row, side) {
										t.Errorf("%s: broken frame row %q", label, row)
									}
								}
								// Compare the actual displayed body against the selected
								// physical rows. The frame must not wrap or crop them again.
								body := m.charBodyRows(m.Party[idx])
								start := min(scroll, maxScroll)
								end := min(len(body), start+m.charVisibleLines())
								width := size[0]-m.themeStyles().StatsBox.GetHorizontalFrameSize()
								want := strings.Split(normalizeLines(strings.Join(body[start:end], "\n"), width, m.charVisibleLines()), "\n")
								first := m.themeStyles().StatsBox.GetPaddingTop()+3 // border + two header rows
								for j, row := range want {
									expected := strings.TrimSpace(stripANSI(m.applySymbolProfile(row)))
									actual := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(rows[first+j], side), side))
									if actual != expected {
										t.Errorf("%s: body row %d: got %q, want %q", label, j, actual, expected)
									}
								}
								for _,key:=range []string{"[Q]","[1-9]",fmt.Sprintf("%d/%d",idx+1,len(m.Party))} {
									if !strings.Contains(plain,key) {t.Errorf("%s: lost %q",label,key)}
								}
								if !strings.Contains(plain,"Esc") || !strings.Contains(plain,"PgUp") {
									t.Errorf("%s: navigation lost",label)
								}
								if fingerprint(m)!=before || m.CharIndex!=idx || m.StatsScroll!=scroll {
									t.Fatal("view mutated expedition or navigation")
								}
							}
							// Every wrapped logical row is individually reachable.
							width:=size[0]-m.themeStyles().StatsBox.GetHorizontalFrameSize()
							for _,row:=range m.charBodyRows(m.Party[idx]) {
								if terminalCellWidth(row)>width {
									t.Errorf("%s/%v: unwrapped content %q",lang,size,row)
								}
							}
						}
					}
				}
			}
		}
	}
	m.TermWidth,m.TermHeight=40,24
	m.CharIndex,m.StatsScroll=0,0
	for i:=0;i<200;i++ {
		next,_:=m.Update(tea.KeyMsg{Type:tea.KeyPgDown})
		m=next.(Model)
	}
	if m.StatsScroll!=m.charMaxScroll() || m.StatsScroll==0 {
		t.Fatal("cannot reach end of sheet")
	}
	next,_:=m.Update(tea.KeyMsg{Type:tea.KeyRight})
	m=next.(Model)
	if m.CharIndex!=1 || m.StatsScroll!=0 {
		t.Fatal("hero switch did not reset scroll")
	}
	next,_=m.Update(tea.KeyMsg{Type:tea.KeyEsc})
	if next.(Model).State!=StatePlaying {
		t.Fatal("cannot close character screen")
	}
}
