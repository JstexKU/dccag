package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderMenuModeToggle() string {
	modeLabel := T(m.Lang, "menu.mode.auto")
	modeStyle := m.themeStyles().Subtle

	if m.ManualMode {
		modeLabel = T(m.Lang, "menu.mode.manual")
		modeStyle = m.themeStyles().Accent.Copy().Bold(true)
	}

	prefix := T(m.Lang, "menu.mode.prefix")
	return fmt.Sprintf("%s %s", prefix, modeStyle.Render(modeLabel))
}

func (m Model) renderMenuScreen() string {
	termW, termH := m.TermWidth, m.TermHeight
	styles := m.themeStyles()
	width := termW - styles.MenuBox.GetHorizontalFrameSize()
	height := termH - styles.MenuBox.GetVerticalFrameSize()

	isFullMode := termW >= 120 && termH >= 28
	isMediumMode := termW >= 66 && termH >= 24

	var sb strings.Builder
	var art, intro []string

	switch {
	case isFullMode:
		// 1. Полноразмерный режим (Wide / Tall)
		castleLines := []string{
			`         / \                                                 / \       `,
			`        /   \                  |>>>                         /   \      `,
			`       /_____\                 |                           /_____\     `,
			`      |  .-.  |            _  _|_  _                      |  .-.  |    `,
			`      |  | |  |           |;|_|;|_|;|                     |  | |  |    `,
			`      |  '-'  |           \\.    .  /                     |  '-'  |    `,
			`      |       |            \\:  .  /                      |       |    `,
			`    ,-'-------'-,           ||:   |                     ,-'-------'-,  `,
			`  ,'  /═══════\  '.         ||:.  |                   ,'  /═══════\  '.`,
			` /   /         \   \        ||:  .|                  /   /         \   \`,
			`|   |           |   |       ||:   | ____            |   |           |   |`,
			`|   |           |   |       ||: , !_|__|            |   |           |   |`,
			`|===|===========|===|   ____||_ | |    |            |===|===========|===|`,
			`|   |   DCCAG   |   |  |___|__|_|_|_   |  ____      |   |   DCCAG   |   |`,
			`|   |           |   |      |        |  | |____|     |   |           |   |`,
			`|___|___________|___|      |________|__|_|    |     |___|___________|___|`,
			`  [═══════════════]           /════════\  |___|       [═══════════════]  `,
		}
		art = castleLines
		sb.WriteString(styles.Title.Render(T(m.Lang, "menu.title")+" "+displayVersion()) + "\n")

		introText := T(m.Lang, "menu.welcome") + "\n" +
			T(m.Lang, "menu.goal") + "\n\n" +
			m.themeStyles().Quest.Render(T(m.Lang, "menu.features")) + "\n" +
			" • " + T(m.Lang, "menu.feature.lang") + "\n" +
			" • " + T(m.Lang, "menu.feature.classes") + "\n" +
			" • " + T(m.Lang, "menu.feature.places", T(m.Lang, m.TownEst.TavernKey), T(m.Lang, m.TownEst.SmithyKey)) + "\n" +
			" • " + T(m.Lang, "menu.feature.evac")
		intro = wrapScrollableRows(strings.Split(introText, "\n"), width)
		textBlock := styles.Danger.Render(T(m.Lang, "menu.autostart", m.MenuCountdown)) + "\n" +
			m.themeStyles().Heal.Render(T(m.Lang, "menu.start_now")) + "\n" +
			m.renderMenuModeToggle() + "\n" + m.themeHint() + "  " + m.symbolHint() + "\n" +
			m.themeStyles().Accent.Render(T(m.Lang, "menu.switch_lang")) + "   " + m.menuHeroKeys() + "\n" +
			m.themeStyles().Subtle.Render(T(m.Lang, "menu.speed_quit"))
		sb.WriteString(textBlock)
		if line := m.menuHeroLine(); line != "" {
			sb.WriteString("\n" + line)
		}

	case isMediumMode:
		// 2. Средний режим
		logoLines := []string{
			`╔══════════════════════════════╗`,
			`║ ░░░░▄ ▄░░░ ▄░░░  ▄░░░▄ ▄░░░  ║`,
			`║ ░░ ░░ ░░ ▀ ░░ ▀  ░░ ░░ ░░ ▀  ║`,
			`║ ▒▒ ▒▒ ▒▒   ▒▒    ▒▒▒▒▒ ▒▒ ▄▄ ║`,
			`║ ▓█ ▓█ ▓█   ▓█    ▓█ ▓█ ▓█ ▓█ ║`,
			`║ ▄▄ ▄▄ ▄▄   ▄▄    ▄▄ ▄▄ ▄▄ ▄▄ ║`,
			`║ ░░ ░░ ░░   ░░    ░░ ░░ ░░ ░░ ║`,
			`║ ▒▒ ▒▒ ▒▒ ▄ ▒▒ ▄  ▒▒ ▒▒ ▒▒ ▒▒ ║`,
			`║ ▓▓▓▓▀ ▀▓▓▓ ▀▓▓▓ ▄▓▓ ▓▓ ▀▓▓▓▓ ║`,
			`╚══════════════════════════════╝`,
		}
		art = logoLines
		sb.WriteString(styles.Title.Render("DCCAG "+displayVersion()) + "\n")

		timerStr := m.themeStyles().Danger.Render(T(m.Lang, "menu.timer.medium", m.MenuCountdown))
		startBtn := m.themeStyles().Heal.Render(T(m.Lang, "menu.start.medium"))

		sb.WriteString(startBtn + "    " + timerStr + "\n")
		sb.WriteString(m.renderMenuModeToggle() + "\n" + m.themeHint() + "  " + m.symbolHint() + "\n\n")
		if line := m.menuHeroLine(); line != "" {
			sb.WriteString(line + "\n")
		}
		sb.WriteString(m.themeStyles().Accent.Render(T(m.Lang, "menu.lang.medium")) + "  " + m.menuHeroKeys() + "\n")
		sb.WriteString(m.themeStyles().Subtle.Render("[Q] " + T(m.Lang, "ui.quit")))

	default:
		// 3. Компактный режим (Ширина < 66 или Высота < 24)
		headerTitle := "⚔ DCCAG " + displayVersion() + " ⚔"
		tagline := T(m.Lang, "menu.tagline")

		sb.WriteString(m.themeStyles().Title.Render(headerTitle) + "\n")
		sb.WriteString(m.themeStyles().Subtle.Render(tagline) + "\n\n")

		timerStr := m.themeStyles().Danger.Render(T(m.Lang, "menu.timer.compact", m.MenuCountdown))
		sb.WriteString(timerStr + "\n")
		sb.WriteString(m.renderMenuModeToggle() + "\n" + m.themeHint() + "\n" + m.symbolHint() + "\n\n")
		if line := m.menuHeroLine(); line != "" {
			sb.WriteString(line + "\n")
		}
		sb.WriteString(m.menuHeroKeys() + "\n")

		sb.WriteString(m.themeStyles().Heal.Render(T(m.Lang, "menu.start.compact")) + "\n")
		sb.WriteString(m.themeStyles().Accent.Render(T(m.Lang, "menu.lang.compact")) + "\n")
		sb.WriteString(m.themeStyles().Subtle.Render("[Q] " + T(m.Lang, "ui.quit")))
	}

	rows := wrapScrollableRows(strings.Split(sb.String(), "\n"), width)
	// Keep room for every action and the countdown before adding artwork or help.
	artFits := len(art) > 0 && len(rows)+len(art)+1 <= height
	introBudget := height - len(rows)
	if artFits {
		introBudget -= len(art) + 1
	}
	if len(intro) > 0 && len(intro)+2 <= introBudget {
		heading := []string{rows[0], ""}
		rows = append(append(append(heading, intro...), ""), rows[1:]...)
	}
	if artFits {
		styledArt := make([]string, len(art))
		for i, line := range art {
			styledArt[i] = styles.TownArt.Render(line)
		}
		rows = append(append(styledArt, ""), rows...)
	}
	box := styles.MenuBox.Render(strings.Join(rows, "\n"))
	return lipgloss.Place(termW, termH, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) statsBody() string {
	var sb strings.Builder

	sb.WriteString(m.renderStatsLegacy())
	sb.WriteString(m.renderStatsAchievements())
	sb.WriteString(m.renderStatsSurvivors())

	deadForever, savedList := splitFallenHeroes(m.Stats.FallenHeroes)
	sb.WriteString(m.renderFallenSection("☠️", "stats.fallen_heroes", "stats.no_fallen", deadForever, m.themeStyles().Danger,
		func(f FallenHeroRecord) string { return f.Cause }))
	sb.WriteString("\n")
	sb.WriteString(m.renderFallenSection("✨", "stats.saved_heroes", "stats.no_saved", savedList, m.themeStyles().Heal,
		func(FallenHeroRecord) string { return T(m.Lang, "ui.stabilized") }))

	return sb.String()
}

func (m Model) renderStatsScreen(title string, titleColor lipgloss.Color) string {
	width, _ := m.secondaryViewportSize()
	s := m.themeStyles()
	header := []string{lipgloss.NewStyle().Foreground(titleColor).Bold(true).Render(truncatePlain("═══ "+title+" ═══", width))}
	if m.State == StateDefeat {
		timer := T(m.Lang, "defeat.restart_timer", m.RestartCountdown)
		if terminalCellWidth(timer) > width {
			timer = T(m.Lang, "viewport.defeat.timer", m.RestartCountdown)
		}
		header = append(header, s.Danger.Render(timer))
	}
	return m.renderSecondaryViewport(header, m.secondaryBodyRows(), m.secondaryControls(width))
}

// statsNameColWidth — ширина колонки имён на экране статистики.
const statsNameColWidth = 20

// renderStatsLegacy — раздел «Наследие»: казна, здания столицы, ополчение.
func (m Model) renderStatsLegacy() string {
	var sb strings.Builder
	// 1. Наследие
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "stats.legacy_header") + ":"))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf(" • %s: %s\n",
		T(m.Lang, "stats.legacy_treasury"),
		m.themeStyles().Gold.Render(fmt.Sprintf("%dG", int(float64(m.Gold)*LegacyTaxRate)))))
	sb.WriteString(fmt.Sprintf(" • %s «%s»: %s.%d | %s «%s»: %s.%d\n",
		T(m.Lang, "town.smithy"), T(m.Lang, m.TownEst.SmithyKey), T(m.Lang, "ui.level_short"), m.Legacy.SmithyLevel,
		T(m.Lang, "town.tannery"), T(m.Lang, m.TownEst.TanneryKey), T(m.Lang, "ui.level_short"), m.Legacy.TanneryLevel))
	sb.WriteString(fmt.Sprintf(" • %s «%s»: %s.%d | %s «%s»: %s.%d\n",
		T(m.Lang, "town.church"), T(m.Lang, m.TownEst.ChurchKey), T(m.Lang, "ui.level_short"), m.Legacy.ChurchLevel,
		T(m.Lang, "town.tavern"), T(m.Lang, m.TownEst.TavernKey), T(m.Lang, "ui.level_short"), m.Legacy.TavernLevel))

	tier := militiaTierForInvestment(m.Legacy.TotalInvested)
	militiaLine := fmt.Sprintf(" • %s: %s (%dG)",
		T(m.Lang, "stats.militia_tier"),
		m.themeStyles().Title.Render(T(m.Lang, tier.TitleKey)),
		m.Legacy.TotalInvested)
	if nxt := nextMilitiaTier(m.Legacy.TotalInvested); nxt != nil {
		militiaLine += fmt.Sprintf(" → %s (%dG)",
			T(m.Lang, nxt.TitleKey), nxt.InvestFloor)
	}
	sb.WriteString(militiaLine + "\n\n")

	return sb.String()
}

// renderStatsAchievements — раздел «Достижения».
func (m Model) renderStatsAchievements() string {
	var sb strings.Builder
	// 2. Достижения
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "stats.achievements_header") + ":"))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf(" • %s: %d | %s: %d | %s: %s\n",
		T(m.Lang, "stats.floors_cleared"), m.Stats.FloorsCleared,
		T(m.Lang, "stats.total_steps"), m.Stats.TotalSteps,
		T(m.Lang, "stats.gold_earned"), m.themeStyles().Gold.Render(fmt.Sprintf("%dG", m.Stats.TotalGoldEarned))))
	sb.WriteString(fmt.Sprintf(" • %s: %d | %s: %d | %s: %d\n\n",
		T(m.Lang, "stats.contracts_closed"), m.Stats.QuestsCompleted,
		T(m.Lang, "stats.upgrades_forged"), m.Stats.UpgradesForged,
		T(m.Lang, "stats.chests_opened"), m.Stats.ChestsOpened))

	return sb.String()
}

// renderStatsSurvivors — раздел «Выжившие бойцы».
func (m Model) renderStatsSurvivors() string {
	var sb strings.Builder
	// 3. Выжившие бойцы
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "stats.survivors_header") + ":"))
	sb.WriteString("\n")
	for _, h := range m.Party {
		if !h.IsDead && !h.IsDowned {
			rawName := shortenItemName(h.FullName(m.Lang), statsNameColWidth)
			paddedName := padRight(rawName, statsNameColWidth)
			raceStr := h.RaceName(m.Lang)
			sb.WriteString(fmt.Sprintf(" • %s (%s %s %d) [%s] (%s:%2d %s:%2d)\n",
				paddedName,
				raceStr, h.ShortClass(m.Lang), h.Level, m.themeStyles().Heal.Render(T(m.Lang, "ui.alive")),
				T(m.Lang, "ui.atk_short"), h.TotalAtk(), T(m.Lang, "ui.def_short"), h.TotalDef()))
		}
	}
	sb.WriteString("\n")

	return sb.String()
}

// splitFallenHeroes делит записи о павших на павших навсегда и спасённых (исцелённых).
func splitFallenHeroes(records []FallenHeroRecord) (deadForever, saved []FallenHeroRecord) {
	for _, f := range records {
		if f.Revived {
			saved = append(saved, f)
		} else {
			deadForever = append(deadForever, f)
		}
	}
	return deadForever, saved
}

// renderFallenSection — список павших или спасённых бойцов: заголовок со счётчиком и строки
// «имя (класс) | этаж | причина». Пустой список заменяется подсказкой emptyKey.
func (m Model) renderFallenSection(icon, headerKey, emptyKey string, list []FallenHeroRecord, nameStyle lipgloss.Style, cause func(FallenHeroRecord) string) string {
	var sb strings.Builder
	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%s %s (%d):", icon, T(m.Lang, headerKey), len(list))))
	sb.WriteString("\n")
	if len(list) == 0 {
		sb.WriteString("   " + m.themeStyles().Subtle.Render(T(m.Lang, emptyKey)) + "\n")
		return sb.String()
	}
	for _, f := range list {
		clsStr := TranslateEnum(m.Lang, "class", string(f.Class)+".short")
		rawName := shortenItemName(f.FullName, statsNameColWidth)
		sb.WriteString(fmt.Sprintf(" • %s (%s) | %s:%d | %s\n",
			nameStyle.Render(padRight(rawName, statsNameColWidth)),
			clsStr, T(m.Lang, "ui.floor"), f.Floor, m.themeStyles().Subtle.Render(cause(f))))
	}
	return sb.String()
}

func (m Model) armoryBody() string {
	var sb strings.Builder

	renderSlotInfo := func(slotName string, it *EquipItem) string {
		if it == nil {
			return fmt.Sprintf("   • %s: %s\n", padRight(slotName, 7), m.themeStyles().Subtle.Render("-"))
		}
		statLabel := T(m.Lang, "ui.def_short")
		if it.Slot == SlotWeapon {
			statLabel = T(m.Lang, "ui.atk_short")
		}
		upg := ""
		if it.UpgradeLevel > 0 {
			upg = fmt.Sprintf("+%d ", it.UpgradeLevel)
		}
		return fmt.Sprintf("   • %s: %s%s (%s %d)\n",
			padRight(slotName, 7), upg, m.themeStyles().Gold.Render(shortenItemName(T(m.Lang, it.BaseNameKey), 18)), statLabel, it.TotalStat())
	}

	for _, h := range m.Party {
		status := m.themeStyles().Heal.Render(fmt.Sprintf("[%s]", T(m.Lang, "ui.alive")))
		if h.IsDead {
			status = m.themeStyles().Danger.Render(fmt.Sprintf("[%s]", T(m.Lang, "ui.dead")))
		}

		heroTitle := shortenItemName(h.FullName(m.Lang), 20)
		if h.TitleKey != "" {
			heroTitle = m.themeStyles().Title.Render(heroTitle)
		}

		sb.WriteString(fmt.Sprintf("👤 %s (%s, %s %d) %s\n", heroTitle, h.RaceName(m.Lang), h.ShortClass(m.Lang), h.Level, status))
		sb.WriteString(renderSlotInfo(T(m.Lang, "slot.weapon"), h.Weapon))
		sb.WriteString(renderSlotInfo(T(m.Lang, "slot.head"), h.Head))
		sb.WriteString(renderSlotInfo(T(m.Lang, "slot.chest"), h.Chest))
		sb.WriteString(renderSlotInfo(T(m.Lang, "slot.legs"), h.Legs))
		sb.WriteString("\n")
	}

	return sb.String()
}

func (m Model) renderArmoryScreen() string {
	width, _ := m.secondaryViewportSize()
	header := []string{m.themeStyles().Gold.Render(truncatePlain(T(m.Lang, "armory.title")+" [E]", width))}
	return m.renderSecondaryViewport(header, m.secondaryBodyRows(), m.secondaryControls(width))
}
