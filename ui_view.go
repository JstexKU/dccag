package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderRightContentLines(innerRightW, maxLines int) []string {
	var lines []string
	if m.Combat != nil {
		lines = append(lines, m.themeStyles().Danger.Render(shortenItemName(T(m.Lang, "combat.enemy_pack")+":", innerRightW)))
		availRows := max(1, maxLines-1)
		displayed := 0
		for _, mob := range m.Combat.Pack.Members {
			if displayed >= availRows {
				break
			}
			hpText := fmt.Sprintf("%d/%d", mob.HP, mob.MaxHP)
			if mob.IsDead {
				hpText = T(m.Lang, "ui.dead")
			}
			barWidth := 4
			mobBar := renderBar(mob.HP, mob.MaxHP, barWidth, m.themeStyles().DangerColor, m.themeStyles().BarEmpty)
			hpBadge := m.themeStyles().StatText.Render(fmt.Sprintf("[%s]", hpText))
			rightBlock := fmt.Sprintf("%s %s", mobBar, hpBadge)
			rightBlockWidth := (barWidth + 2) + 1 + (terminalCellWidth(hpText) + 2)
			availName := max(4, innerRightW-rightBlockWidth-3)
			mobName := shortenItemName(m.monsterName(mob), availName)
			mobNamePadded := padRight(mobName, availName)
			marker := "•"
			if m.ManualMode && mob == m.pickTarget() {
				marker = "▶"
			}
			lines = append(lines, fmt.Sprintf("%s %s %s", marker, mobNamePadded, rightBlock))
			displayed++
		}
	} else if m.InTown {
		lines = append(lines, m.themeStyles().TownArt.Render(shortenItemName(T(m.Lang, "town.management")+":", innerRightW)))
		lines = append(lines, shortenItemName(fmt.Sprintf("⚒ %s: %s.%d", T(m.Lang, m.TownEst.SmithyKey), T(m.Lang, "ui.level_short"), m.Legacy.SmithyLevel), innerRightW))
		lines = append(lines, shortenItemName(fmt.Sprintf("🎒 %s: %s.%d", T(m.Lang, m.TownEst.TanneryKey), T(m.Lang, "ui.level_short"), m.Legacy.TanneryLevel), innerRightW))
		lines = append(lines, shortenItemName(fmt.Sprintf("🏛️ %s: %s.%d", T(m.Lang, m.TownEst.ChurchKey), T(m.Lang, "ui.level_short"), m.Legacy.ChurchLevel), innerRightW))
		lines = append(lines, shortenItemName(fmt.Sprintf("🍻 %s: %s.%d", T(m.Lang, m.TownEst.TavernKey), T(m.Lang, "ui.level_short"), m.Legacy.TavernLevel), innerRightW))
		lines = append(lines, shortenItemName(fmt.Sprintf("%s: %d/%d", T(m.Lang, "ui.bag"), len(m.Bag), m.currentBagCapacity()), innerRightW))
	} else {
		lines = append(lines, m.themeStyles().Accent.Render(shortenItemName(T(m.Lang, "ui.scouting")+":", innerRightW)))
		lines = append(lines, shortenItemName(fmt.Sprintf("%s: %d", T(m.Lang, "stats.total_steps"), m.Stats.TotalSteps), innerRightW))
		lines = append(lines, shortenItemName(fmt.Sprintf("%s: %d", T(m.Lang, "stats.chests_opened"), m.Stats.ChestsOpened), innerRightW))
	}
	return lines
}

func (m Model) renderEnemyStrip(width int) string {
	if m.Combat == nil {
		if m.InTown {
			return m.themeStyles().Subtle.Render(shortenItemName(T(m.Lang, "town.management")+
				fmt.Sprintf(" | ⚒%d 🎒%d 🏛%d 🍻%d",
					m.Legacy.SmithyLevel, m.Legacy.TanneryLevel,
					m.Legacy.ChurchLevel, m.Legacy.TavernLevel), width))
		}
		return m.themeStyles().Subtle.Render(shortenItemName(
			fmt.Sprintf("%s: %d | %s: %d",
				T(m.Lang, "stats.total_steps"), m.Stats.TotalSteps,
				T(m.Lang, "stats.chests_opened"), m.Stats.ChestsOpened), width,
		))
	}

	var parts []string
	if width >= 55 {
		parts = append(parts, m.themeStyles().Danger.Render(T(m.Lang, "combat.enemy_pack")+":"))
	} else {
		parts = append(parts, m.themeStyles().Danger.Render("⚔"))
	}

	for _, mob := range m.Combat.Pack.Members {
		if mob.IsDead {
			continue
		}
		hpStr := fmt.Sprintf("%s %d/%d", m.monsterName(mob), mob.HP, mob.MaxHP)
		if m.ManualMode && mob == m.pickTarget() {
			hpStr = "▶" + hpStr
		}
		parts = append(parts, hpStr)
	}
	joined := strings.Join(parts, "  ")
	return truncateStyledLine(joined, width)
}

