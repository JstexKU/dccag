package main

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type (
	// TickMsg несёт номер поколения цепочки тиков (см. Model.restartTicks).
	TickMsg        struct{ Gen int }
	RestartTickMsg time.Time
	// MenuTickMsg несёт номер поколения таймера меню (см. Model.MenuGen).
	MenuTickMsg struct{ Gen int }
)


func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.EnterAltScreen, menuTickCmd(m.MenuGen))
}

// resetGameStatic translates an expedition reset into a terminal timer command.
func resetGameStatic(m Model) (Model, tea.Cmd) {
	fresh := resetExpedition(m)
	fresh.TerminalState = m.TerminalState.terminalStateForRestart(fresh.CameraPos)
	return fresh, menuTickCmd(fresh.MenuGen)
}

func (m Model) resetGame() (Model, tea.Cmd) {
	return resetGameStatic(m)
}
