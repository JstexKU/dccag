package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
	var sb strings.Builder

	header := m.themeStyles().Gold.Render(T(m.Lang, "tactics.title") + " [T]")
	sb.WriteString(header + "\n")
	sb.WriteString(m.themeStyles().Subtle.Render(T(m.Lang, "tactics.subtitle")) + "\n\n")

	showDesc := m.TermHeight >= 26
	for i := 0; i < tacticsCount; i++ {
		label := T(m.Lang, tacticRanges[i].labelKey)
		line := fmt.Sprintf("%-34s %s", label, m.Tactics.displayThemed(i, m.Lang, m.themeStyles()))
		if i == m.TacticsSel {
			sb.WriteString(m.themeStyles().Accent.Render("▶ ") + line + "\n")
		} else {
			sb.WriteString("  " + line + "\n")
		}
		if showDesc {
			sb.WriteString("    " + m.themeStyles().Subtle.Render(T(m.Lang, tacticRanges[i].descKey)) + "\n")
		}
	}

	sb.WriteString("\n" + m.themeStyles().Subtle.Render(T(m.Lang, "tactics.controls")))

	box := m.themeStyles().StatsBox.Width(max(40, m.TermWidth-4)).Render(sb.String())
	return lipgloss.Place(m.TermWidth, m.TermHeight, lipgloss.Center, lipgloss.Center, box)
}
