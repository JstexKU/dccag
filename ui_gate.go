package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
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
	st := m.GateState
	innerW := max(34, viewW)
	var sb strings.Builder

	title := m.themeStyles().Gold.Render("🕳 " + T(m.Lang, "town.gate"))
	sb.WriteString(fmt.Sprintf("%s  |  %s\n", title, m.themeStyles().Subtle.Render(T(m.Lang, "gate.deepest", max(1, m.MaxFloor)))))

	if m.ManualMode {
		key := "gate.controls"
		if st.Mode == gateModeFloors {
			key = "gate.controls_floors"
		}
		sb.WriteString(m.themeStyles().Subtle.Render(shortenItemName(T(m.Lang, key), innerW)) + "\n")
	} else {
		sb.WriteString(m.renderAutoBanner(st.ActionSummary, innerW) + "\n")
	}
	sb.WriteString(m.themeStyles().Subtle.Render(strings.Repeat("─", innerW)) + "\n")

	if st.Mode == gateModeMain {
		sb.WriteString(m.gateOption(0, st.Cursor == 0, true,
			T(m.Lang, "gate.opt.continue", max(1, m.MaxFloor), recommendedLevel(max(1, m.MaxFloor)))) + "\n")
		sb.WriteString(m.gateOption(1, st.Cursor == 1, len(st.Floors) > 0, T(m.Lang, "gate.opt.training")) + "\n")
		if len(st.Floors) == 0 {
			sb.WriteString(m.themeStyles().Subtle.Render("    "+T(m.Lang, "gate.no_floors")) + "\n")
		}
	} else {
		sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "gate.pick_floor")) + "\n")
		visible := max(3, viewH-12)
		from := clampInt(st.FloorCursor-visible/2, 0, max(0, len(st.Floors)-visible))
		for i := from; i < len(st.Floors) && i < from+visible; i++ {
			fi := st.Floors[i]
			marker := "  "
			style := m.themeStyles().Subtle
			if i == st.FloorCursor {
				marker = m.themeStyles().Accent.Render("▶ ")
				style = m.townThemeStyles().RowText.Bold(true)
			}
			line := T(m.Lang, "gate.floor_row", fi.Floor, T(m.Lang, "biome."+string(fi.Biome)), fi.RecLevel, fi.Packs, fi.Explored)
			sb.WriteString(marker + style.Render(shortenItemName(line, innerW-4)) + "\n")
		}
	}

	// Готовность отряда: уровень каждого бойца против рекомендуемого для самого глубокого этажа.
	rec := recommendedLevel(max(1, m.MaxFloor))
	sb.WriteString("\n" + lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "gate.party_ready", rec)) + "\n")
	for _, h := range m.Party {
		if h.IsDead {
			continue
		}
		sb.WriteString(fmt.Sprintf("  %s %s%s\n", padRight(shortenItemName(h.FullName(m.Lang), 22), 22),
			m.themeStyles().Subtle.Render(fmt.Sprintf("%s.%d", T(m.Lang, "ui.level_short"), h.Level)), m.weakMark(h)))
	}
	if st.Plan.Training && m.ManualMode {
		sb.WriteString("\n" + m.themeStyles().Heal.Render("✓ "+T(m.Lang, st.Plan.Reason, st.Plan.Args...)) + "\n")
	}
	return padTownLines(sb.String(), viewW, viewH)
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
func (m Model) usesGateFloorPicker() bool {
	return m.manualTownService() && m.TownPhase == TownPhaseDepart &&
		m.GateState.Mode == gateModeFloors && len(m.GateState.Floors) > 0
}

func (m Model) gateFloorPickerChoice(width, height int) townTransactionPlan {
	return m.planTownTransactionChoice(width, max(0, height-1))
}

func (m Model) renderGateFloorPicker(viewW, viewH int) string {
	st, s := m.GateState, m.themeStyles()
	selected := st.Floors[clampInt(st.FloorCursor, 0, len(st.Floors)-1)]
	rec := selected.RecLevel
	choice := m.gateFloorPickerChoice(viewW, viewH)
	header := append(choice.lines, wrapScrollableRows([]string{
		T(m.Lang, "gate.deepest", max(1, m.MaxFloor)),
		s.Accent.Render(T(m.Lang, "gate.pick_floor")),
		T(m.Lang, "gate.floor_row", selected.Floor, T(m.Lang, "biome."+string(selected.Biome)), rec, selected.Packs, selected.Explored),
	}, viewW)...)

	readiness := []string{""}
	readiness = append(readiness, wrapScrollableRows([]string{s.Gold.Render(T(m.Lang, "gate.party_ready", rec))}, viewW)...)
	for _, h := range m.Party {
		if h.IsDead || h.LostInAbyss {
			continue
		}
		mark := ""
		if h.ExpElixirPct > 0 {
			mark += " 📚"
		}
		if rec-h.Level >= max(1, m.Tactics.TrainingGap) {
			mark += " ⚠"
		}
		value := fmt.Sprintf(" %s.%d%s", T(m.Lang, "ui.level_short"), h.Level, mark)
		readiness = append(readiness, truncatePlain("  "+h.FullName(m.Lang), max(1, viewW-terminalCellWidth(value)))+s.StatText.Render(value))
	}

	visible := max(1, viewH-len(header)-len(readiness)-1)
	from := clampInt(st.FloorCursor-visible/2, 0, max(0, len(st.Floors)-visible))
	body := header
	for i := from; i < min(len(st.Floors), from+visible); i++ {
		fi := st.Floors[i]
		label := fmt.Sprintf("%d · %s", fi.Floor, T(m.Lang, "biome."+string(fi.Biome)))
		mark := "  "
		if i == st.FloorCursor {
			mark = s.Accent.Render("▶ ")
		}
		body = append(body, mark+truncatePlain(label, max(1, viewW-2)))
	}
	body = append(body, readiness...)
	controls := s.StatText.Render("[↑/↓] [Esc] [L][M][Q]")
	return normalizeLines(strings.Join(body, "\n"), viewW, viewH-1) + "\n" + padRightTruncate(controls, viewW)
}
