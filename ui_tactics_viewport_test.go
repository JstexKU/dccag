package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestTacticsViewportKeepsSelectionAndControlsVisible(t *testing.T) {
	for _, lang := range SupportedLanguages {
		for _, size := range [][2]int{{40, 24}, {41, 25}, {80, 24}, {120, 40}} {
			t.Run(fmt.Sprintf("%v/%dx%d", lang, size[0], size[1]), func(t *testing.T) {
				m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
				m.State, m.Lang = StateTactics, lang
				m.TermWidth, m.TermHeight = size[0], size[1]
				for i := 0; i < tacticsCount; i++ {
					before := m.Tactics
					lines := strings.Split(m.View(), "\n")
					if len(lines) != size[1] {
						t.Fatalf("height = %d, want %d", len(lines), size[1])
					}
					selectedRows := 0
					for _, line := range lines {
						if width := terminalCellWidth(line); width != size[0] {
							t.Fatalf("width = %d, want %d", width, size[0])
						}
						if strings.HasPrefix(stripANSI(line), "║  ▶ ") {
							selectedRows++
							if value := stripANSI(before.display(i, lang)); !strings.Contains(stripANSI(line), value) {
								t.Fatalf("selection %d is missing its value %q", i, value)
							}
						}
					}
					if selectedRows != 1 {
						t.Fatalf("selection %d has %d visible markers", i, selectedRows)
					}
					plain := stripANSI(strings.Join(lines, "\n"))
					width, _ := m.scrollFrameSize(0)
					for _, row := range wordWrap(T(lang, tacticRanges[i].descKey), width) {
						if !strings.Contains(plain, row) {
							t.Fatalf("selection %d is missing description row %q", i, row)
						}
					}
					for _, key := range []string{"[↑/↓]", "[←/→/Enter]", "[T/Esc]", "[L]", "[Q]"} {
						if !strings.Contains(plain, key) {
							t.Fatalf("missing control %s", key)
						}
					}
					if m.Tactics != before || m.TacticsSel != i {
						t.Fatal("render changed tactics state")
					}
					next, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
					m = next.(Model)
				}
				if m.TacticsSel != 0 {
					t.Fatalf("selection did not wrap: %d", m.TacticsSel)
				}
			})
		}
	}
}
