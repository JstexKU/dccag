package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// One header, one row per hero, and two shared rows for status and resources. Never
// discard a hero to fit a partial full-sized card into the viewport.
func compactRosterHeight(heroes int) int {
	return heroes + 3
}

func (m Model) renderCompactRoster(width, height int) string {
	s := m.themeStyles()
	resources := make([][4]heroResource, len(m.Party))
	columns := [4]int{2, 2, 2, 2}
	for i, hero := range m.Party {
		resources[i] = heroResources(hero, s)
		for j, resource := range resources[i] {
			columns[j] = max(columns[j], terminalCellWidth(resource.number()))
		}
	}
	nameWidth := width - 5
	for _, cells := range columns {
		nameWidth -= cells + 1
	}
	// Keep enough room for the roster names and effects before extra columns.
	for _, slot := range []int{3, 1, 2} {
		if (slot == 3 && width < 60) || nameWidth < 9 {
			nameWidth += columns[slot] + 1
			columns[slot] = 0
		}
	}
	nameWidth = max(1, nameWidth)
	heading := T(m.Lang, "viewport.roster_details")
	if terminalCellWidth(heading) > nameWidth+5 {
		heading = T(m.Lang, "viewport.roster")
	}
	header := s.Gold.Render(padRightTruncate(heading, nameWidth+5))
	labels := []string{"HP", "MP", "ST", "XP"}
	for i, cells := range columns {
		if cells > 0 {
			header += " " + padRight(labels[i], cells)
		}
	}
	lines := []string{header}
	active := m.partyTurnHero()
	dead, downed := false, false
	for i, h := range m.Party {
		turn, leader, condition := " ", " ", " "
		if h == active {
			turn = "▶"
		}
		if h.IsLeader {
			leader = "★"
		}
		nameStyle := s.StatText
		if h.IsDead || h.LostInAbyss {
			condition, dead = "X", true
			nameStyle = s.Danger
		} else if h.IsDowned {
			condition, downed = "!", true
			nameStyle = s.Danger
		} else if h == active {
			nameStyle = s.Accent
		}
		marker := s.Accent.Render(turn) + s.Gold.Render(leader) + s.Danger.Render(condition)
		name := h.FullName(m.Lang)
		if count := heroEffectCount(h); count > 0 && nameWidth > 3 {
			badge := fmt.Sprintf(" +%d", count)
			name = truncatePlain(name, nameWidth-terminalCellWidth(badge)) + badge
		}
		row := marker + fmt.Sprintf("%d ", i+1) + nameStyle.Render(padRightTruncate(name, nameWidth))
		for j, cells := range columns {
			if cells > 0 {
				r := resources[i][j]
				row += " " + lipgloss.NewStyle().Foreground(r.color).Render(padRight(r.number(), cells))
			}
		}
		lines = append(lines, row)
	}
	var states []string
	if dead {
		states = append(states, "X "+T(m.Lang, "ui.dead"))
	}
	if downed {
		states = append(states, "! "+T(m.Lang, "ui.downed"))
	}
	states = append(states, "ST !100 !!200")
	lines = append(lines, s.StatText.Render(truncatePlain(strings.Join(states, " | "), width)))
	prefix := fmt.Sprintf("%s %d/%d  🏛 %dG +%dG", T(m.Lang, "ui.bag"), len(m.Bag), m.currentBagCapacity(), m.Legacy.TreasuryGold, m.partyTreasuryShare())
	relic := "  " + T(m.Lang, "ui.relic_short") + ": " + m.partyRelicName()
	lines = append(lines, s.StatText.Render(truncatePlain(prefix+relic, width)))
	return normalizeLines(strings.Join(lines, "\n"), width, height)
}
