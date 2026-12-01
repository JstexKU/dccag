package main

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var compactUnicodeMenuArt = []string{
	"    ▄▄▄█████▄▄▄",
	"  ▄█▓▒░▐███▌░▒▓█▄",
	"▄███▄╔═══╦═══╗▄███▄",
	"█▓▒░█║═╪═╫═╪═║█░▒▓█",
	"█▓▒░█║▒│▒║▒│▒║█░▒▓█",
	"█▓▒░█║▒│◖║◗│▒║█░▒▓█",
	"█▓▒░█║▒│▒║▒│▒║█░▒▓█",
	"█▓▒░█║═╪═╫═╪═║█░▒▓█",
	"▄███▄╚═══╩═══╝▄███▄",
	"  ▐▓▓▓▓▓▓▓▓▓▓▓▓▓▌",
	"▐▒▒▒ D C C A G ▒▒▒▌",
	"▐░░░░░░░░░░░░░░░░░▌",
}

var mediumUnicodeMenuArt = []string{
	"            ▄▄▄█████▄▄▄",
	"       ▄▄██▓▒░ ▐███▌ ░▒▓██▄▄",
	"     ▄█▓▒░░░░▄▀▀▐█▌▀▀▄░░░░▒▓█▄",
	"  ▄█▓▒░░░▐▓▒░░░░░░░░░░░▒▓▌░░░▒▓█▄",
	" ▄█▓▒░░░░▐▓▒░░░░░░░░░░░▒▓▌░░░░▒▓█▄",
	"▄███████▄╔═══════╦═══════╗▄███████▄",
	"▐▒░▒░▒░▒▌║▒│▒▒▒│▒║▒│▒▒▒│▒║▐▒░▒░▒░▒▌",
	"▐█▓▒▓█▓▒▌║═╪═══╪═╫═╪═══╪═║▐▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▌║▒│▒▒▒│▒║▒│▒▒▒│▒║▐▓█▓▒▓█▓▌",
	"▐█▓▒▓█▓▒▌║▒│▒▒▒│▒║▒│▒▒▒│▒║▐▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▌║▒│▒▒▒│◖║◗│▒▒▒│▒║▐▓█▓▒▓█▓▌",
	"▐█▓▒▓█▓▒▌║▒│▒▒▒│▒║▒│▒▒▒│▒║▐▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▌║▒│▒▒▒│▒║▒│▒▒▒│▒║▐▓█▓▒▓█▓▌",
	"▐█▓▒▓█▓▒▌║═╪═══╪═╫═╪═══╪═║▐▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▌║▒│▒▒▒│▒║▒│▒▒▒│▒║▐▓█▓▒▓█▓▌",
	"▄███████▄╚═══════╩═══════╝▄███████▄",
	"   ▐▓▓▓ █▀▄ █▀▀ █▀▀ ▄▀▄ ▄▀▀ ▓▓▓▌",
	" ▐▒▒▒▒▒ █ █ █   █   █▀█ █▀█ ▒▒▒▒▒▌",
	"▐░░░░░░ █▄▀ █▄▄ █▄▄ █ █ ▀▄█ ░░░░░░▌",
}

var largeUnicodeMenuArt = []string{
	"                      ▄▄▄▄█████████▄▄▄▄",
	"                  ▄▄▄██▓▒░ ▐█████▌ ░▒▓██▄▄▄",
	"          ▄██▓▓▒▒░░░░░░▄▀▀▀▀▀▐█▌▀▀▀▀▀▄░░░░░░▒▒▓▓██▄",
	"       ▄██▓▓▒▒░░░░░░▐▓▒░░░░░░░░░░░░░░░▒▓▌░░░░░░▒▒▓▓██▄",
	"    ▄██▓▓▒▒░░░░░░░▐▓▒░░░░░░░░░░░░░░░░░░░▒▓▌░░░░░░░▒▒▓▓██▄",
	" ▄██▓▓▒▒░░░░░░░▐▓▒░░░░░░░░░░░░░░░░░░░░░░░░░▒▓▌░░░░░░░▒▒▓▓██▄",
	"▄██████████▄╔═════════════════╦═════════════════╗▄██████████▄",
	"▐▒░▒░▒░▒░▒░▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐░▒░▒░▒░▒░▒▌",
	"▐█▓▒▓█▓▒▓█▓▌║══╪═══════════╪══╫══╪═══════════╪══║▐▓█▓▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▒▓█▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐█▓▒▓█▓▒▓█▓▌",
	"▐█▓▒▓█▓▒▓█▓▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐▓█▓▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▒▓█▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐█▓▒▓█▓▒▓█▓▌",
	"▐█▓▒▓█▓▒▓█▓▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒◖║◗▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐▓█▓▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▒▓█▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐█▓▒▓█▓▒▓█▓▌",
	"▐█▓▒▓█▓▒▓█▓▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐▓█▓▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▒▓█▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐█▓▒▓█▓▒▓█▓▌",
	"▐█▓▒▓█▓▒▓█▓▌║══╪═══════════╪══╫══╪═══════════╪══║▐▓█▓▒▓█▓▒▓█▌",
	"▐▓█▓▒▓█▓▒▓█▌║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▒▒│▒▒▒│▒▒▒│▒▒▒│▒▒║▐█▓▒▓█▓▒▓█▓▌",
	"▄██████████▄╚═════════════════╩═════════════════╝▄██████████▄",
	"      ▐▓▓▓▓▓▓▓▓▓  █▀▀▄ ▄▀▀▀ ▄▀▀▀ ▄▀▀▄ ▄▀▀▀  ▓▓▓▓▓▓▓▓▓▌",
	"   ▐▒▒▒▒▒▒▒▒▒▒▒▒  █  █ █    █    █▀▀█ █ ▀█  ▒▒▒▒▒▒▒▒▒▒▒▒▌",
	"▐░░░░░░░░░░░░░░░  █▄▄▀ ▀▄▄▄ ▀▄▄▄ █  █ ▀▄▄▀  ░░░░░░░░░░░░░░░▌",
}

