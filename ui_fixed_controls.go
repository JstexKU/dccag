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
		if m.Combat != nil && !m.InTown {
			lines = append(lines, m.combatTurnStatus(b.Width), m.renderFocusedEnemy(b.Width))
		} else {
			// Do not reclaim these two rows when an encounter ends.
			// Empty lines are intentional and preserve fixed panel anchors.
			lines = append(lines, "", "")
		}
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
	if m.manualTownService() {
		return m.townTransactionControls(width)
	}
	if m.Combat != nil && !m.InTown {
		return m.combatControlRows(width)
	}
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

func (m Model) combatControlRows(width int) []string {
	style := m.themeStyles().Subtle
	flee := T(m.Lang, "combat.ui.flee")
	if m.Combat.FleeCooldown > 0 {
		flee = fmt.Sprintf("F:%d", m.Combat.FleeCooldown)
	}
	var rows []string
	pauseKey := "combat.ui.pause"
	if !m.AutoMode {
		pauseKey = "combat.ui.resume"
	}
	overview := "[O]"
	if width >= 60 {
		overview += " " + T(m.Lang, "combat.ui.overview_key")
	}
	switch {
	case m.awaitingCommand() && m.Combat.PotionMenu:
		style = m.themeStyles().Accent
		rows = m.combatPotionRows(width)
	case m.awaitingCommand():
		style = m.themeStyles().Accent
		tail := " " + flee + " [←/→] [H] " + overview + " [M][Q]"
		potion := T(m.Lang, "combat.ui.potion_key")
		if terminalCellWidth(potion+tail) > width {
			potion = "[P]"
		}
		rows = []string{T(m.Lang, "ctl.fixed.combat.1"), potion + tail}
	case m.ManualMode:
		rows = []string{T(m.Lang, pauseKey) + " | " + flee, "[←/→] [H] " + overview + " [M][Q]"}
	default:
		rows = []string{T(m.Lang, pauseKey) + " | " + flee, T(m.Lang, "combat.ui.auto_keys") + " " + overview + " [Q]"}
	}
	for i, row := range rows {
		rows[i] = style.Render(truncatePlain(row, width))
	}
	return rows
}

// Every usable slot and the selected recipient stay visible at the minimum
// width. Use short resource tags when translated item names cannot fit.
func (m Model) combatPotionRows(width int) []string {
	hero := m.pendingHero()
	var full, short []string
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
		full = append(full, fmt.Sprintf("[%d] %s", i+1, getPotionName(*potion, m.Lang)))
		short = append(short, fmt.Sprintf("[%d]%s", i+1, tag))
	}
	items := strings.Join(full, " | ")
	if items == "" {
		items = T(m.Lang, "combat.ui.empty_belt")
	}
	if terminalCellWidth(items) > width {
		items = strings.Join(short, " ")
	}
	to := hero
	if m.Combat.PotionTo != nil {
		to = m.Combat.PotionTo
	}
	prefix, suffix := "[←/→] ", " [Esc][O][M][Q]"
	name := truncatePlain(to.DisplayName(m.Lang), max(0, width-terminalCellWidth(prefix+suffix)))
	return []string{items, prefix + name + suffix}
}
