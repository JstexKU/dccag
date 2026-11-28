package main

// playerAction is a logical input, independent of keyboard bindings and timers.
type playerAction uint8

const (
	actionUnknown playerAction = iota
	actionUp
	actionDown
	actionLeft
	actionRight
	actionCamp
	actionLeave
	actionStrike
	actionSkill
	actionGuard
	actionPotionMenu
	actionCancel
	actionSelectPotion
)

type actionInput struct {
	kind playerAction
	index int // zero-based potion slot
}

func (a actionInput) direction() (dx, dy int, ok bool) {
	switch a.kind {
	case actionUp:
		return 0, -1, true
	case actionDown:
		return 0, 1, true
	case actionLeft:
		return -1, 0, true
	case actionRight:
		return 1, 0, true
	default:
		return 0, 0, false
	}
}

func (m *Model) performManualAction(a actionInput) (tickResult, bool) {
	if !m.manualDungeon() {
		return tickResult{}, false
	}
	if m.Combat == nil {
		if dx, dy, ok := a.direction(); ok {
			m.manualMove(dx, dy)
		} else {
			switch a.kind {
			case actionCamp:
				m.manualCamp()
			case actionLeave:
				m.manualLeave()
			default:
				return tickResult{}, false
			}
		}
		if m.State == StateDefeat {
			return tickResult{action: tickDefeat}, true
		}
		return tickResult{}, true
	}

	c := m.Combat
	hero := m.pendingHero()
	awaiting := hero != nil && c.Cmd.Kind == CmdNone
	if c.PotionMenu && awaiting {
		switch a.kind {
		case actionCancel, actionPotionMenu:
			c.PotionMenu = false
		case actionLeft:
			m.cyclePotionTarget(-1)
		case actionRight:
			m.cyclePotionTarget(1)
		case actionSkill:
			// Consume the action instead of pausing while the menu is open.
		case actionSelectPotion:
			if a.index >= 0 && a.index < len(hero.Potions) {
				c.Cmd = ManualCmd{Kind: CmdPotion, PotionIdx: a.index, Target: c.PotionTo}
				return m.commitManualAction(), true
			}
		default:
			return tickResult{}, false
		}
		return tickResult{}, true
	}

	switch a.kind {
	case actionLeft:
		m.cycleFocus(-1)
		return tickResult{}, true
	case actionRight:
		m.cycleFocus(1)
		return tickResult{}, true
	}
	if !awaiting {
		return tickResult{}, false
	}
	switch a.kind {
	case actionStrike:
		c.Cmd = ManualCmd{Kind: CmdStrike}
	case actionSkill:
		c.Cmd = ManualCmd{Kind: CmdSkill}
	case actionGuard:
		c.Cmd = ManualCmd{Kind: CmdGuard}
	case actionPotionMenu:
		if len(hero.Potions) == 0 {
			m.addLog(subtleStyle.Render(T(m.Lang, "ctl.potion_none", hero.DisplayName(m.Lang))))
		} else {
			c.PotionMenu = true
			c.PotionTo = hero
		}
		return tickResult{}, true
	default:
		return tickResult{}, false
	}
	return m.commitManualAction(), true
}

func (m *Model) commitManualAction() tickResult {
	m.step()
	if m.State == StateDefeat {
		return tickResult{action: tickDefeat}
	}
	return tickResult{}
}

func (m *Model) performTownWalkAction(a actionInput) bool {
	if m.State != StatePlaying || !m.ManualMode || !m.InTown || !m.TownWalking {
		return false
	}
	dx, dy, ok := a.direction()
	if !ok {
		return false
	}
	m.townManualMove(dx, dy)
	return true
}
