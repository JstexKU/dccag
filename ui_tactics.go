package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (t Tactics) display(i int, lang Language) string {
	return t.displayThemed(i, lang, &classicStyles)
}

func (t Tactics) displayThemed(i int, lang Language, styles *ThemeStyles) string {
	r := tacticRanges[i]
	v := t.value(i)
	switch {
	case r.isBool:
		if v == 1 {
			return styles.Heal.Render("[" + T(lang, "tactics.on") + "]")
		}
		return styles.Subtle.Render("[" + T(lang, "tactics.off") + "]")
	case r.isPct:
		return fmt.Sprintf("◀ %d%% ▶", v)
	}
	return fmt.Sprintf("◀ %d ▶", v)
}

// handleTacticsKey обрабатывает клавиши экрана тактики. Второе значение — «клавиша обработана».
func (m *Model) handleTacticsKey(key string) (tea.Cmd, bool) {
	switch key {
	case "up", "k":
		m.TacticsSel = (m.TacticsSel + tacticsCount - 1) % tacticsCount
		return nil, true
	case "down", "j":
		m.TacticsSel = (m.TacticsSel + 1) % tacticsCount
		return nil, true
	case "left", "h":
		m.Tactics.adjust(m.TacticsSel, -1)
		return nil, true
	case "right", "enter", " ":
		m.Tactics.adjust(m.TacticsSel, +1)
		return nil, true
	case "t", "esc":
		m.State = StatePlaying
		return m.restartTicks(m.SpeedMs), true
	}
	return nil, false
}

func (m Model) renderTacticsScreen() string {
	styles := m.themeStyles()
	width, _ := m.scrollFrameSize(0)
	selected := max(0, min(m.TacticsSel, tacticsCount-1))
	header := []string{styles.Gold.Render(T(m.Lang, "tactics.title") + " [T]")}
	header = append(header, wrapScrollableRows([]string{styles.Subtle.Render(T(m.Lang, "tactics.subtitle"))}, width)...)

	controls, ok := fitControlRows(T(m.Lang, "tactics.controls"), width)
	if !ok {
		controls = []string{"[↑/↓] [←/→/Enter]", "[T/Esc] [L] [Q]"}
	}
	footer := []string{""}
	setting := tacticRanges[selected]
	if !setting.isBool {
		unit := ""
		if setting.isPct {
			unit = "%"
		}
		footer[0] = styles.Subtle.Render(T(m.Lang, "tactics.range", setting.min, setting.max, unit, setting.step, unit))
	}
	for _, row := range wordWrap(T(m.Lang, setting.descKey), width) {
		footer = append(footer, styles.Subtle.Render(row))
	}
	for _, row := range controls {
		footer = append(footer, styles.Subtle.Render(row))
	}
	_, visible := m.scrollFrameSize(len(header) + len(footer))

	valueWidth := 0
	values := make([]string, tacticsCount)
	for i := range values {
		values[i] = m.Tactics.displayThemed(i, m.Lang, styles)
		valueWidth = max(valueWidth, terminalCellWidth(values[i]))
	}
	labelWidth := min(70, width-valueWidth-3)

	var rows []string
	var rowStarts []int
	var selectedStart, selectedEnd int
	for i, setting := range tacticRanges {
		rowStarts = append(rowStarts, len(rows))
		switch i {
		case 0, 3, 4, 7:
			key := map[int]string{0: "survival", 3: "healing", 4: "exploration", 7: "growth"}[i]
			rows = append(rows, styles.Gold.Render(T(m.Lang, "tactics.group."+key)))
		}
		marker := "  "
		if i == selected {
			marker = styles.Accent.Render("▶ ")
			selectedStart = len(rows)
		}
		label := T(m.Lang, setting.labelKey)
		value := values[i]
		for _, line := range wordWrap(label, labelWidth) {
			rows = append(rows, marker+padRight(line, labelWidth)+" "+value)
			marker, value = "  ", ""
		}
		if i == selected {
			selectedEnd = len(rows)
		}
	}

	start := focusedViewportStart(rowStarts, selectedStart, selectedEnd, visible)
	body := normalizeLines(strings.Join(rows[start:min(len(rows), start+visible)], "\n"), width, visible)
	content := strings.Join(header, "\n") + "\n" + body + "\n" + strings.Join(footer, "\n")
	return styles.StatsBox.Render(normalizeLines(content, width, len(header)+visible+len(footer)))
}
