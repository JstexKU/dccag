package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestJournalGroupsOnlyIdenticalConsecutiveEvents(t *testing.T) {
	m := Model{Lang: LangEN}
	add := func(amount int) { m.addEvent(logGold, "town.log.market_sold", amount) }
	add(37)
	add(37)
	add(40)
	add(37)
	m.Lang = LangRU
	add(37)
	add(37)
	groups := journalGroups(m.Logs, -1, len(m.Logs))
	if len(groups) != 4 || groups[0].count != 2 || groups[1].count != 1 ||
		groups[2].count != 1 || groups[3].count != 2 || len(m.Logs) != 6 {
		t.Fatalf("incorrect grouping: %+v", groups)
	}
	if !strings.Contains(groups[0].text(), "[Town] x2") || !strings.Contains(groups[3].text(), "[Город] x2") {
		t.Fatal("grouping changed event language or category")
	}
	if m.Logs[0].Args[0] != 37 || m.Logs[2].Args[0] != 40 {
		t.Fatal("grouping changed amounts")
	}
}

func TestJournalKeepsReadingAnchorWhileEventsAppend(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.Logs = nil
	m.Lang, m.ManualMode = LangEN, true
	m.addLog("FIRST retained entry")
	press(&m, "g")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyHome})
	m = next.(Model)
	// Even Home on a single entry enters history-reading mode.
	m.addLog("SECOND incoming entry")
	m.addLog("SECOND incoming entry")
	if frame := stripANSI(m.View()); !strings.Contains(frame, "+2 [End]") ||
		!strings.Contains(frame, "FIRST") || strings.Contains(frame, "SECOND") {
		t.Fatalf("events replaced the anchored view: %q", frame)
	}
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	m = next.(Model)
	if m.logAnchor() != 1 || !strings.Contains(m.View(), "FIRST") {
		t.Fatal("resize changed the reading anchor")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m = next.(Model)
	if m.LogReading || m.LogScroll != 0 || !strings.Contains(stripANSI(m.View()), "x2 SECOND") {
		t.Fatal("End did not return to the newest grouped events")
	}
	pos := m.PartyPos
	press(&m, "right")
	if m.PartyPos != pos || !m.LogOverview {
		t.Fatal("reading surface accepted movement")
	}
	press(&m, "esc")
	if m.LogOverview {
		t.Fatal("Escape did not close the journal")
	}
}

func TestJournalLongEventsAndRetention(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.Logs = nil
	for i := range 100 {
		m.addLog(fmt.Sprintf("Event %03d", i))
	}
	press(&m, "g")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyHome})
	m = next.(Model)
	m.addLog("Event 100")
	if m.logAnchor() != 1 || !strings.Contains(m.View(), "Event 001") || len(m.Logs) != 100 {
		t.Fatal("retention did not clamp to oldest available event")
	}
	m.Logs = nil
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m = next.(Model)
	// A single very long unbroken token must remain readable in pieces.
	const count = 1200
	m.addLog("START " + strings.Repeat("z", count) + " FINAL")
	rows, _ := m.journalRows(40)
	var visible string
	for _, row := range rows {
		if terminalCellWidth(row.text) > 40 {
			t.Fatalf("overlong wrapped row: %q", row.text)
		}
		visible += row.text
	}
	if strings.Count(visible, "z") != count || len(rows) <= 22 {
		t.Fatal("long event lost content")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyHome})
	m = next.(Model)
	if !strings.Contains(m.View(), "START") || strings.Contains(m.View(), "FINAL") {
		t.Fatal("Home did not reveal the beginning of the long event")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m = next.(Model)
	if !strings.Contains(m.View(), "FINAL") {
		t.Fatal("End did not reveal the end of the long event")
	}
}

func TestJournalFrameFitsAcrossLayoutsAndLanguages(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.LogOverview = true
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		m.addEvent(logHeal, "ctl.guard", "Александра")
		m.addEvent(logGold, "town.log.market_sold", 37)
		m.addEvent(logGold, "town.log.market_sold", 37)
	}
	for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
		m.Theme = theme
		for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
			m.Symbols = symbols
			for _, lang := range SupportedLanguages {
				m.Lang = lang
				for _, size := range [][2]int{{40, 24}, {60, 80}, {80, 24}, {120, 40}} {
					m.TermWidth, m.TermHeight = size[0], size[1]
					frame := m.View()
					lines := strings.Split(frame, "\n")
					if len(lines) != size[1] {
						t.Fatalf("%s/%s/%v: wrong frame height", lang, symbols, size)
					}
					for _, row := range lines {
						if terminalCellWidth(row) > size[0] {
							t.Fatalf("%s/%s/%v: oversized row %q", lang, symbols, size, row)
						}
					}
					for _, text := range []string{"[G/Esc]", "[Home/End]", "[Q]", "x2"} {
						if !strings.Contains(stripANSI(frame), text) {
							t.Fatalf("%s/%s/%v: missing %q", lang, symbols, size, text)
						}
					}
					if symbols == SymbolASCII {
						assertASCIIGraphics(t, "journal", frame)
					}
				}
			}
		}
	}
}

func TestJournalRepeatedEventCannotCrossReadingAnchor(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 40, 24)
	m.Logs = nil
	m.addLog("Repeated")
	m.addLog("Repeated")
	press(&m, "g")
	m.LogReading = true
	m.addLog("Repeated")
	m.addLog("Repeated")
	frame := stripANSI(m.View())
	if !strings.Contains(frame, "x2 Repeated") || strings.Contains(frame, "x4") || !strings.Contains(frame, "+2 [End]") {
		t.Fatalf("repeated events crossed the reading anchor: %q", frame)
	}
	press(&m, "end")
	if !strings.Contains(stripANSI(m.View()), "x4 Repeated") || len(m.Logs) != 4 {
		t.Fatal("returning to latest did not regroup identical events")
	}
}


func TestJournalPictogramsBeforeLayout(t *testing.T) {
	m := benchmarkViewModel(t, "dungeon", 120, 40)
	m.Logs = nil
	const raw = "🏃 Бег 🛡️ Броня ⚔️ Удар 💀 Победа"
	m.addLog(raw)
	for _, symbols := range []SymbolProfile{SymbolUnicode, SymbolASCII} {
		m.Symbols = symbols
		for _, width := range []int{38, 78, 118} {
			rows, _ := m.journalRows(width)
			var joined string
			for _, row := range rows {
				joined += row.text + " "
			}
			for _, word := range []string{"R Бег", "D Броня", "S Удар", "X Победа"} {
				if !strings.Contains(joined, word) && width == 118 {
					t.Fatalf("missing journal text %q in %q", word, joined)
				}
			}
			frame := stripANSI(m.applySymbolProfile(m.renderLogBox(width, 8)))
			for _, row := range strings.Split(frame, "\n") {
				if terminalCellWidth(row) != width+2 {
					t.Fatalf("wrong journal row width: %q", row)
				}
				if strings.ContainsAny(row, "🏃🛡⚔💀\ufe0f\ufe0e") {
					t.Fatalf("variable-width pictogram remains: %q", row)
				}
			}
		}
	}
	if m.Logs[0].text() != raw {
		t.Fatal("presentation modified stored event")
	}
}
