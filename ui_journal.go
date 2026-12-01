package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type journalGroup struct {
	entry logEntry
	count int
	end   int // one past the last raw event in the group
}

func journalGroups(entries []logEntry, split, limit int) []journalGroup {
	groups := make([]journalGroup, 0, min(limit, len(entries)))
	for end := len(entries); end > 0 && len(groups) < limit; {
		entry := entries[end-1]
		start := end - 1
		for start > 0 && start != split && sameJournalEntry(entries[start-1], entry) {
			start--
		}
		groups = append(groups, journalGroup{entry, end - start, end})
		end = start
	}
	slices.Reverse(groups)
	return groups
}

func sameJournalEntry(a, b logEntry) bool {
	return a.Tone == b.Tone && a.Language == b.Language && a.Key == b.Key &&
		a.Raw == b.Raw && reflect.DeepEqual(a.Args, b.Args)
}

func journalCategory(e logEntry) string {
	switch {
	case strings.HasPrefix(e.Key, "combat.log."), e.Key == "ctl.guard":
		return "combat"
	case strings.HasPrefix(e.Key, "town."), strings.HasPrefix(e.Key, "gate."):
		return "town"
	case strings.HasPrefix(e.Key, "quest."), e.Tone == logQuest:
		return "quest"
	case e.Tone == logPotion, e.Tone == logHeal:
		return "recovery"
	case e.Tone == logDanger, e.Tone == logStress:
		return "danger"
	default:
		return "expedition"
	}
}

// Journal pictograms are decorative: their event text already carries the
// meaning. Use fixed-cell substitutes before wrapping or padding, rather
// than relying on a terminal to agree with emoji presentation widths.
// Leave ordinary Unicode letters, punctuation and stored events intact.
var journalPictograms = newJournalPictogramReplacer()

func newJournalPictogramReplacer() *strings.Replacer {
	var pairs []string
	for _, pair := range graphicSymbolPairs {
		if []rune(pair[0])[0] < '★' {
			continue
		}
		for _, suffix := range []string{"\ufe0f", "\ufe0e", ""} {
			pairs = append(pairs, pair[0]+suffix, pair[1])
		}
	}
	return strings.NewReplacer(pairs...)
}

func (g journalGroup) text() string {
	tag := "[" + T(g.entry.Language, "journal.cat."+journalCategory(g.entry)) + "] "
	if g.count > 1 {
		tag += fmt.Sprintf("x%d ", g.count)
	}
	return tag + journalPictograms.Replace(g.entry.text())
}

func (m Model) logAnchor() int {
	if len(m.Logs) == 0 {
		return 0
	}
	return len(m.Logs) - min(max(0, m.LogScroll), len(m.Logs)-1)
}

func (m Model) journalHeading(width int) string {
	title := "[G] " + T(m.Lang, "ui.chronicles")
	if m.LogOverview {
		title = "[G/Esc] " + T(m.Lang, "ui.chronicles")
	}
	status := ""
	if m.LogReading || m.LogScroll > 0 || m.LogLine > 0 {
		status = fmt.Sprintf(" +%d [End]", len(m.Logs)-m.logAnchor())
		if m.LogScroll == 0 {
			status = " [End]"
		}
	}
	return m.themeStyles().Gold.Render(truncatePlain(title, width-terminalCellWidth(status)) + status)
}

func (m Model) renderLogBox(innerW, boxH int) string {
	boxH = max(boxH, minLogRows)
	visible := boxH - 3
	groups := journalGroups(m.Logs[:m.logAnchor()], -1, visible)
	rows := []string{m.journalHeading(innerW)}
	for _, g := range groups {
		text := truncatePlain(g.text(), innerW-2)
		rows = append(rows, "> "+renderLogText(g.entry.Tone, text, m.themeStyles()))
	}
	body := normalizeLines(strings.Join(rows, "\n"), innerW, boxH-2)
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(m.themeStyles().LogBorder).Render(body)
}

type journalRow struct {
	text  string
	tone  logTone
	end   int
	after int
}

func (m Model) journalRows(width int) ([]journalRow, int) {
	anchor := m.logAnchor()
	var rows []journalRow
	cursor := 0
	for _, group := range journalGroups(m.Logs, anchor, len(m.Logs)) {
		// Continuations remain identifiable when their event starts
		// above the visible portion of the history.
		lines := wrapScrollableRows(strings.Split(group.text(), "\n"), width-2)
		for i, line := range lines {
			if i > 0 {
				line = "| " + line
			}
			rows = append(rows, journalRow{line, group.entry.Tone, group.end, len(lines) - i - 1})
		}
		if group.end == anchor {
			cursor = len(rows) - 1 - min(max(0, m.LogLine), len(lines)-1)
		}
	}
	return rows, cursor
}

func (m Model) renderLogOverview(width, height int) string {
	rows, cursor := m.journalRows(width)
	visible := height - 2
	content := []string{m.journalHeading(width)}
	if len(rows) == 0 {
		content = append(content, T(m.Lang, "journal.empty"))
	} else {
		start := max(0, cursor-visible+1)
		for _, row := range rows[start : cursor+1] {
			content = append(content, renderLogText(row.tone, row.text, m.themeStyles()))
		}
	}
	body := normalizeLines(strings.Join(content, "\n"), width, height-1)
	return body + "\n" + m.themeStyles().StatText.Render(T(m.Lang, "journal.controls"))
}

func (m *Model) scrollLogEvents(delta int) {
	m.LogScroll = max(0, min(max(0, len(m.Logs)-1), m.LogScroll+delta))
	m.LogLine = 0
	m.LogReading = m.LogScroll > 0
}

func (m *Model) handleLogKey(key string) bool {
	switch {
	case key == "g":
		m.LogOverview = !m.LogOverview
		return true
	case key == "end":
		m.LogScroll, m.LogLine, m.LogReading = 0, 0, false
		return true
	case !m.LogOverview:
		return false
	case key == "esc":
		m.LogOverview = false
		return true
	}
	var delta int
	switch key {
	case "up", "k":
		delta = -1
	case "down", "j":
		delta = 1
	case "pgup":
		delta = -(m.TermHeight - 3)
	case "pgdown":
		delta = m.TermHeight - 3
	case "home":
		delta = -1
	default:
		return key != "q" && key != "ctrl+c"
	}
	rows, cursor := m.journalRows(m.TermWidth)
	if len(rows) > 0 {
		index := max(0, min(len(rows)-1, cursor+delta))
		if key == "home" {
			index = 0
		}
		row := rows[index]
		m.LogScroll, m.LogLine = len(m.Logs)-row.end, row.after
		m.LogReading = key == "home" || index < len(rows)-1
	}
	return true
}
