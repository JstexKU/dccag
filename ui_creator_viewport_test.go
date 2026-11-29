package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCreatorViewportKeepsFocusedFieldAndControlsVisible(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.openCreator()
	for i := range m.Creator.Slots {
		m.Creator.Slots[i] = defaultBlueprint()
		m.Creator.Slots[i].Name = strings.Repeat("漢", creatorNameMax)
	}
	m.Creator.Draft = m.Creator.Slots[0]

	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, size := range [][2]int{{40, 24}, {60, 24}, {80, 30}, {120, 40}} {
			next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m = next.(Model)
			for range creatorRows {
				before := m.Creator
				frame := stripANSI(m.renderCreatorScreen())
				lines := strings.Split(frame, "\n")
				if len(lines) != size[1] {
					t.Fatalf("%v %v row %d: height = %d", lang, size, before.Row, len(lines))
				}
				markers := 0
				for _, line := range lines {
					if terminalCellWidth(line) != size[0] {
						t.Fatalf("%v %v row %d: invalid width for %q", lang, size, before.Row, line)
					}
					if strings.HasPrefix(line, "║  ▶ ") {
						markers++
					}
				}
				if markers != 1 || !strings.Contains(frame, "[Esc]") || !strings.Contains(frame, "[PgUp/PgDn]") {
					t.Fatalf("%v %v row %d: missing focus or controls", lang, size, before.Row)
				}
				if before.Row == rowName && !strings.Contains(frame, creatorNameField(before.Draft.Name, true)) {
					t.Fatalf("%v %v: missing intact name field", lang, size)
				}
				if m.Creator != before {
					t.Fatal("render changed the draft")
				}
				next, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
				m = next.(Model)
				if m.Creator.Row != (before.Row+1)%creatorRows {
					t.Fatal("navigation changed")
				}
			}
		}
	}
}