func (m Model) renderMenuModeToggle() string {
	s := m.themeStyles()
	label, style := "menu.mode.auto", s.StatText
	if m.ManualMode {
		label, style = "menu.mode.manual", s.Accent.Bold(true)
	}
	return T(m.Lang, "menu.mode.prefix") + " " + style.Render(T(m.Lang, label))
}

func (m Model) renderMenuScreen() string {
	s := m.themeStyles()
	width := m.TermWidth - s.MenuBox.GetHorizontalFrameSize()
	height := m.TermHeight - s.MenuBox.GetVerticalFrameSize()
	rows := []string{s.Title.Render("DCCAG  " + displayVersion()), ""}
	pair := func(first, second string) {
		if row := first + "  " + second; terminalCellWidth(row) <= width {
			rows = append(rows, row)
		} else {
			rows = append(rows, first, second)
		}
	}

	timerStyle := s.Gold
	if m.MenuCountdown <= 5 {
		timerStyle = s.Danger
	}
	pair(s.Heal.Bold(true).Render(T(m.Lang, "menu.launch")),
		timerStyle.Render(T(m.Lang, "menu.countdown", m.MenuCountdown)))

	rows = append(rows, "")
	hero, keys := m.menuHeroLine(), m.menuHeroKeys()
	if width < 45 && m.Blueprint != nil {
		// The compact menu keeps the full leader name and companion count.
		// Class and other details remain available in the editor.
		hero = s.Heal.Render(m.Blueprint.Name)
		if len(m.Companions) > 0 {
			hero += s.Heal.Render(T(m.Lang, "menu.party_count_short", len(m.Companions)))
		}
		if m.MenuConfirmRemove {
			keys = s.Danger.Render(T(m.Lang, "menu.remove_compact"))
		} else {
			keys = s.Accent.Render(T(m.Lang, "menu.edit_compact"))
		}
	}
	if hero != "" {
		rows = append(rows, hero)
	}
	rows = append(rows, keys, "")
	pair(m.renderMenuModeToggle(), s.StatText.Render(T(m.Lang, "menu.speed_value", m.SpeedMs)))
	pair(m.themeHint(), m.symbolHint())
	pair(s.StatText.Render(T(m.Lang, "menu.switch_lang")),
		s.StatText.Render("[Q] "+T(m.Lang, "ui.quit")))
	rows = wrapScrollableRows(rows, width)

	art := m.menuArt(width, height-len(rows)-1)
	if len(rows) > height || (len(art) == 0 && m.Symbols != SymbolASCII) {
		// A long localized summary can use the blank separators at the minimum size.
		rows = slices.DeleteFunc(rows, func(row string) bool { return row == "" })
		art = m.menuArt(width, height-len(rows)-1)
	}
	if len(art) > 0 {
		rows = append(append(art, ""), rows...)
	}

	// Retain the complete introduction when a tall window can hold it.
	if m.TermWidth >= 120 {
		intro := wrapScrollableRows([]string{
			T(m.Lang, "menu.welcome"),
			T(m.Lang, "menu.goal"),
			s.Quest.Render(T(m.Lang, "menu.features")),
			" • " + T(m.Lang, "menu.feature.lang"),
			" • " + T(m.Lang, "menu.feature.classes"),
			" • " + T(m.Lang, "menu.feature.places", T(m.Lang, m.TownEst.TavernKey), T(m.Lang, m.TownEst.SmithyKey)),
			" • " + T(m.Lang, "menu.feature.evac"),
		}, width)
		if len(rows)+len(intro)+1 <= height {
			rows = append(append(rows, ""), intro...)
		}
	}

	if len(art) > 0 {
		contentWidth := lipgloss.Width(strings.Join(rows, "\n"))
		indent := (contentWidth - terminalCellWidth(art[0])) / 2
		for i := range art {
			rows[i] = strings.Repeat(" ", indent) + rows[i]
		}
	}

	box := s.MenuBox.Render(strings.Join(rows, "\n"))
	return lipgloss.Place(m.TermWidth, m.TermHeight, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) menuArt(width, height int) []string {
	if m.Symbols == SymbolASCII {
		return nil
	}

	s := m.themeStyles()
	for _, art := range [...][]string{largeUnicodeMenuArt, mediumUnicodeMenuArt, compactUnicodeMenuArt} {
		artWidth := lipgloss.Width(strings.Join(art, "\n"))
		if len(art) > height || artWidth > width {
			continue
		}
		styled := make([]string, len(art))
		for i, line := range art {
			left, right, handles := strings.Cut(line, "◖║◗")
			styled[i] = s.TownArt.Render(padRight(line, artWidth))
			if handles {
				styled[i] = s.TownArt.Render(left) + s.Gold.Render("◖") +
					s.TownArt.Render("║") + s.Gold.Render("◗") +
					s.TownArt.Render(padRight(right, artWidth-terminalCellWidth(left)-3))
			}
		}
		return styled
	}
	return nil
}
