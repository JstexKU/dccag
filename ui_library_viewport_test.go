package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestLibraryViewportGeometry(t *testing.T) {
	m := benchmarkViewModel(t,"dungeon",120,40)
	m.State = StateLibrary
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	for _,profile := range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _,theme := range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
			m.Theme = theme
			for _,lang := range SupportedLanguages {
				m.Lang=lang
				for _,symbols := range []SymbolProfile{SymbolUnicode,SymbolASCII} {
					m.Symbols=symbols
					for cat:=LoreCatMastery;cat<=LoreCatBestiary;cat++ {
						volumes:=GetVolumesByCategory(cat)
						if len(volumes)==0 { continue }
						m.Legacy.UnlockedLore=NewUnlockedLoreStore()
						last:=len(volumes)-1
						m.Legacy.UnlockedLore.Unlock(volumes[last].ID)
						for _,size:=range [][2]int{{40,24},{60,30},{80,24},{89,24},{90,24},{120,40},{60,80}} {
							m.TermWidth,m.TermHeight=size[0],size[1]
							p:=planLibraryViewport(size[0],size[1])
							for _,focus:=range []bool{false,true} {
								m.LibraryState=LibraryState{ActiveCategory:cat,Cursor:last,ViewingDetails:focus}
								limit:=m.libraryTextLimit(p,volumes)
								for _,scroll:=range []int{0,limit+20} {
									m.LibraryState.TextScrollY=scroll
									before,state:=fingerprint(m),m.LibraryState
									frame:=m.View()
									label:=fmt.Sprintf("%v/%s/%s/%s/%d/%v/%v/%d",profile,theme,lang,symbols,cat,size,focus,scroll)
									if lipgloss.Width(frame)!=size[0] || lipgloss.Height(frame)!=size[1] { t.Errorf("%s: frame %dx%d",label,lipgloss.Width(frame),lipgloss.Height(frame));continue }
									rows:=strings.Split(stripANSI(frame),"\n")
									for _,row:=range rows { if terminalCellWidth(row)!=size[0] { t.Errorf("%s: wrong row width",label) } }
									if !strings.Contains(rows[2],libraryCategoryNames(lang)[int(cat)]) { t.Errorf("%s: category missing",label) }
									footer:=strings.Join(rows[len(rows)-2:],"\n")
									for _,key:=range []string{"1..6/Tab","PgUp","PgDn","Enter","Esc/B","[L]","[Q]"} {
										if !strings.Contains(footer,key) { t.Errorf("%s: missing %s",label,key) }
									}
									if p.split || !focus {
										list:=m.libraryList(p,volumes)
										found:=false
										for _,row:=range list[1:] { if strings.HasPrefix(stripANSI(row),"▶ ") { found=true } }
										if !found { t.Errorf("%s: selected volume missing",label) }
									}
									if p.split || focus {
										body:=m.libraryReadingRows(p.readW,volumes)
										start:=min(scroll,limit)
										expected:=strings.Split(normalizeLines(strings.Join(body[start:min(len(body),start+p.pageSize())],"\n"),p.readW,p.pageSize()),"\n")
										for j,row:=range expected {
											got:=rows[4+j]
											if p.split {
												// The pane separator is fixed at a terminal-cell boundary.
												raw:=strings.SplitN(got,m.applySymbolProfile(" │ "),2)
												if len(raw)!=2 { t.Fatalf("%s: separator missing",label) }
												got=raw[1]
											}
											if strings.TrimSpace(got)!=strings.TrimSpace(stripANSI(m.applySymbolProfile(row))) { t.Errorf("%s: reading row %d mismatch",label,j) }
										}
									}
									if m.LibraryState!=state || fingerprint(m)!=before || m.Legacy.UnlockedLore.TotalUnlocked()!=1 { t.Fatal("View changed library or game state") }
								}
							}
						}
					}
				}
			}
		}
	}
}

