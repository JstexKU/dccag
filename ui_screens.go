package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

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

	width, _ := m.secondaryViewportSize()
	s := m.themeStyles()
	if width >= 62 {
		head := padRightTruncate(T(m.Lang, "char.sec.equipment"), 20)
		for _, key := range []string{"slot.weapon", "slot.head", "slot.chest", "slot.legs"} {
			head += " " + padRightTruncate(T(m.Lang, key), 9)
		}
		sb.WriteString(s.Gold.Render(head) + "\n")
		for _, h := range m.Party {
			row := padRightTruncate(h.DisplayName(m.Lang), 20)
			for _, item := range []*EquipItem{h.Weapon, h.Head, h.Chest, h.Legs} {
				value := "-"
				if item != nil { value = fmt.Sprint(item.TotalStat()) }
				row += " " + padRightTruncate(value, 9)
			}
			sb.WriteString(row + "\n")
		}
		sb.WriteString("\n")
	}
	for i, h := range m.Party {
		sb.WriteString(s.Gold.Render(fmt.Sprintf("%d. %s", i+1, h.FullName(m.Lang))) + " " + m.charStatusTag(h) + "\n")
		for _, pair := range []struct {
			slot EquipSlot
			item *EquipItem
		}{{SlotWeapon, h.Weapon}, {SlotHead, h.Head}, {SlotChest, h.Chest}, {SlotLegs, h.Legs}} {
			for _, line := range m.charItemLines(pair.slot, pair.item) {
				sb.WriteString(line + "\n")
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func (m Model) renderArmoryScreen() string {
	width, _ := m.secondaryViewportSize()
	header := []string{m.themeStyles().Gold.Render(truncatePlain(T(m.Lang, "armory.title")+" [E]", width))}
	return m.renderSecondaryViewport(header, m.secondaryBodyRows(), m.secondaryControls(width))
}
