package main

import (
	"fmt"
	"strings"
	"unicode"
)

// Wide terminals retain the two-pane preview. Narrow terminals show the
// focused pane at full width without changing the selected volume or focus.
const librarySplitWidth = 90

type libraryViewport struct {
	width, rows, listW, readW int
	split                     bool
}

func planLibraryViewport(w, h int) libraryViewport {
	p := libraryViewport{width: max(1, w), rows: max(2, h-5)}
	p.split = w >= librarySplitWidth
	p.listW, p.readW = p.width, p.width
	if p.split {
		p.listW = max(26, w/3)
		p.readW = w - p.listW - 3
	}
	return p
}

func (p libraryViewport) pageSize() int { return p.rows - 1 }

func libraryCategoryNames(lang Language) []string {
	var names []string
	for _, key := range []string{"mastery", "genesis", "ethnography", "belles", "diaries", "bestiary"} {
		names = append(names, T(lang, "library.cat."+key))
	}
	return names
}

func (m Model) libraryTabs(width int) string {
	names := libraryCategoryNames(m.Lang)
	active := max(0, min(int(m.LibraryState.ActiveCategory), len(names)-1))
	labels := make([]string, len(names))
	for i, name := range names {
		labels[i] = fmt.Sprintf("[%d] %s", i+1, name)
	}
	s := m.themeStyles()
	if terminalCellWidth(strings.Join(labels, "  ")) > width {
		return s.Accent.Render(truncatePlain(fmt.Sprintf("[%d/6] %s", active+1, names[active]), width))
	}
	for i, label := range labels {
		style := s.Subtle
		if i == active {
			style = s.Accent
		}
		labels[i] = style.Render(label)
	}
	return strings.Join(labels, "  ")
}

func (m Model) libraryVolumes() []LoreVolume {
	volumes := GetVolumesByCategory(m.LibraryState.ActiveCategory)
	if !m.LibraryState.FoundOnly {
		return volumes
	}
	var found []LoreVolume
	for _, vol := range volumes {
		if m.Legacy.UnlockedLore.IsUnlocked(vol.ID) {
			found = append(found, vol)
		}
	}
	return found
}

func (m Model) libraryList(p libraryViewport, volumes []LoreVolume) []string {
	s := m.themeStyles()
	st := m.LibraryState
	st.Cursor = max(0, min(st.Cursor, len(volumes)-1))
	st.AdjustScroll(len(volumes), p.pageSize())
	header := "📜 " + T(m.Lang, "library.volumes_title")
	if !st.ViewingDetails {
		header = "▶ " + header
	}
	rows := []string{s.Accent.Render(header)}
	if len(volumes) == 0 {
		return append(rows, s.Subtle.Render(T(m.Lang, "ui.none")))
	}
	for i := st.ScrollOffset; i < min(len(volumes), st.ScrollOffset+p.pageSize()); i++ {
		vol := volumes[i]
		marker, itemStyle := "  ", s.Subtle
		if i == st.Cursor {
			marker, itemStyle = "▶ ", s.SelectedText.Bold(true)
		}
		title, tag := T(m.Lang, "library.locked_tome"), s.Subtle.Render("[?]")
		if m.Legacy.UnlockedLore.IsUnlocked(vol.ID) {
			title, tag = T(m.Lang, vol.TitleKey), s.Heal.Render("[✓]")
		}
		prefix := marker + tag + " "
		rows = append(rows, s.Accent.Render(marker)+tag+" "+itemStyle.Render(truncatePlain(title, max(0, p.listW-terminalCellWidth(prefix)))))
	}
	return rows
}

// All reading material, including metadata and bonus, is part of the
// scrollable document. A locked volume never exposes its contents.
func (m Model) libraryReadingRows(width int, volumes []LoreVolume) []string {
	s := m.themeStyles()
	if len(volumes) == 0 {
		return nil
	}
	vol := volumes[max(0, min(m.LibraryState.Cursor, len(volumes)-1))]
	if !m.Legacy.UnlockedLore.IsUnlocked(vol.ID) {
		return wrapScrollableRows([]string{"", s.Subtle.Render(T(m.Lang, "library.not_yet_found")), s.Subtle.Render(T(m.Lang, "library.explore_hint"))}, width)
	}
	lines := []string{
		s.TownArt.Render(T(m.Lang, vol.TitleKey)),
		s.Subtle.Render(T(m.Lang, "library.author_prefix") + ": " + T(m.Lang, vol.AuthorKey)),
		s.LoreQuote.Render("\"" + T(m.Lang, vol.ExcerptKey) + "\""), "",
	}
	for _, row := range wordWrap(T(m.Lang, vol.ContentKey), max(4, width-2)) {
		lines = append(lines, "  "+row)
	}
	if vol.Bonus.Type != LoreBonusNone && vol.Bonus.DescKey != "" {
		lines = append(lines, "", s.Heal.Render("★ "+T(m.Lang, vol.Bonus.DescKey)))
	}
	return wrapScrollableRows(lines, width)
}

func (m Model) libraryTextLimit(p libraryViewport, volumes []LoreVolume) int {
	return max(0, len(m.libraryReadingRows(p.readW, volumes))-p.pageSize())
}

