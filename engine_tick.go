package main

// tickAction describes the next scheduling decision without depending on
// Bubble Tea messages, commands or wall-clock timers.
type tickAction uint8

const (
	tickStop tickAction = iota
	tickContinue
	tickDefeat
	tickMenu
	tickStartGame
	tickReset
)

type tickResult struct {
	action tickAction
	delayMS int
}

// advanceAutomaticTick processes one logical timer event. A stale tick or
// an inactive screen must not mutate gameplay or restart a timer chain.
func (m *Model) advanceAutomaticTick(gen int) tickResult {
	if gen != m.TickGen || m.State != StatePlaying || !m.AutoMode {
		return tickResult{}
	}
	if m.manualDungeon() && (m.Combat == nil || m.awaitingCommand()) {
		return tickResult{action: tickContinue, delayMS: m.SpeedMs}
	}
	if m.ManualMode && m.InTown {
		return tickResult{action: tickContinue, delayMS: m.tickDelay()}
	}
	m.step()
	if m.State == StateDefeat {
		return tickResult{action: tickDefeat}
	}
	return tickResult{action: tickContinue, delayMS: m.tickDelay()}
}

// advancePausedStep performs the explicit single-step action without
// accidentally enabling automated movement in manual mode.
func (m *Model) advancePausedStep() tickResult {
	if m.State != StatePlaying || m.AutoMode || m.awaitingCommand() {
		return tickResult{}
	}
	if m.ManualMode && (m.InTown || m.Combat == nil) {
		return tickResult{}
	}
	m.step()
	if m.State == StateDefeat {
		return tickResult{action: tickDefeat}
	}
	return tickResult{}
}

func (m *Model) advanceMenuTick(gen int) tickResult {
	if gen != m.MenuGen || m.State != StateMenu {
		return tickResult{}
	}
	m.MenuCountdown--
	if m.MenuCountdown <= 0 {
		m.State = StatePlaying
		return tickResult{action: tickStartGame, delayMS: m.SpeedMs}
	}
	return tickResult{action: tickMenu}
}

func (m *Model) advanceDefeatTick() tickResult {
	if m.State != StateDefeat {
		return tickResult{}
	}
	m.RestartCountdown--
	if m.RestartCountdown <= 0 {
		return tickResult{action: tickReset}
	}
	return tickResult{action: tickDefeat}
}
