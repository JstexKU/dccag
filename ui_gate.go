package main

import (
	"fmt"
	"strings"
)

// handleGateKey обрабатывает клавиши карточки Врат. Второе значение — «клавиша обработана».
func (m *Model) handleGateKey(key string) bool {
	st := &m.GateState
	switch key {
	case "up", "k":
		if st.Mode == gateModeMain {
			st.Cursor = (st.Cursor + 1) % 2
		} else if n := len(st.Floors); n > 0 {
			st.FloorCursor = (st.FloorCursor + n - 1) % n
		}
		return true
	case "down", "j":
		if st.Mode == gateModeMain {
			st.Cursor = (st.Cursor + 1) % 2
		} else if n := len(st.Floors); n > 0 {
			st.FloorCursor = (st.FloorCursor + 1) % n
		}
		return true
	case "1":
		if st.Mode == gateModeMain {
			st.Cursor = 0
			m.gateConfirm()
			return true
		}
	case "2":
		if st.Mode == gateModeMain {
			st.Cursor = 1
			m.gateConfirm()
			return true
		}
	case "enter", " ":
		m.gateConfirm()
		return true
	case "esc":
		if st.Mode == gateModeFloors {
			st.Mode = gateModeMain
			return true
		}
	}
	return false
}

// weakMark — пометка бойца, отстающего от рекомендуемого уровня.
func (m Model) weakMark(h *Hero) string {
	mark := ""
	if h.ExpElixirPct > 0 {
		mark = m.themeStyles().Accent.Render(" 📚") // действует Эликсир Усердия
	}
	for _, w := range m.weakHeroes() {
		if w == h {
			return mark + m.themeStyles().Danger.Render(" ⚠")
		}
	}
	return mark
}

func (m Model) renderGateScreen(viewW, viewH int) string {
	st, s := m.GateState, m.themeStyles()
	if viewW <= 0 || viewH <= 0 {
		return ""
	}
	title := s.Gold.Render(T(m.Lang, "town.gate")) + " | " + T(m.Lang, "gate.deepest", max(1, m.MaxFloor))
	header := []string{title}
	floor := max(1, m.MaxFloor)
	rec := recommendedLevel(floor)
	var selected GateFloorInfo
	if st.Mode == gateModeFloors && len(st.Floors) > 0 {
		selected = st.Floors[clampInt(st.FloorCursor, 0, len(st.Floors)-1)]
		rec = selected.RecLevel
	} else if !m.ManualMode && st.Plan.Floor > 0 {
		rec = recommendedLevel(st.Plan.Floor)
	}

	var readiness []string
	readiness = append(readiness, "", s.Gold.Render(T(m.Lang, "gate.party_ready", rec)))
	for _, h := range m.Party {
		if h.IsDead {
			continue
		}
		mark := ""
		if h.ExpElixirPct > 0 {
			mark += " 📚"
		}
		if h.Level <= max(1, rec-max(1, m.Tactics.TrainingGap)) && h.Level < rec {
			mark += " ⚠"
		}
		value := fmt.Sprintf(" %s.%d%s", T(m.Lang, "ui.level_short"), h.Level, mark)
		readiness = append(readiness, truncatePlain("  "+h.FullName(m.Lang), max(1, viewW-terminalCellWidth(value)))+s.StatText.Render(value))
	}
	var controls []string
	if m.ManualMode {
		if st.Mode == gateModeFloors {
			controls = []string{"[↑/↓] [Enter] [Esc] [Q]"}
		} else {
			controls = []string{"[↑/↓] [1/2/Enter] [Esc] [Q]"}
		}
	} else {
		controls = []string{m.renderAutoBanner(st.ActionSummary, viewW), "[M] [Q]"}
	}
	var options []string
	if st.Mode == gateModeFloors && len(st.Floors) > 0 {
		header = append(header, s.Accent.Render(T(m.Lang, "gate.pick_floor")))
		header = append(header, wrapScrollableRows([]string{T(m.Lang, "gate.floor_row", selected.Floor,
			T(m.Lang, "biome."+string(selected.Biome)), selected.RecLevel, selected.Packs, selected.Explored)}, viewW)...)
		visible := max(1, viewH-len(header)-len(readiness)-len(controls))
		from := clampInt(st.FloorCursor-visible/2, 0, max(0, len(st.Floors)-visible))
		for i := from; i < min(len(st.Floors), from+visible); i++ {
			fi := st.Floors[i]
			label := fmt.Sprintf("%d · %s", fi.Floor, T(m.Lang, "biome."+string(fi.Biome)))
			mark := "  "
			if i == st.FloorCursor {
				mark = s.Accent.Render("▶ ")
			}
			options = append(options, mark+truncatePlain(label, max(1, viewW-2)))
		}
	} else {
		options = wrapScrollableRows([]string{
			m.gateOption(0, st.Cursor == 0, true, T(m.Lang, "gate.opt.continue", floor, recommendedLevel(floor))),
			m.gateOption(1, st.Cursor == 1, len(st.Floors) > 0, T(m.Lang, "gate.opt.training")),
		}, viewW)
		if len(st.Floors) == 0 {
			options = append(options, wrapScrollableRows([]string{T(m.Lang, "gate.no_floors")}, viewW)...)
		}
	}
	body := append(append(header, options...), readiness...)
	visible := max(0, viewH-len(controls))
	return normalizeLines(strings.Join(body, "\n"), viewW, visible) + "\n" +
		normalizeLines(strings.Join(controls, "\n"), viewW, len(controls))
}

func (m Model) gateOption(idx int, selected, enabled bool, text string) string {
	marker := "  "
	style := m.townThemeStyles().RowText
	if selected {
		marker = m.themeStyles().Accent.Render("▶ ")
		style = style.Bold(true).Underline(true)
	}
	if !enabled {
		style = m.themeStyles().Subtle
	}
	return fmt.Sprintf("%s[%d] %s", marker, idx+1, style.Render(text))
}
