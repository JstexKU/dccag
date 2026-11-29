package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// All sizes are outer sizes. Use complete card rows, or a small interim
// roster when the full card block would consume the mandatory map/log area.
type playingFramePlan struct {
	Budget FrameBudget
	Columns, CardWidth int
	CardMode CardMode
	CompactParty bool
	ContextStrip bool
}

func (m Model) planPlayingFrame(width, height int) playingFramePlan {
	base := planFrameBudget(width, height, m.Combat != nil, 0)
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
	p.Budget = planFrameBudget(width, height, m.Combat != nil, fullRows+extra)
	if p.Budget.PartyRows < fullRows+extra {
		p.CompactParty = true
		p.Budget = planFrameBudget(width, height, m.Combat != nil, len(m.Party)+1+extra)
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
	header := styles.Title.Render(truncatePlain(floor, b.Width-terminalCellWidth(gold))) + styles.Gold.Render(gold)
	header = truncateStyledLine(header, b.Width)

	innerW, innerH := b.MapColumns-2, b.MapRows-2
	mapContent := m.renderMap(innerW, innerH)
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
		blocks = append(blocks, m.renderInterimRoster(b.Width, partyRows))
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
	quest := T(m.Lang, m.CurrentQuest.TitleKey)
	badge := s.Subtle.Render(fmt.Sprintf("[%d/%d]", m.CurrentQuest.Current, m.CurrentQuest.TargetCount))
	if m.CurrentQuest.Completed {
		badge = s.Heal.Render(fmt.Sprintf("[%s]", T(m.Lang, "ui.turn_in")))
	}
	var lines []string
	lines = append(lines, "📜 "+truncatePlain(quest, max(1, innerW-terminalCellWidth(badge)-3))+" "+badge)
	if innerH >= 4 {
		lines = append(lines, s.Subtle.Render(strings.Repeat("─", innerW)))
	}
	lines = append(lines, m.renderRightContentLines(innerW, max(0, innerH-len(lines)))...)
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(s.PaneBorder).Width(innerW).Height(innerH).
		Render(normalizeLines(strings.Join(lines, "\n"), innerW, innerH))
}

func (m Model) renderFullPartyRows(p playingFramePlan) string {
	cards := make([]string, 0, len(m.Party)+1)
	for _, hero := range m.Party {
		cards = append(cards, m.renderHeroCard(hero, p.CardWidth, p.CardMode))
	}
	cards = append(cards, m.renderPartyBanner(p.CardWidth, p.CardMode))
	var rows []string
	for i := 0; i < len(cards); i += p.Columns {
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cards[i:min(len(cards), i+p.Columns)]...))
	}
	return strings.Join(rows, "\n")
}

// Interim compact list: keep every hero addressable until UX-004.03
// introduces its dedicated compact party component. Do not change stats.
func (m Model) renderInterimRoster(width, height int) string {
	s := m.themeStyles()
	lines := []string{s.Gold.Render(truncatePlain(T(m.Lang, "viewport.roster"), width))}
	for i, hero := range m.Party {
		marker := " "
		if m.Combat != nil && m.pendingHero() == hero {
			marker = "▶"
		}
		prefix := fmt.Sprintf("%s%d ", marker, i+1)
		status := fmt.Sprintf(" HP %d/%d", hero.HP, hero.MaxHP)
		style := s.StatText
		if hero.IsDead {
			status = " " + T(m.Lang, "ui.dead")
			style = s.Danger
		} else if hero.IsDowned {
			style = s.Danger
		}
		name := truncatePlain(hero.FullName(m.Lang), max(0, width-terminalCellWidth(prefix+status)))
		lines = append(lines, style.Render(truncateStyledLine(prefix+name+status, width)))
	}
	return normalizeLines(strings.Join(lines, "\n"), width, height)
}
