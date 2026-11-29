package main

import (
	"fmt"
	"strings"
)

// One header, one row per hero, one shared resource/status row. Never
// discard a hero to fit a partial full-sized card into the viewport.
func compactRosterHeight(heroes int) int {
	return heroes + 2
}

type compactRosterColumns struct {
	Name, HP, MP, ST int
}

func (m Model) compactRosterColumns(width int) compactRosterColumns {
	c := compactRosterColumns{HP: 2, MP: 2, ST: 2}
	for _, h := range m.Party {
		c.HP = max(c.HP, terminalCellWidth(fmt.Sprintf("%d/%d", h.HP, h.MaxHP)))
		c.MP = max(c.MP, terminalCellWidth(fmt.Sprintf("%d/%d", h.MP, h.MaxMP)))
		c.ST = max(c.ST, terminalCellWidth(fmt.Sprintf("%d/200", h.Stress)))
	}
	// Width includes four marker/index cells and the following space.
	// Preserve HP, and omit a secondary column only for extreme numeric
	// values where a readable name would otherwise be impossible.
	c.Name = width - 5 - c.HP - c.MP - c.ST - 3
	if c.Name < 6 {
		c.Name += c.MP + 1
		c.MP = 0
	}
	if c.Name < 6 {
		c.Name += c.ST + 1
		c.ST = 0
	}
	c.Name = max(1, c.Name)
	return c
}

func (m Model) renderCompactRoster(width, height int) string {
	s := m.themeStyles()
	c := m.compactRosterColumns(width)
	header := s.Gold.Render(padRightTruncate(T(m.Lang, "viewport.roster"), c.Name+5))
	header += " " + s.Heal.Render(padRight("HP", c.HP))
	if c.MP > 0 {
		header += " " + s.Fount.Render(padRight("MP", c.MP))
	}
	if c.ST > 0 {
		header += " " + s.Stress.Render(padRight("ST", c.ST))
	}
	lines := []string{header}
	var active *Hero
	if m.Combat != nil {
		active = m.pendingHero()
	}
	dead, downed := false, false
	for i, h := range m.Party {
		turn, leader, condition := " ", " ", " "
		if h == active {
			turn = "▶"
		}
		if h.IsLeader {
			leader = "★"
		}
		nameStyle, hpStyle := s.StatText, s.Heal
		if h.IsDead {
			condition, dead = "X", true
			nameStyle, hpStyle = s.Danger, s.Danger
		} else if h.IsDowned {
			condition, downed = "!", true
			nameStyle, hpStyle = s.Danger, s.Danger
		} else if h == active {
			nameStyle = s.Accent
		}
		marker := s.Accent.Render(turn) + s.Gold.Render(leader) + s.Danger.Render(condition)
		prefix := marker + fmt.Sprintf("%d ", i+1)
		row := prefix + nameStyle.Render(padRightTruncate(h.FullName(m.Lang), c.Name))
		row += " " + hpStyle.Render(padRight(fmt.Sprintf("%d/%d", h.HP, h.MaxHP), c.HP))
		if c.MP > 0 {
			row += " " + s.Fount.Render(padRight(fmt.Sprintf("%d/%d", h.MP, h.MaxMP), c.MP))
		}
		if c.ST > 0 {
			// Preserve the existing compact-card stress scale and colors;
			// unify thresholds/status detail separately in UX-006.
			stressStyle := s.Stress
			if h.Stress >= 140 {
				stressStyle = s.Danger
			}
			row += " " + stressStyle.Render(padRight(fmt.Sprintf("%d/200", h.Stress), c.ST))
		}
		lines = append(lines, row)
	}
	// Textual legend makes fallen/downed states distinguishable without
	// color. Preserve bag usage; include relic name when there is room.
	bag := fmt.Sprintf("🎒 %d/%d", len(m.Bag), m.currentBagCapacity())
	var states []string
	if dead {
		states = append(states, "X "+T(m.Lang, "ui.dead"))
	}
	if downed {
		states = append(states, "! "+T(m.Lang, "ui.downed"))
	}
	summary := strings.Join(states, " | ")
	if summary != "" {
		summary += " | "
	}
	summary += bag
	relic := T(m.Lang, "ui.none")
	if m.Relic != nil {
		relic = T(m.Lang, m.Relic.NameKey)
	}
	relic = " | " + T(m.Lang, "ui.relic_short") + ": " + relic
	if terminalCellWidth(summary+relic) <= width {
		summary += relic
	}
	lines = append(lines, s.Subtle.Render(truncatePlain(summary, width)))
	return normalizeLines(strings.Join(lines, "\n"), width, height)
}
