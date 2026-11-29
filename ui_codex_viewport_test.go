package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestCodexViewportGeometry(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 120, 40)
	m.State = StateInfoBook
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			for _, lang := range SupportedLanguages {
				m.Lang = lang
				for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
					m.Symbols = symbols
					for tab := 0; tab < codexTabCount; tab++ {
						m.CodexTab = tab
						for _, size := range [][2]int{{40,24},{60,30},{80,24},{120,40},{240,65},{60,80}} {
							m.TermWidth, m.TermHeight = size[0], size[1]
							width, visible := m.secondaryViewportSize()
							body := m.codexBodyRows()
							limit := m.secondaryMaxScroll()
							before := fingerprint(m)
							for _, scroll := range []int{0,limit,limit+20} {
								m.StatsScroll = scroll
								frame := m.View()
								label := fmt.Sprintf("%v/%s/%s/%s/tab%d/%v/%d",profile,theme,lang,symbols,tab,size,scroll)
								if lipgloss.Width(frame)!=size[0] || lipgloss.Height(frame)!=size[1] {
									t.Errorf("%s: frame %dx%d",label,lipgloss.Width(frame),lipgloss.Height(frame))
									continue
								}
								rows := strings.Split(stripANSI(frame),"\n")
								side, top, bottom := "║","╔","╚"
								if symbols==SymbolASCII { side,top,bottom = "|","+","+" }
								if !strings.HasPrefix(rows[0],top) || !strings.HasPrefix(rows[len(rows)-1],bottom) {
									t.Errorf("%s: broken border",label)
								}
								for _, row := range rows[1:len(rows)-1] {
									if terminalCellWidth(row)!=size[0] || !strings.HasPrefix(row,side) || !strings.HasSuffix(row,side) {
										t.Errorf("%s: invalid row %q",label,row)
									}
								}
								first := 1+m.themeStyles().StatsBox.GetPaddingTop()+2
								if !strings.Contains(rows[first-1], codexTabNames(lang)[tab]) {
									t.Errorf("%s: active tab hidden",label)
								}
								start := min(scroll,limit)
								end := min(len(body),start+visible)
								want := strings.Split(normalizeLines(strings.Join(body[start:end],"\n"),width,visible),"\n")
								for j,row := range want {
									expected := strings.TrimSpace(stripANSI(m.applySymbolProfile(row)))
									actual := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(rows[first+j],side),side))
									if actual!=expected { t.Errorf("%s: body row %d: %q != %q",label,j,actual,expected) }
								}
								footer := strings.Join(rows[first+visible:first+visible+2],"\n")
								for _, key := range []string{"Tab/Shift+Tab","[1-7]","PgUp","PgDn","[I/Esc]","[L]","[Q]"} {
									if !strings.Contains(footer,key) { t.Errorf("%s: hidden %s",label,key) }
								}
								if m.CodexTab!=tab || m.StatsScroll!=scroll || fingerprint(m)!=before {
									t.Fatal("View mutated simulation or navigation")
								}
							}
						}
					}
				}
			}
		}
	}
}

func TestCodexViewportInput(t *testing.T) {
	m := benchmarkViewModel(t,"dungeon",40,24)
	m.State = StateInfoBook
	m.CodexTab = 4
	limit := m.secondaryMaxScroll()
	if limit == 0 { t.Fatal("crafts tab should scroll") }
	m.StatsScroll = limit+20
	next,_ := m.Update(tea.KeyMsg{Type:tea.KeyUp})
	m = next.(Model)
	if m.StatsScroll!=limit-1 { t.Fatal("up did not move from clamped end") }
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyPgDown})
	m = next.(Model)
	if m.StatsScroll!=limit { t.Fatal("page down passed end") }
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyTab})
	m = next.(Model)
	if m.CodexTab!=5 || m.StatsScroll!=0 { t.Fatal("tab navigation failed") }
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyRunes,Runes:[]rune{'7'}})
	m = next.(Model)
	if m.CodexTab!=6 || m.StatsScroll!=0 { t.Fatal("numeric tab navigation failed") }
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyEsc})
	if next.(Model).State!=StatePlaying { t.Fatal("exit failed") }
}