func TestLibraryViewportInput(t *testing.T) {
	m:=benchmarkViewModel(t,"dungeon",40,24)
	m.State=StateLibrary
	volumes:=GetVolumesByCategory(LoreCatMastery)
	m.Legacy.UnlockedLore=NewUnlockedLoreStore()
	m.Legacy.UnlockedLore.Unlock(volumes[0].ID)
	m.LibraryState=LibraryState{ActiveCategory:LoreCatMastery,ViewingDetails:true}
	p:=planLibraryViewport(40,24)
	limit:=m.libraryTextLimit(p,volumes)
	m.LibraryState.TextScrollY=limit+100
	next,_:=m.Update(tea.KeyMsg{Type:tea.KeyUp})
	m=next.(Model)
	if m.LibraryState.TextScrollY!=max(0,limit-1) { t.Fatal("up from clamped end failed") }
	next,_=m.Update(tea.KeyMsg{Type:tea.KeyPgDown})
	m=next.(Model)
	if m.LibraryState.TextScrollY!=limit { t.Fatal("page down exceeded end") }
	before:=m.LibraryState
	next,_=m.Update(tea.WindowSizeMsg{Width:120,Height:40})
	m=next.(Model)
	if m.LibraryState!=before { t.Fatal("resize changed focus or scroll") }
	next,_=m.Update(tea.KeyMsg{Type:tea.KeyEsc})
	m=next.(Model)
	if m.LibraryState.ViewingDetails || m.State!=StateLibrary { t.Fatal("reading exit failed") }
	m.TermWidth,m.TermHeight=40,24
	m.LibraryState.Cursor=len(volumes)-2
	next,_=m.Update(tea.KeyMsg{Type:tea.KeyDown})
	m=next.(Model)
	if m.LibraryState.Cursor!=len(volumes)-1 || m.LibraryState.ScrollOffset!=max(0,len(volumes)-p.pageSize()) { t.Fatal("list input uses wrong page size") }
	m.LibraryState.Cursor=1
	if strings.Contains(stripANSI(strings.Join(m.libraryReadingRows(p.readW,volumes),"\n")),T(m.Lang,volumes[1].TitleKey)) { t.Fatal("locked volume title leaked") }
	next,_=m.Update(tea.KeyMsg{Type:tea.KeyEsc})
	if next.(Model).State!=StatePlaying { t.Fatal("library exit failed") }
}

func TestLibraryReadingSurvivesLanguageChange(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.State, m.Lang = StateLibrary, LangEN
	m.LibraryState = LibraryState{ActiveCategory: LoreCatMastery}
	volumes := m.libraryVolumes()
	volume := volumes[0]
	m.Legacy.UnlockedLore.Unlock(volume.ID)

	press(&m, "enter")
	before := m.LibraryState
	if !before.ViewingDetails {
		t.Fatal("Enter did not open the volume")
	}

	press(&m, "l")
	if m.Lang != NextLanguage(LangEN) || m.LibraryState != before {
		t.Fatal("changing language lost the open volume")
	}
	resizeTransaction(&m, 120, 40)
	if !strings.Contains(stripANSI(m.View()), T(m.Lang, volume.TitleKey)) {
		t.Fatal("translated volume title is missing after resizing")
	}
	press(&m, "esc")
	if m.State != StateLibrary || m.LibraryState.ViewingDetails {
		t.Fatal("Escape did not return to the volume list")
	}
}

func TestLibraryLanguageRetainsReadingProgress(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.State, m.Lang = StateLibrary, LangEN
	m.LibraryState = LibraryState{ActiveCategory: LoreCatMastery}
	volumes := m.libraryVolumes()
	m.Legacy.UnlockedLore.Unlock(volumes[0].ID)
	key := volumes[0].ContentKey
	for i, dict := range []map[string]string{dictEN, dictBE, dictRU} {
		original := dict[key]
		t.Cleanup(func() { dict[key] = original })
		dict[key] = strings.Repeat(original+" ", 4+i)
	}
	press(&m, "enter")

	pane := planLibraryViewport(m.TermWidth, m.TermHeight)
	for range 3 {
		oldLimit := m.libraryTextLimit(pane, volumes)
		if oldLimit < 2 {
			t.Fatalf("volume is too short to test scrolling in %v", m.Lang)
		}
		for range oldLimit / 2 {
			press(&m, "down")
		}
		start := m.LibraryState.TextScrollY
		nextLang := NextLanguage(m.Lang)
		press(&m, "l")
		newLimit := m.libraryTextLimit(pane, volumes)
		delta := m.LibraryState.TextScrollY*oldLimit - start*newLimit
		if m.Lang != nextLang || !m.LibraryState.ViewingDetails || m.LibraryState.Cursor != 0 ||
			start == 0 || delta < -oldLimit/2 || delta > oldLimit/2 {
			t.Fatalf("reading progress changed from %d/%d to %d/%d in %v", start, oldLimit, m.LibraryState.TextScrollY, newLimit, m.Lang)
		}
		for range newLimit {
			press(&m, "down")
		}
		press(&m, "l")
		if m.LibraryState.TextScrollY != m.libraryTextLimit(pane, volumes) {
			t.Fatal("changing language from the end of the book moved away from the end")
		}
		for range m.LibraryState.TextScrollY {
			press(&m, "up")
		}
		press(&m, "l")
		if m.LibraryState.TextScrollY != 0 {
			t.Fatal("changing language from the start moved away from the start")
		}
	}
}
