package main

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
