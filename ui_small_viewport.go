package main

import "strings"

// The fallback uses only real terminal cells. Keep the exit hint even in a
// one-row window. Zero-area viewports cannot display anything.
func (m Model) renderSmallViewport(b FrameBudget) string {
	if b.Width == 0 || b.Height == 0 {
		return ""
	}
	s := m.themeStyles()
	lines := make([]string, 0, 4)
	if b.Height >= 2 {
		lines = append(lines, s.Danger.Render(truncatePlain(T(m.Lang, "viewport.small.title"), b.Width)))
	}
	if b.Height >= 3 {
		lines = append(lines, s.StatText.Render(truncatePlain(T(m.Lang, "viewport.small.resize", minFrameWidth, minFrameHeight), b.Width)))
	}
	if b.Height >= 4 && m.AutoMode {
		lines = append(lines, s.Subtle.Render(truncatePlain(T(m.Lang, "viewport.small.auto"), b.Width)))
	}
	exit := T(m.Lang, "viewport.small.quit")
	if terminalCellWidth(exit) > b.Width {
		exit = "Q"
		if b.Width >= 3 {
			exit = "[Q]"
		}
	}
	lines = append(lines, s.Accent.Render(exit))
	return strings.Join(lines, "\n")
}
