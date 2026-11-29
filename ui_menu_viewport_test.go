package main

import (
	"strings"
	"testing"
)

func TestMenuViewportAtLayoutBoundaries(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State = StateMenu
	bp := defaultBlueprint()
	bp.Name = strings.Repeat("漢", creatorNameMax)
	m.Blueprint = &bp
	m.Companions = []HeroBlueprint{bp, bp, bp, bp}

	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, size := range [][2]int{{40, 24}, {65, 24}, {66, 24}, {119, 28}, {120, 27}, {120, 28}, {160, 50}} {
			m.TermWidth, m.TermHeight = size[0], size[1]
			for _, confirm := range []bool{false, true} {
				m.MenuConfirmRemove = confirm
				frame := stripANSI(m.renderMenuScreen())
				lines := strings.Split(frame, "\n")
				if len(lines) != size[1] {
					t.Fatalf("%v %v: height = %d", lang, size, len(lines))
				}
				for _, line := range lines {
					if terminalCellWidth(line) != size[0] {
						t.Fatalf("%v %v: invalid width for %q", lang, size, line)
					}
				}
				startKey := "menu.start.compact"
				if size[0] >= 120 && size[1] >= 28 {
					startKey = "menu.start_now"
				} else if size[0] >= 66 {
					startKey = "menu.start.medium"
				}
				startShortcut, _, _ := strings.Cut(T(lang, startKey), "]")
				for _, text := range []string{startShortcut + "]", "[Q]", "[X]", "[L]", bp.Name} {
					if !strings.Contains(frame, text) {
						t.Fatalf("%v %v: missing %q", lang, size, text)
					}
				}
				if !confirm && !strings.Contains(frame, "[C]") {
					t.Fatalf("%v %v: edit shortcut missing", lang, size)
				}
			}
		}
	}
}
