package main

import (
	"fmt"
	"strings"
)

// A separate footer prevents the final viewport crop from removing keyboard
// controls or the focused enemy. The body now uses exact FrameBudget row
// allocations; the final bounds check remains defensive.
func (m Model) withFixedControls(body string, b FrameBudget) string {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	bodyRows := b.Height - b.ControlRows - b.TargetRows
	lines := strings.Split(body, "\n")
	lines = lines[:min(bodyRows, len(lines))]
	for i, line := range lines {
		lines[i] = truncateStyledLine(line, b.Width)
	}
	for len(lines) < bodyRows {
		lines = append(lines, "")
	}
	if b.TargetRows > 0 {
		lines = append(lines, m.renderFocusedEnemy(b.Width))
	}
	lines = append(lines, m.fixedControlRows(b.Width)...)
	return strings.Join(lines, "\n")
}

// Shorten only the name; the numeric HP and selection marker have priority.
func (m Model) renderFocusedEnemy(width int) string {
	if m.Combat == nil {
		return ""
	}
	target := m.pickTarget()
	if target == nil {
		return m.themeStyles().Danger.Render(truncatePlain(T(m.Lang, "combat.enemy_pack"), width))
	}
	hp := fmt.Sprintf(" %d/%d", target.HP, target.MaxHP)
	name := truncatePlain(m.monsterName(target), max(0, width-1-terminalCellWidth(hp)))
	return m.themeStyles().Danger.Render("▶" + name + hp)
}

// Pack complete existing hints into two rows rather than cutting through
// bindings. A compact localized variant is used when the full text cannot fit.
func fitControlRows(text string, width int) ([]string, bool) {
	var rows []string
	line := ""
	for _, part := range strings.Split(text, " | ") {
		if terminalCellWidth(part) > width {
			return nil, false
		}
		joined := part
		if line != "" {
			joined = line + " | " + part
		}
		if terminalCellWidth(joined) > width {
			rows = append(rows, line)
			line = part
		} else {
			line = joined
		}
	}
	rows = append(rows, line)
	if len(rows) > 2 {
		return nil, false
	}
	if len(rows) == 1 {
		rows = append(rows, "")
	}
	return rows, true
}

func (m Model) fixedControlRows(width int) []string {
	text, urgent := m.manualControlsText()
	if text == "" {
		text = T(m.Lang, "ui.controls_main")
	}
	if m.InTown && m.ManualMode && m.TownVisit && !m.TownWalking {
		text = T(m.Lang, "ctl.fixed.shop")
	}
	if !strings.Contains(text, "[Q]") {
		text += " | [Q] " + T(m.Lang, "ui.quit")
	}
	rows, fits := fitControlRows(text, width)
	if !fits {
		switch {
		case m.InTown && m.ManualMode && m.TownVisit && !m.TownWalking:
			rows = []string{T(m.Lang, "ctl.fixed.shop"), "[Q] " + T(m.Lang, "ui.quit")}
		case m.InTown && m.ManualMode && m.TownWalking:
			rows = []string{T(m.Lang, "ctl.fixed.town.1"), T(m.Lang, "ctl.fixed.town.2")}
		case m.manualDungeon() && m.Combat != nil && m.awaitingCommand() && m.Combat.PotionMenu:
			rows = m.compactPotionRows(width)
		case m.manualDungeon() && m.Combat != nil && m.awaitingCommand():
			rows = []string{T(m.Lang, "ctl.fixed.combat.1"), T(m.Lang, "ctl.fixed.combat.2")}
		case m.manualDungeon() && m.Combat != nil:
			rows = []string{T(m.Lang, "ctl.fixed.wait.1"), T(m.Lang, "ctl.fixed.wait.2")}
		case m.manualDungeon():
			rows = []string{T(m.Lang, "ctl.fixed.explore.1"), T(m.Lang, "ctl.fixed.explore.2")}
		default:
			rows = []string{T(m.Lang, "ctl.fixed.auto.1"), T(m.Lang, "ctl.fixed.auto.2")}
		}
	}
	style := m.themeStyles().Subtle
	if urgent {
		style = m.themeStyles().Accent
	}
	for i, row := range rows {
		rows[i] = style.Render(truncatePlain(row, width))
	}
	return rows
}

// The full potion descriptions are kept when they fit. Narrow windows
// retain every available numbered slot and recipient, using resource tags.
func (m Model) compactPotionRows(width int) []string {
	hero := m.pendingHero()
	var items []string
	for i, potion := range hero.Potions {
		if i >= 9 || potion == nil {
			continue
		}
		tag := "?"
		switch potion.Type {
		case PotionHP:
			tag = "HP"
		case PotionMP:
			tag = "MP"
		case PotionStress:
			tag = "ST"
		}
		items = append(items, fmt.Sprintf("%d%s", i+1, tag))
	}
	to := hero
	if m.Combat.PotionTo != nil {
		to = m.Combat.PotionTo
	}
	prefix, suffix := "[←/→] ", " [Esc] [Q]"
	name := truncatePlain(to.DisplayName(m.Lang), max(0, width-terminalCellWidth(prefix+suffix)))
	return []string{strings.Join(items, " "), prefix + name + suffix}
}