func (m Model) View() string {
	return m.applySymbolProfile(m.renderFrame())
}

func (m Model) renderFrame() string {
	if b := planFrameBudget(m.TermWidth, m.TermHeight, m.Combat != nil, 0); b.TooSmall {
		return m.renderSmallViewport(b)
	}
	if m.State == StateMenu {
		return m.renderMenuScreen()
	}
	if m.State == StateDefeat {
		return m.renderStatsScreen(T(m.Lang, "defeat.title"), m.themeStyles().DangerColor)
	}
	if m.State == StateStatsManual {
		return m.renderStatsScreen(T(m.Lang, "stats.manual_title"), m.themeStyles().GoldColor)
	}
	if m.State == StateInfoBook {
		return m.renderInfoBookScreen()
	}
	if m.State == StateArmory {
		return m.renderArmoryScreen()
	}
	if m.State == StateCharacter {
		return m.renderCharacterScreen()
	}
	if m.State == StateLibrary {
		return m.renderLibraryScreen(m.TermWidth, m.TermHeight)
	}
	if m.State == StateTactics {
		return m.renderTacticsScreen()
	}
	if m.State == StateCreator {
		return m.renderCreatorScreen()
	}

	body, budget := m.renderBudgetedBody(m.TermWidth, m.TermHeight)
	return m.withFixedControls(body, budget)
}

// Keep the existing layout entry points for callers and tests; all three
// now share one outer-dimension budget instead of separate height estimates.
func (m Model) renderLandscape(termW, termH int) string {
	body, _ := m.renderBudgetedBody(termW, termH)
	return body
}

func (m Model) renderPortraitWide(termW, termH int) string {
	body, _ := m.renderBudgetedBody(termW, termH)
	return body
}

func (m Model) renderPortrait(termW, termH int) string {
	body, _ := m.renderBudgetedBody(termW, termH)
	return body
}

func (m Model) renderLogBox(innerW, boxH int) string {
	if boxH < minLogRows {
		boxH = minLogRows
	}
	contentH := max(1, boxH-3)

	var logContent strings.Builder
	totalLogs := len(m.Logs)
	endIdx := totalLogs - m.LogScroll
	if endIdx > totalLogs {
		endIdx = totalLogs
	}
	if endIdx < contentH {
		endIdx = min(totalLogs, contentH)
	}
	startIdx := max(0, endIdx-contentH)

	for i := 0; i < contentH; i++ {
		curIdx := startIdx + i
		if curIdx < endIdx && curIdx < totalLogs {
			logContent.WriteString(fmt.Sprintf("> %s\n", renderShortLogEntry(m.Logs[curIdx], max(0, innerW-terminalCellWidth("> ")), m.themeStyles())))
		} else {
			logContent.WriteString("\n")
		}
	}

	scrollBadge := ""
	if m.LogScroll > 0 {
		scrollBadge = fmt.Sprintf(" (-%d)", m.LogScroll)
	}
	logBoxTitle := fmt.Sprintf("📜 %s%s", T(m.Lang, "ui.chronicles"), scrollBadge)

	body := fmt.Sprintf(
		"%s\n%s",
		m.themeStyles().Subtle.Render(shortenItemName(logBoxTitle, innerW)),
		strings.TrimRight(logContent.String(), "\n"),
	)

	return lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(m.themeStyles().LogBorder).
		Width(innerW).
		Height(boxH - 2).
		Render(normalizeLines(body, innerW, boxH-2))
}

func (m Model) renderControls(width int) string {
	if text, urgent := m.manualControlsText(); text != "" {
		if urgent {
			return m.themeStyles().Accent.Render(shortenItemName(text, width))
		}
		return m.themeStyles().Subtle.Render(shortenItemName(text, width))
	}
	controlsText := T(m.Lang, "ui.controls_main")
	return m.themeStyles().Subtle.Render(shortenItemName(controlsText, width))
}