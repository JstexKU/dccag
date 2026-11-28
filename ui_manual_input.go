package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// manualActionForKey is the terminal binding table. Game rules and context
// validation belong to performManualAction and performTownWalkAction.
func manualActionForKey(key string) actionInput {
	switch key {
	case "up":
		return actionInput{kind: actionUp}
	case "down":
		return actionInput{kind: actionDown}
	case "left":
		return actionInput{kind: actionLeft}
	case "right":
		return actionInput{kind: actionRight}
	case "c":
		return actionInput{kind: actionCamp}
	case "x":
		return actionInput{kind: actionLeave}
	case "a":
		return actionInput{kind: actionStrike}
	case " ", "enter":
		return actionInput{kind: actionSkill}
	case "d":
		return actionInput{kind: actionGuard}
	case "p":
		return actionInput{kind: actionPotionMenu}
	case "esc":
		return actionInput{kind: actionCancel}
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		return actionInput{kind: actionSelectPotion, index: int(key[0] - '1')}
	default:
		return actionInput{}
	}
}

// toggleManual restarts the terminal timer after changing the engine mode.
func (m *Model) toggleManual() tea.Cmd {
	delay := m.changeManualMode()
	return m.restartTicks(delay)
}

// handleManualKey adapts the terminal key to a logical player action.
func (m *Model) handleManualKey(key string) (tea.Cmd, bool) {
	result, handled := m.performManualAction(manualActionForKey(key))
	if result.action == tickDefeat {
		return restartTickCmd(), handled
	}
	return nil, handled
}

// manualControlsText возвращает подсказку по клавишам для нижней строки.
// Второе значение true — игра ждёт действия игрока (подсказка выделяется).
func (m Model) manualControlsText() (string, bool) {
	if m.ManualMode && m.InTown && m.TownWalking {
		return T(m.Lang, "ctl.bar.town_walk"), false
	}
	if !m.manualDungeon() {
		return "", false
	}
	if m.Combat == nil {
		return T(m.Lang, "ctl.bar.explore"), false
	}
	hero := m.pendingHero()
	if hero == nil || m.Combat.Cmd.Kind != CmdNone {
		return T(m.Lang, "ctl.bar.wait"), false
	}
	name := hero.DisplayName(m.Lang)
	if m.Combat.PotionMenu {
		var items []string
		for i, p := range hero.Potions {
			if p != nil {
				items = append(items, fmt.Sprintf("[%d] %s", i+1, getPotionName(*p, m.Lang)))
			}
		}
		to := name
		if m.Combat.PotionTo != nil {
			to = m.Combat.PotionTo.DisplayName(m.Lang)
		}
		return T(m.Lang, "ctl.bar.potion", name, strings.Join(items, " "), to), true
	}
	return T(m.Lang, "ctl.bar.combat", name), true
}