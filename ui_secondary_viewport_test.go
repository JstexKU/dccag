package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestSecondaryViewportGeometry(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 120, 40)
	m.RestartCountdown = 17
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
					for _, screen := range []string{"armory", "stats", "defeat"} {
						m.State = StateArmory
						if screen == "stats" { m.State = StateStatsManual }
						if screen == "defeat" { m.State = StateDefeat }
						for _, size := range [][2]int{{40,24},{47,64},{48,64},{55,40},{56,40},{60,30},{80,24},{120,40},{160,50},{60,80}} {
							next, cmd := m.Update(tea.WindowSizeMsg{Width:size[0], Height:size[1]})
							m = next.(Model)
							if cmd != nil { t.Fatal("resize scheduled a command") }
							before := fingerprint(m)
							limit := m.secondaryMaxScroll()
							for _, scroll := range []int{0, limit, limit+30} {
								m.StatsScroll = scroll
								frame := m.View()
								label := fmt.Sprintf("%s/%v/%s/%s/%s/%v/%d", screen,profile,theme,lang,symbols,size,scroll)
								if lipgloss.Width(frame) != size[0] || lipgloss.Height(frame) != size[1] {
									t.Errorf("%s: frame %dx%d",label,lipgloss.Width(frame),lipgloss.Height(frame))
									continue
								}
								rows := strings.Split(stripANSI(frame), "\n")
								top, bottom, side, topEnd, bottomEnd := "╔","╚","║","╗","╝"
								if symbols == SymbolASCII { top,bottom,side,topEnd,bottomEnd = "+","+","|","+","+" }
								if !strings.HasPrefix(rows[0],top) || !strings.HasSuffix(rows[0],topEnd) ||
									!strings.HasPrefix(rows[len(rows)-1],bottom) || !strings.HasSuffix(rows[len(rows)-1],bottomEnd) {
									t.Errorf("%s: broken corners",label)
								}
								for _, row := range rows[1:len(rows)-1] {
									if terminalCellWidth(row)!=size[0] || !strings.HasPrefix(row,side) || !strings.HasSuffix(row,side) {
										t.Errorf("%s: broken row %q",label,row)
									}
								}
								style := m.themeStyles().StatsBox
								first := 1+style.GetPaddingTop()+1
								if screen == "defeat" {
									if !strings.Contains(rows[first], "17") { t.Errorf("%s: hidden countdown",label) }
								}
								width,visible := m.secondaryViewportSize()
								if screen != "armory" { first += len(m.statsHeader(width))-1 }
								body := m.secondaryBodyRows()
								start := min(scroll,limit)
								end := min(len(body),start+visible)
								want := strings.Split(normalizeLines(strings.Join(body[start:end],"\n"),width,visible),"\n")
								for j,row := range want {
									expected := strings.TrimSpace(stripANSI(m.applySymbolProfile(row)))
									actual := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(rows[first+j],side),side))
									if expected != actual { t.Errorf("%s: body row %d: %q != %q",label,j,actual,expected) }
								}
								footer := strings.Join(rows[first+visible:first+visible+2],"\n")
								keys := []string{"PgUp","PgDn","[Q]","[L]"}
								switch screen {
								case "armory": keys = append(keys,"[E/Esc]")
								case "stats": keys = append(keys,"[R]","[S/Esc]")
								case "defeat": keys = append(keys,"[R]")
								}
								for _, key := range keys {
									if !strings.Contains(footer,key) { t.Errorf("%s: lost %q",label,key) }
								}
								if fingerprint(m)!=before || m.StatsScroll!=scroll || m.RestartCountdown!=17 {
									t.Fatal("View changed simulation, countdown or scroll")
								}
							}
						}
					}
				}
			}
		}
	}
}

func TestSecondaryViewportLongHistoryAndInput(t *testing.T) {
	m := benchmarkViewModel(t,"dungeon",40,24)
	m.State = StateStatsManual
	for i:=0;i<520;i++ {
		m.Stats.FallenHeroes = append(m.Stats.FallenHeroes,FallenHeroRecord{FullName:fmt.Sprintf("Hero %d",i), Floor:i+1, Cause:"History marker"})
	}
	limit := m.secondaryMaxScroll()
	if limit <= 500 { t.Fatalf("history too short: %d",limit) }
	m.StatsScroll = limit-1
	next,_ := m.Update(tea.KeyMsg{Type:tea.KeyDown})
	m = next.(Model)
	if m.StatsScroll!=limit { t.Fatalf("down did not reach last row: %d/%d",m.StatsScroll,limit) }
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyPgDown})
	m = next.(Model)
	if m.StatsScroll!=limit { t.Fatal("scroll passed end") }
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyPgUp})
	m = next.(Model)
	if m.StatsScroll!=limit-6 { t.Fatal("page up failed") }
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyEsc})
	if next.(Model).State!=StatePlaying { t.Fatal("stats exit failed") }
	m.State = StateArmory
	m.StatsScroll = 0
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyPgDown})
	m = next.(Model)
	if m.StatsScroll!=min(6,m.secondaryMaxScroll()) { t.Fatal("armory page down failed") }
	next,_ = m.Update(tea.KeyMsg{Type:tea.KeyEsc})
	if next.(Model).State!=StatePlaying { t.Fatal("armory exit failed") }
}
