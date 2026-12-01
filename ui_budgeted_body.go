package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// All sizes are outer sizes. Prefer complete card rows when there is
// room for the map; otherwise use a compact all-hero roster.
type playingFramePlan struct {
	Budget FrameBudget
	Columns, CardWidth int
	CardMode CardMode
	CompactParty bool
	ContextStrip bool
}

func (m Model) planPlayingFrame(width, height int) playingFramePlan {
	// Reserve the two status rows even outside combat, so encounter
	// transitions never move the map, roster or journal.
	base := planFrameBudget(width, height, true, 0)
	p := playingFramePlan{Budget: base}
	if base.TooSmall {
		return p
	}
	p.Columns = 2
	p.CardMode = CardCompact
	if base.Mode == LayoutLandscape {
		p.Columns = landscapeCardsPerRow(width - 2)
	}
	p.CardWidth = width / p.Columns
	switch base.Mode {
	case LayoutLandscape:
		if height >= 48 && width >= 120 {
			p.CardMode = detectCardMode(p.CardWidth - 4)
		} else if height >= 48 && width >= 95 {
			p.CardMode = CardMedium
		}
	case LayoutPortraitWide:
		if height >= 56 && p.CardWidth >= 24 {
			p.CardMode = CardMedium
		}
	}
	// The old portrait layouts contain a pack/status strip. Keep it in
	// the budget when there is no sidebar, independently of the target row.
	p.ContextStrip = base.ContextColumns == 0
	extra := 0
	if p.ContextStrip {
		extra = 1
	}
	cardCount := len(m.Party) + 1 // party/relic banner
	fullRows := ((cardCount + p.Columns - 1) / p.Columns) * cardOuterHeight(p.CardMode)
	p.Budget = planFrameBudget(width, height, true, fullRows+extra)
	if p.Budget.PartyRows < fullRows+extra || (height <= 35 && p.Budget.MapRows < 10) {
		p.CompactParty = true
		p.Budget = planFrameBudget(width, height, true, compactRosterHeight(len(m.Party))+extra)
	}
	// Leave one real terminal column unused on wide windows, while
	// preserving the original responsive breakpoints. This avoids writing
	// the rightmost cell and reduces terminal autowrap/scroll artifacts.
	if width >= 80 {
		p.Budget.Width--
		p.Budget.MapColumns--
		p.CardWidth = p.Budget.Width/p.Columns
	}
	return p
}

func (m Model) renderBudgetedBody(width, height int) (string, FrameBudget) {
	p := m.planPlayingFrame(width, height)
	b := p.Budget
	if b.TooSmall {
		return "", b
	}
	styles := m.themeStyles()
	biome := getBiome(m.Floor)
	floor := fmt.Sprintf("🏰 %s %d: %s", T(m.Lang, "ui.floor"), m.Floor, T(m.Lang, "biome."+string(biome.Name)))
	if m.InTown {
		floor = fmt.Sprintf("🏰 %s %d: [%s]", T(m.Lang, "ui.floor"), m.Floor, T(m.Lang, "town.camp"))
	}
	gold := fmt.Sprintf(" | 💰 %dG", m.Gold)
	if m.Combat==nil && (!m.InTown || (m.Town!=nil && m.TownWalking)) {
		p:=m.planMapPresentation(b.MapColumns-2,b.MapRows-2)
		gold += " | "+m.mapScaleHint(p)
	}
	header := styles.Title.Render(truncatePlain(floor, b.Width-terminalCellWidth(gold))) + styles.Gold.Render(gold)
	header = truncateStyledLine(header, b.Width)

	innerW, innerH := b.MapColumns-2, b.MapRows-2
	var mapContent string
	if m.manualTownService() {
		mapContent = m.renderTownTransactionPanel(innerW, innerH)
	} else if m.autoTownService() {
		mapContent = m.renderAutoServicePanel(innerW, innerH)
	} else {
		mapContent = m.renderPlayingMap(innerW, innerH)
	}
	// Town services are older nested screens and can exceed their proposed
	// inner sizes. Normalize their contents before drawing the outer frame.
	// Their own compact navigation is a later screen-specific task.
	mapBox := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.PaneBorder).
		Width(innerW).Height(innerH).
		Render(normalizeLines(mapContent, innerW, innerH))
	top := mapBox
	if b.ContextColumns > 0 {
		top = lipgloss.JoinHorizontal(lipgloss.Top, mapBox, m.renderBudgetedContext(b.ContextColumns, b.MapRows))
	}

	var blocks []string
	blocks = append(blocks, header, top)
	partyRows := b.PartyRows
	if p.ContextStrip {
		blocks = append(blocks, m.renderEnemyStrip(b.Width))
		partyRows--
	}
	if p.CompactParty {
		blocks = append(blocks, m.renderCompactRoster(b.Width, partyRows))
	} else {
		blocks = append(blocks, m.renderFullPartyRows(p))
	}
	blocks = append(blocks, m.renderLogBox(b.Width-2, b.LogRows))
	// Join lines without inflating a short block or wrapping at a byte count.
	return strings.Join(blocks, "\n"), b
}

func (m Model) renderBudgetedContext(width, height int) string {
	innerW, innerH := width-2, height-2
	s := m.themeStyles()
	var lines []string
	if m.Combat != nil {
		lines = m.renderRightContentLines(innerW, innerH)
	} else {
		quest := T(m.Lang, m.CurrentQuest.TitleKey)
		badge := s.Subtle.Render(fmt.Sprintf("[%d/%d]", m.CurrentQuest.Current, m.CurrentQuest.TargetCount))
		if m.CurrentQuest.Completed {
			badge = s.Heal.Render(fmt.Sprintf("[%s]", T(m.Lang, "ui.turn_in")))
		}
		lines = append(lines, "📜 "+truncatePlain(quest, max(1, innerW-terminalCellWidth(badge)-3))+" "+badge)
		if innerH >= 4 {
			lines = append(lines, s.Subtle.Render(strings.Repeat("─", innerW)))
		}
		lines = append(lines, m.renderRightContentLines(innerW, max(0, innerH-len(lines)))...)
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(s.PaneBorder).Width(innerW).Height(innerH).
		Render(normalizeLines(strings.Join(lines, "\n"), innerW, innerH))
}

// Keep the existing adaptive columns and row-major order. Every populated
// row divides the same outer budget, including the final partial row.
// The renderer has no explicit horizontal gap; the card's padding is inside
// its border, so no additional separator is introduced.
func partyCardRowWidths(width, count int) []int {
	if count <= 0 {
		return nil
	}
	out := make([]int, count)
	for i := range out {
		out[i] = width / count
		if i < width%count {
			out[i]++
		}
	}
	return out
}

func (m Model) renderFullPartyRows(p playingFramePlan) string {
	count := len(m.Party) + 1
	var rows []string
	for start := 0; start < count; start += p.Columns {
		n := min(p.Columns, count-start)
		widths := partyCardRowWidths(p.Budget.Width, n)
		cards := make([]string, 0, n)
		for j, width := range widths {
			index := start + j
			if index < len(m.Party) {
				cards = append(cards, m.renderHeroCard(m.Party[index], width, p.CardMode))
			} else {
				cards = append(cards, m.renderPartyBanner(width, p.CardMode))
			}
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cards...))
	}
	return strings.Join(rows, "\n")
}
