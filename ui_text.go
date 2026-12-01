package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

// terminalCellWidth measures a single rendered line in terminal cells, using
// the same ANSI-aware grapheme width model as Lip Gloss. Callers that need
// block dimensions should continue to use Lip Gloss Width/Height.
// Real terminal fonts and ambiguous-width settings can still differ.
func terminalCellWidth(s string) int {
	return ansi.StringWidth(s)
}

// padRightTruncate returns a fixed-width rendered line. Preserve SGR when
// shortening, and pad any gap left by a wide grapheme after truncation.
func padRightTruncate(s string, targetWidth int) string {
	if targetWidth <= 0 {
		return ""
	}
	width := terminalCellWidth(s)
	if width > targetWidth {
		s = truncateStyledLine(s, targetWidth)
		width = terminalCellWidth(s)
	}
	if width < targetWidth {
		return s + strings.Repeat(" ", targetWidth-width)
	}
	return s
}

// stripANSI removes terminal escape sequences for plain-text comparisons.
// It is not a sanitizer for arbitrary untrusted terminal input.
func stripANSI(s string) string {
	return ansi.Strip(s)
}

// truncatePlain is deliberately color-free. Use truncateStyledLine for
// rendered text whose colors must be preserved.
func truncatePlain(s string, maxW int) string {
	return truncateStyledLine(stripANSI(s), maxW)
}

func truncateLines(s string, n int) string {
	if n <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[:n], "\n")
}

// normalizeLines добивает или урезает текст строго до targetCount строк одинаковой ширины innerWidth
func normalizeLines(content string, innerWidth, targetCount int) string {
	rawLines := strings.Split(content, "\n")
	res := make([]string, targetCount)
	for i := 0; i < targetCount; i++ {
		if i < len(rawLines) {
			res[i] = padRightTruncate(rawLines[i], innerWidth)
		} else {
			res[i] = strings.Repeat(" ", innerWidth)
		}
	}
	return strings.Join(res, "\n")
}

func renderBar(current, max int, totalBars int, filledColor, emptyColor lipgloss.Color) string {
	if totalBars < 2 {
		totalBars = 2
	}
	if max <= 0 {
		max = 1
	}
	ratio := float64(current) / float64(max)
	if ratio < 0 {
		ratio = 0
	} else if ratio > 1 {
		ratio = 1
	}
	filled := int(ratio * float64(totalBars))
	empty := totalBars - filled
	fStr := lipgloss.NewStyle().Foreground(filledColor).Render(strings.Repeat("█", filled))
	eStr := lipgloss.NewStyle().Foreground(emptyColor).Render(strings.Repeat("░", empty))
	return "[" + fStr + eStr + "]"
}

// truncateStyledLine shortens a rendered, single-line string by terminal
// cells rather than by the bytes/runes of its SGR sequences. ANSI.Truncate
// retains the trailing style resets of Lip Gloss output. This helper expects
// complete, balanced rendered strings, not arbitrary terminal input.
func truncateStyledLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(s, width, "…")
}

// truncatePlainLeft keeps the longest complete grapheme suffix that fits
// after an ellipsis. Unlike ansi.TruncateLeft, a cut inside a wide grapheme
// excludes that whole grapheme. This is for plain name-field text only.
func truncatePlainLeft(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if terminalCellWidth(s) <= width {
		return s
	}
	remaining := width - 1
	type cluster struct {
		start int
		cells int
	}
	var clusters []cluster
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		start, _ := g.Positions()
		clusters = append(clusters, cluster{start, terminalCellWidth(g.Str())})
	}
	start := len(s)
	for i := len(clusters) - 1; i >= 0; i-- {
		c := clusters[i]
		if c.cells > remaining {
			break
		}
		remaining -= c.cells
		start = c.start
	}
	return "…" + s[start:]
}

func shortenItemName(name string, maxLen int) string {
	return truncateStyledLine(name, maxLen)
}

// wrapStyledBlock wraps complete balanced rendered text as one continuous
// block. SGR may span the inserted newlines, so do not render or scroll its
// lines independently. Callers that need separately styled rows should wrap
// plain text first and style each resulting row.
func wrapStyledBlock(s string, width int) string {
	if width < 2 {
		return ""
	}
	return ansi.Wrap(s, width, "")
}

// splitLongWord handles a single plain word without introducing hyphen-based
// breakpoints or discarding graphemes.
func splitLongWord(s string, width int) []string {
	return strings.Split(ansi.Hardwrap(s, width, true), "\n")
}

func padRight(s string, targetWidth int) string {
	w := terminalCellWidth(s)
	if w >= targetWidth {
		return s
	}
	return s + strings.Repeat(" ", targetWidth-w)
}
