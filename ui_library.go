package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderLibraryScreen(viewW, viewH int) string {
	innerW := max(50, viewW)
	halfW := max(22, (innerW-5)/2)
	rightW := max(26, innerW-halfW-5)

	var sb strings.Builder

	// 1. Верхний заголовок и счетчик коллекции
	titleStr := m.themeStyles().Gold.Render("📖 " + T(m.Lang, "library.header"))
	unlockedCount := 0
	if m.Legacy.UnlockedLore != nil {
		unlockedCount = m.Legacy.UnlockedLore.TotalUnlocked()
	}
	totalCount := len(AllLoreVolumes)
	progressStr := m.themeStyles().Gold.Render(fmt.Sprintf("%s: %d / %d", T(m.Lang, "library.progress"), unlockedCount, totalCount))

	sb.WriteString(fmt.Sprintf("%s  |  %s\n", titleStr, progressStr))

	// 2. Подсказка по клавишам управления
	controlsStr := T(m.Lang, "library.controls")
	sb.WriteString(m.themeStyles().Subtle.Render(shortenItemName(controlsStr, innerW)) + "\n")
	sb.WriteString(m.themeStyles().Subtle.Render(strings.Repeat("─", innerW)) + "\n")

	// 3. Таб-бар 6 разделов библиотеки
	catNames := []string{
		T(m.Lang, "library.cat.mastery"),
		T(m.Lang, "library.cat.genesis"),
		T(m.Lang, "library.cat.ethnography"),
		T(m.Lang, "library.cat.belles"),
		T(m.Lang, "library.cat.diaries"),
		T(m.Lang, "library.cat.bestiary"),
	}
	var tabs []string
	for i, name := range catNames {
		tabNum := fmt.Sprintf("[%d]", i+1)
		if LoreCategory(i) == m.LibraryState.ActiveCategory {
			tabs = append(tabs, m.themeStyles().Accent.Render(tabNum+" "+name))
		} else {
			tabs = append(tabs, m.themeStyles().Subtle.Render(tabNum+" "+name))
		}
	}
	sb.WriteString(strings.Join(tabs, "  ") + "\n")
	sb.WriteString(m.themeStyles().Subtle.Render(strings.Repeat("─", innerW)) + "\n")

	// 4. Формирование списков
	availRows := max(6, viewH-8)
	volumes := GetVolumesByCategory(m.LibraryState.ActiveCategory)

	// --- ЛЕВАЯ КОЛОНКА: СПИСОК ТОМОВ ---
	var leftLines []string
	leftHeader := lipgloss.NewStyle().Bold(true).Render("📜 " + T(m.Lang, "library.volumes_title"))
	if !m.LibraryState.ViewingDetails {
		leftHeader = m.themeStyles().Accent.Render("▶ 📜 " + T(m.Lang, "library.volumes_title"))
	}
	leftLines = append(leftLines, leftHeader, m.themeStyles().Subtle.Render(strings.Repeat("─", halfW)))

	if len(volumes) == 0 {
		leftLines = append(leftLines, m.themeStyles().Subtle.Render("  ("+T(m.Lang, "ui.none")+")"))
	} else {
		pageSize := max(3, availRows-3)
		m.LibraryState.AdjustScroll(len(volumes), pageSize)

		if m.LibraryState.ScrollOffset > 0 {
			leftLines = append(leftLines, m.themeStyles().Subtle.Render(T(m.Lang, "ui.scroll_more_above", m.LibraryState.ScrollOffset)))
		}

		endIdx := min(len(volumes), m.LibraryState.ScrollOffset+pageSize)
		for i := m.LibraryState.ScrollOffset; i < endIdx; i++ {
			vol := volumes[i]
			isUnlocked := m.Legacy.UnlockedLore != nil && m.Legacy.UnlockedLore.IsUnlocked(vol.ID)

			marker := "  "
			itemStyle := m.themeStyles().Subtle
			if m.LibraryState.Cursor == i {
				marker = m.themeStyles().Accent.Render("▶ ")
				itemStyle = m.themeStyles().SelectedText.Bold(true)
			}

			titleDisplay := T(m.Lang, "library.locked_tome")
			statusTag := m.themeStyles().Subtle.Render("[?]")
			if isUnlocked {
				titleDisplay = T(m.Lang, vol.TitleKey)
				statusTag = m.themeStyles().Heal.Render("[✓]")
			}

			cleanTitle := shortenItemName(titleDisplay, max(8, halfW-9))
			leftLines = append(leftLines, fmt.Sprintf("%s%s %s", marker, statusTag, itemStyle.Render(padRight(cleanTitle, halfW-9))))
		}

		if endIdx < len(volumes) {
			leftLines = append(leftLines, m.themeStyles().Subtle.Render(T(m.Lang, "ui.scroll_more_below", len(volumes)-endIdx)))
		}
	}

	// --- ПРАВАЯ КОЛОНКА: ОКНО ЧТЕНИЯ ---
	var rightLines []string
	rightHeader := lipgloss.NewStyle().Bold(true).Render("📖 " + T(m.Lang, "library.reading_room"))
	if m.LibraryState.ViewingDetails {
		rightHeader = m.themeStyles().Accent.Render("▶ 📖 " + T(m.Lang, "library.reading_room"))
	}
	rightLines = append(rightLines, rightHeader, m.themeStyles().Subtle.Render(strings.Repeat("─", rightW)))

	if len(volumes) > 0 && m.LibraryState.Cursor >= 0 && m.LibraryState.Cursor < len(volumes) {
		curVol := volumes[m.LibraryState.Cursor]
		isUnlocked := m.Legacy.UnlockedLore != nil && m.Legacy.UnlockedLore.IsUnlocked(curVol.ID)

		if !isUnlocked {
			rightLines = append(rightLines,
				"",
				m.themeStyles().Subtle.Render("  "+T(m.Lang, "library.not_yet_found")),
				m.themeStyles().Subtle.Render("  "+T(m.Lang, "library.explore_hint")),
			)
		} else {
			// Название и автор
			titleLine := m.themeStyles().TownArt.Render(T(m.Lang, curVol.TitleKey))
			authorLine := m.themeStyles().Subtle.Render(T(m.Lang, "library.author_prefix") + ": " + T(m.Lang, curVol.AuthorKey))
			rightLines = append(rightLines, titleLine, authorLine, m.themeStyles().Subtle.Render(strings.Repeat("┄", rightW)))

			// Цитата курсивом / акцентом
			excerptLine := m.themeStyles().LoreQuote.Render("\"" + T(m.Lang, curVol.ExcerptKey) + "\"")
			rightLines = append(rightLines, excerptLine, "")

			// Полный текст с учетом TextScrollY
			fullText := T(m.Lang, curVol.ContentKey)
			wrapped := wordWrap(fullText, rightW-2)
			startLine := min(m.LibraryState.TextScrollY, max(0, len(wrapped)-1))

			maxTextLines := max(2, availRows-len(rightLines)-3)
			for i := startLine; i < min(len(wrapped), startLine+maxTextLines); i++ {
				rightLines = append(rightLines, "  "+wrapped[i])
			}

			// Индикатор бонуса тома
			if curVol.Bonus.Type != LoreBonusNone && curVol.Bonus.DescKey != "" {
				rightLines = append(rightLines, "", m.themeStyles().Heal.Render("★ "+T(m.Lang, curVol.Bonus.DescKey)))
			}
		}
	}

	maxRows := max(len(leftLines), len(rightLines))
	for len(leftLines) < maxRows {
		leftLines = append(leftLines, strings.Repeat(" ", halfW))
	}
	for len(rightLines) < maxRows {
		rightLines = append(rightLines, strings.Repeat(" ", rightW))
	}

	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(halfW).Render(strings.Join(leftLines, "\n")),
		" │ ",
		lipgloss.NewStyle().Width(rightW).Render(strings.Join(rightLines, "\n")),
	))

	return padTownLines(sb.String(), viewW, viewH)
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
