package main

import (
	"fmt"
	"strings"
)

func (m Model) combatEnemyNumber(mob *Monster) int {
	for i, enemy := range m.Combat.Pack.Members {
		if enemy == mob {
			return i + 1
		}
	}
	return 0
}

func (m Model) combatEnemyRows(width, visible int) []string {
	living := m.livingMobs()
	if visible <= 0 || len(living) == 0 {
		return nil
	}
	target := m.pickTarget()
	start := 0
	if len(living) > visible {
		for i, mob := range living {
			if mob == target {
				start = min(max(0, i-visible/2), len(living)-visible)
				break
			}
		}
	}
	rows := make([]string, 0, min(visible, len(living)))
	for _, mob := range living[start:min(len(living), start+visible)] {
		mark := " "
		if mob == target {
			mark = "▶"
		}
		prefix := fmt.Sprintf("%sE%d ", mark, m.combatEnemyNumber(mob))
		hp := fmt.Sprintf(" %d/%d", mob.HP, mob.MaxHP)
		name := padRightTruncate(m.monsterName(mob), max(0, width-terminalCellWidth(prefix+hp)))
		row := prefix + name + hp
		if mob == target {
			row = m.themeStyles().Accent.Render(row)
		}
		rows = append(rows, row)
	}
	return rows
}

func (m Model) combatTurnStatus(width int) string {
	c := m.Combat
	mode := "combat.ui.auto"
	if m.ManualMode {
		mode = "combat.ui.manual"
	}
	if m.awaitingCommand() && c.PotionMenu {
		mode = "combat.ui.potion_mode"
	} else if m.awaitingCommand() {
		mode = "combat.ui.input"
	} else if !m.AutoMode {
		mode = "combat.ui.paused"
	}
	prefix := T(m.Lang, mode)
	if len(c.TurnQueue) == 0 {
		return m.themeStyles().Accent.Render(truncatePlain(prefix, width))
	}
	index := max(0, c.TurnIdx)
	if index >= len(c.TurnQueue) {
		index = 0
	}
	entry := c.TurnQueue[index]
	name := ""
	if entry.Type == CombatantHero && entry.HeroRef != nil {
		name = entry.HeroRef.DisplayName(m.Lang)
	} else if entry.MonsterRef != nil {
		name = m.monsterName(entry.MonsterRef)
	}
	if name != "" {
		if mode == "combat.ui.input" || mode == "combat.ui.potion_mode" {
			prefix += ": " + name
		} else {
			prefix += " | " + T(m.Lang, "combat.ui.actor", name)
		}
	}
	return m.themeStyles().Accent.Render(truncatePlain(prefix, width))
}

func (m Model) combatQueueRows(width int) []string {
	queue := m.Combat.TurnQueue
	start := max(0, m.Combat.TurnIdx)
	if start >= len(queue) {
		start = 0
	}
	entries := make([]string, 0, len(queue)-start)
	for _, entry := range queue[start:] {
		if h := entry.HeroRef; entry.Type == CombatantHero && h != nil && !h.IsDead && !h.IsDowned {
			if i := m.heroIndex(h); i >= 0 {
				entries = append(entries, fmt.Sprintf("H%d", i+1))
			}
		} else if mob := entry.MonsterRef; entry.Type == CombatantMonster && mob != nil && !mob.IsDead {
			entries = append(entries, fmt.Sprintf("E%d", m.combatEnemyNumber(mob)))
		}
	}
	if len(entries) == 0 {
		return nil
	}
	entries[0] = "▶" + entries[0]
	return wordWrap(strings.Join(entries, " "), width)
}

func (m Model) latestCombatAction() string {
	for i := len(m.Logs) - 1; i >= 0; i-- {
		entry := m.Logs[i]
		switch {
		case entry.Key == "combat.log.start":
			return ""
		case entry.Key == "combat.log.affixes" || entry.Key == "combat.log.frost_aura":
			continue
		case strings.HasPrefix(entry.Key, "combat.log."), strings.HasPrefix(entry.Key, "dungeon.log.potion_"),
			entry.Key == "ctl.guard", entry.Key == "ctl.potion_give":
			return entry.text()
		}
	}
	return ""
}

func (m Model) renderCombatOverview(b FrameBudget) string {
	s := m.themeStyles()
	rows := []string{s.Title.Render("[O] " + T(m.Lang, "combat.ui.overview"))}
	if queue := m.combatQueueRows(b.Width); len(queue) > 0 {
		rows = append(rows, s.Subtle.Render(T(m.Lang, "combat.ui.queue")))
		rows = append(rows, queue...)
	}
	mobs := m.livingMobs()
	rows = append(rows, s.Danger.Render(fmt.Sprintf("%s [%d/%d]", T(m.Lang, "combat.enemy_pack"), len(mobs), len(m.Combat.Pack.Members))))
	rows = append(rows, m.combatEnemyRows(b.Width, len(mobs))...)
	if target := m.pickTarget(); target != nil && target.Affix != AffixNone {
		rows = append(rows, s.Subtle.Render(T(m.Lang, affixTitleKey(target.Affix))))
	}
	if action := m.latestCombatAction(); action != "" {
		rows = append(rows, s.Gold.Render(T(m.Lang, "combat.ui.latest")))
		rows = append(rows, wordWrap(action, b.Width)...)
	}
	return m.withFixedControls(strings.Join(rows, "\n"), b)
}
