package main

import (
	"regexp"
	"slices"
	"strings"
)

var viewportSGR = regexp.MustCompile("\x1b\\[[0-9;]*m")

// Wrap each logical row independently. The renderer emits balanced SGR,
// but a wrapped row can start inside a style. Replay the preceding style
// commands and reset at each physical row so scrolling cannot leak colors
// or lose the continuation's style. This is for internal rendered text.
func wrapScrollableRows(logical []string, width int) []string {
	var out []string
	for _, line := range logical {
		if terminalCellWidth(line) <= width {
			out = append(out,line)
			continue
		}
		active := ""
		for _, row := range strings.Split(wrapStyledBlock(line,width),"\n") {
			prefix := active
			for _, code := range viewportSGR.FindAllString(row,-1) {
				if code == "\x1b[0m" || code == "\x1b[m" {
					active = ""
				} else {
					active += code
				}
			}
			suffix := ""
			if active != "" {
				suffix = "\x1b[0m"
			}
			out = append(out,prefix+row+suffix)
		}
	}
	return out
}


// Secondary screens share the same physical-row contract as the character
// sheet. A defeat countdown occupies a fixed additional header row.
func (m Model) secondaryViewportSize() (width, visible int) {
	fixed := 3 // title and two control rows
	switch m.State {
	case StateDefeat, StateStatsManual:
		width, _ := m.scrollFrameSize(0)
		fixed = 2 + len(m.statsHeader(width))
	case StateInfoBook:
		fixed++
	}
	return m.scrollFrameSize(fixed)
}

func (m Model) scrollFrameSize(fixed int) (width, visible int) {
	frame := m.themeStyles().StatsBox
	return max(2, m.TermWidth-frame.GetHorizontalFrameSize()),
		max(1, m.TermHeight-frame.GetVerticalFrameSize()-fixed)
}

func (m Model) secondaryBodyRows() []string {
	width, _ := m.secondaryViewportSize()
	var content string
	switch m.State {
	case StateInfoBook:
		return m.codexBodyRows()
	case StateArmory:
		content = m.armoryBody()
	default:
		// Substitute only decorative section markers before physical
		// wrapping. Keep the historical statistics body and its data
		// unchanged; emoji presentation widths differ across terminals.
		content = m.statsBody()
		for _, heading := range []struct{ icon, key string }{
			{"☠️", "stats.fallen_heroes"},
			{"✨", "stats.saved_heroes"},
		} {
			label := " " + T(m.Lang, heading.key)
			content = strings.ReplaceAll(content, heading.icon+label,
				journalPictograms.Replace(heading.icon)+label)
		}
	}
	return wrapScrollableRows(strings.Split(strings.TrimRight(content, "\n"), "\n"), width)
}

func (m Model) hasSecondaryViewport() bool {
	return m.State == StateArmory || m.State == StateStatsManual || m.State == StateDefeat || m.State == StateInfoBook
}

func (m Model) secondaryMaxScroll() int {
	_, visible := m.secondaryViewportSize()
	return max(0, len(m.secondaryBodyRows())-visible)
}

func (m *Model) scrollSecondary(delta int) {
	limit := m.secondaryMaxScroll()
	m.StatsScroll = max(0, min(limit, max(0, min(m.StatsScroll, limit))+delta))
}

func (m Model) secondaryControls(width int) []string {
	scroll := "[↑/↓/PgUp/PgDn]"
	hints := []string{scroll + " " + T(m.Lang, "ui.scroll")}
	var keys []string
	switch m.State {
	case StateArmory:
		keys = append(keys, "[E/Esc]")
		hints = append(hints, "[E/Esc] "+T(m.Lang, "ui.btn_back"))
	case StateStatsManual:
		keys = append(keys, "[R]", "[S/Esc]")
		hints = append(hints, "[R] "+T(m.Lang, "ui.btn_restart"), "[S/Esc] "+T(m.Lang, "ui.btn_back"))
	case StateDefeat:
		keys = append(keys, "[R]")
		hints = append(hints, "[R] "+T(m.Lang, "ui.btn_restart"))
	}
	keys = append(keys, "[L]", "[Q]")
	hints = append(hints, "[L] "+T(m.Lang, "ui.lang_short"), "[Q] "+T(m.Lang, "ui.quit"))
	rows, ok := fitControlRows(strings.Join(hints, " | "), width)
	if !ok {
		rows = []string{truncatePlain(hints[0], width), strings.Join(keys, " ")}
	}
	for i, row := range rows {
		rows[i] = m.themeStyles().StatText.Render(row)
	}
	return rows
}

func (m Model) renderSecondaryViewport(header, body, footer []string) string {
	width, visible := m.scrollFrameSize(len(header)+len(footer))
	start := max(0, min(m.StatsScroll, max(0, len(body)-visible)))
	end := min(len(body), start+visible)
	content := strings.Join(header, "\n")+"\n"+
		normalizeLines(strings.Join(body[start:end], "\n"), width, visible)+"\n"+
		strings.Join(footer, "\n")
	// Do not set Width or Height on StatsBox: Width includes padding and
	// would wrap already normalized physical rows for a second time.
	return m.themeStyles().StatsBox.Render(normalizeLines(content, width, visible+len(header)+len(footer)))
}

// Start on a complete field while keeping the selected field visible.
func focusedViewportStart(rowStarts []int, selectedStart, selectedEnd, visible int) int {
	first := min(selectedStart, max(0, selectedEnd-visible))
	index, _ := slices.BinarySearch(rowStarts, first)
	return rowStarts[index]
}