// Count source characters rather than physical rows so a paragraph
// retains its position when the reading pane reflows.
func (m *Model) resizeLibraryReading(previous Model) {
	if !m.LibraryState.ViewingDetails || m.LibraryState.TextScrollY == 0 {
		return
	}
	oldPane := planLibraryViewport(previous.TermWidth, previous.TermHeight)
	newPane := planLibraryViewport(m.TermWidth, m.TermHeight)
	if oldPane.readW == newPane.readW {
		return
	}
	volumes := m.libraryVolumes()
	oldRows := m.libraryReadingRows(oldPane.readW, volumes)
	rows := m.libraryReadingRows(newPane.readW, volumes)
	cells := func(line string) int {
		n := 0
		for _, r := range stripANSI(line) {
			if !unicode.IsSpace(r) {
				n++
			}
		}
		return n
	}
	offset := 0
	oldStart := min(m.LibraryState.TextScrollY, max(0, len(oldRows)-oldPane.pageSize()))
	for _, line := range oldRows[:oldStart] {
		offset += cells(line)
	}
	start := 0
	for start < len(rows) && offset > 0 {
		n := cells(rows[start])
		if offset < n {
			break
		}
		offset -= n
		start++
	}
	m.LibraryState.TextScrollY = min(start, max(0, len(rows)-newPane.pageSize()))
}

func (m *Model) changeLibraryLanguage() {
	previous := *m
	m.Lang = NextLanguage(m.Lang)
	if !m.LibraryState.ViewingDetails || m.LibraryState.TextScrollY == 0 {
		return
	}

	pane := planLibraryViewport(m.TermWidth, m.TermHeight)
	volumes := m.libraryVolumes()
	oldLimit := previous.libraryTextLimit(pane, volumes)
	newLimit := m.libraryTextLimit(pane, volumes)
	start := min(m.LibraryState.TextScrollY, oldLimit)
	m.LibraryState.TextScrollY = 0
	if oldLimit > 0 {
		// Translations wrap differently. Keep the same fraction of the
		// scrollable range, including the end of the book.
		m.LibraryState.TextScrollY = (start*newLimit + oldLimit/2) / oldLimit
	}
}

func (m Model) libraryReading(p libraryViewport, volumes []LoreVolume) []string {
	s := m.themeStyles()
	header := "📖 " + T(m.Lang, "library.reading_room")
	if m.LibraryState.ViewingDetails {
		header = "▶ " + header
	}
	rows := []string{s.Accent.Render(header)}
	body := m.libraryReadingRows(p.readW, volumes)
	start := max(0, min(m.LibraryState.TextScrollY, max(0, len(body)-p.pageSize())))
	return append(rows, body[start:min(len(body), start+p.pageSize())]...)
}

func (m Model) renderLibraryScreen(viewW, viewH int) string {
	p := planLibraryViewport(viewW, viewH)
	s := m.themeStyles()
	volumes := m.libraryVolumes()
	progress := fmt.Sprintf("%s: %d / %d", T(m.Lang, "library.progress"), m.Legacy.UnlockedLore.TotalUnlocked(), len(AllLoreVolumes))
	filter := T(m.Lang, "library.filter_all")
	if m.LibraryState.FoundOnly {
		filter = T(m.Lang, "library.filter_found")
	}
	header := []string{s.Gold.Render("📖 " + T(m.Lang, "library.header")), s.Gold.Render(progress), m.libraryTabs(p.width)}
	if terminalCellWidth(header[0]+"  "+filter) <= p.width {
		header[0] += "  " + s.Accent.Render(filter)
	} else {
		header[0] = s.Gold.Render(truncatePlain("📖 "+T(m.Lang, "library.header"), p.width-terminalCellWidth(filter)-1)) + " " + s.Accent.Render(filter)
	}
	list := normalizeLines(strings.Join(m.libraryList(p, volumes), "\n"), p.listW, p.rows)
	read := normalizeLines(strings.Join(m.libraryReading(p, volumes), "\n"), p.readW, p.rows)
	body := list
	if p.split {
		left, right := strings.Split(list, "\n"), strings.Split(read, "\n")
		for i := range left {
			left[i] += s.Subtle.Render(" │ ") + right[i]
		}
		body = strings.Join(left, "\n")
	} else if m.LibraryState.ViewingDetails {
		body = read
	}
	hints := T(m.Lang, "library.controls") + " | [L] " + T(m.Lang, "ui.lang_short") + " | [Q] " + T(m.Lang, "ui.quit")
	footer, ok := fitControlRows(hints, p.width)
	if !ok {
		footer = []string{"[1..6/Tab] [↑/↓/PgUp/PgDn]", "[Enter/→] [←/Esc/B] [L] [Q]"}
	}
	for i, row := range footer {
		footer[i] = s.Subtle.Render(row)
	}
	return normalizeLines(strings.Join(header, "\n")+"\n"+body+"\n"+strings.Join(footer, "\n"), p.width, viewH)
}

// wordWrap collapses whitespace in plain lore paragraphs as before. Long
// words are split only at grapheme boundaries instead of overflowing the
// column. The returned lines are safe to scroll independently.
func wordWrap(text string, limit int) []string {
	limit = max(4, limit)
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	var lines []string
	var curr string
	for _, word := range words {
		if terminalCellWidth(word) > limit {
			if curr != "" {
				lines = append(lines, curr)
				curr = ""
			}
			chunks := splitLongWord(word, limit)
			lines = append(lines, chunks[:len(chunks)-1]...)
			curr = chunks[len(chunks)-1]
			continue
		}
		if curr == "" {
			curr = word
		} else if terminalCellWidth(curr)+1+terminalCellWidth(word) <= limit {
			curr += " " + word
		} else {
			lines = append(lines, curr)
			curr = word
		}
	}
	if curr != "" {
		lines = append(lines, curr)
	}
	return lines
}
