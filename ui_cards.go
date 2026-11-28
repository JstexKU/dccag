package main

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"
)

var heroCardDowned = classicStyles.HeroDowned

// resolveCardMode считает внутреннюю ширину карточки, ширину текста и режим отображения;
// явно переданный режим (forceMode) главнее автоопределения по ширине.
func resolveCardMode(cardWidth int, forceMode []CardMode) (innerWidth, textWidth int, mode CardMode) {
	innerWidth = max(14, cardWidth-4)
	textWidth = max(12, innerWidth-2)
	mode = detectCardMode(innerWidth)
	if len(forceMode) > 0 {
		mode = forceMode[0]
	}
	return innerWidth, textWidth, mode
}

func (m Model) renderHeroCard(h *Hero, cardWidth int, forceMode ...CardMode) string {
	innerWidth, textWidth, mode := resolveCardMode(cardWidth, forceMode)
	targetLines := cardContentHeight(mode)

	isActiveTurn := false
	if m.Combat != nil && len(m.Combat.TurnQueue) > 0 {
		idx := m.Combat.TurnIdx
		if idx >= len(m.Combat.TurnQueue) {
			idx = 0
		}
		if m.Combat.TurnQueue[idx].Type == CombatantHero && m.Combat.TurnQueue[idx].HeroRef == h {
			isActiveTurn = true
		}
	}

	var sb strings.Builder

	fullName := h.FullName(m.Lang)
	if h.IsLeader {
		fullName = "★ " + fullName
	}
	nameRaw := shortenItemName(fullName, textWidth)
	nameStr := nameRaw
	if h.TitleKey != "" {
		nameStr = m.themeStyles().Title.Render(nameRaw)
	}
	sb.WriteString(padRightTruncate(nameStr, textWidth) + "\n")

	if h.IsDead {
		sb.WriteString(renderDeadHeroCardThemed(h, textWidth, mode, m.Lang, m.themeStyles()))
	} else if h.IsDowned {
		sb.WriteString(renderDownedHeroCardThemed(h, textWidth, mode, m.Lang, m.themeStyles()))
	} else {
		switch mode {
		case CardWide:
			sb.WriteString(renderWideHeroCard(h, textWidth, m))
		case CardMedium:
			sb.WriteString(renderMediumHeroCard(h, textWidth, m))
		default:
			sb.WriteString(renderCompactHeroCard(h, textWidth, m))
		}
	}

	normalizedBody := normalizeLines(sb.String(), textWidth, targetLines)

	baseStyle := m.themeStyles().HeroCard
	if h.IsDead {
		baseStyle = m.themeStyles().HeroDead
	} else if h.IsDowned {
		baseStyle = m.themeStyles().HeroDowned
	} else if isActiveTurn {
		baseStyle = m.themeStyles().HeroActive
	}

	return baseStyle.
		Width(innerWidth).
		Height(targetLines).
		MaxHeight(targetLines + 2).
		Render(normalizedBody)
}

func renderDeadHeroCard(h *Hero, textWidth int, mode CardMode, lang Language) string {
	return renderDeadHeroCardThemed(h, textWidth, mode, lang, &classicStyles)
}

func renderDeadHeroCardThemed(h *Hero, textWidth int, mode CardMode, lang Language, styles *ThemeStyles) string {
	var sb strings.Builder

	infoLine := fmt.Sprintf("[%s | %s]", h.RaceName(lang), h.ShortClass(lang))
	sb.WriteString(styles.Subtle.Render(padRightTruncate(infoLine, textWidth)) + "\n")
	sb.WriteString(styles.Danger.Render(padRightTruncate(fmt.Sprintf("[%s]", T(lang, "ui.dead")), textWidth)) + "\n")
	sb.WriteString(styles.Subtle.Render(padRightTruncate(h.CauseOfDeath, textWidth)) + "\n")
	sb.WriteString(styles.Subtle.Render(padRightTruncate(fmt.Sprintf("[%s]", T(lang, "ui.left_in_abyss_status")), textWidth)))

	return sb.String()
}

func renderDownedHeroCard(h *Hero, textWidth int, mode CardMode, lang Language) string {
	return renderDownedHeroCardThemed(h, textWidth, mode, lang, &classicStyles)
}

func renderDownedHeroCardThemed(h *Hero, textWidth int, mode CardMode, lang Language, styles *ThemeStyles) string {
	var sb strings.Builder

	infoLine := fmt.Sprintf("[%s | %s %d]", h.RaceName(lang), h.ShortClass(lang), h.Level)
	sb.WriteString(styles.Subtle.Render(padRightTruncate(infoLine, textWidth)) + "\n")
	sb.WriteString(styles.Gold.Render(padRightTruncate(fmt.Sprintf("[%s]", T(lang, "ui.downed")), textWidth)) + "\n")
	sb.WriteString(styles.Danger.Render(padRightTruncate(fmt.Sprintf("%s: 0/%d", T(lang, "ui.hp_short"), h.MaxHP), textWidth)) + "\n")
	sb.WriteString(styles.Subtle.Render(padRightTruncate(fmt.Sprintf("[%s]", T(lang, "ui.awaiting_evac")), textWidth)))

	return sb.String()
}

func renderWideHeroCard(h *Hero, textWidth int, m Model) string {
	var sb strings.Builder

	infoLine := shortenItemName(fmt.Sprintf("[%s | %s %d]", h.RaceName(m.Lang), h.ShortClass(m.Lang), h.Level), textWidth)
	sb.WriteString(m.themeStyles().Subtle.Render(padRightTruncate(infoLine, textWidth)) + "\n")

	barLen := textWidth - 15
	if barLen < 3 {
		barLen = 3
	}

	hpBar := renderBar(h.HP, h.MaxHP, barLen, m.themeStyles().HPColor, m.themeStyles().BarEmpty)
	sb.WriteString(padRightTruncate(fmt.Sprintf("%s%s%d/%d", T(m.Lang, "ui.hp_short"), hpBar, h.HP, h.MaxHP), textWidth) + "\n")

	mpBar := renderBar(h.MP, h.MaxMP, barLen, m.themeStyles().MPColor, m.themeStyles().BarEmpty)
	sb.WriteString(padRightTruncate(fmt.Sprintf("%s%s%d/%d", T(m.Lang, "ui.mp_short"), mpBar, h.MP, h.MaxMP), textWidth) + "\n")

	stressColor := m.themeStyles().StressColor
	if h.Stress >= 140 {
		stressColor = m.themeStyles().DangerColor
	}
	stBar := renderBar(h.Stress, 200, barLen, stressColor, m.themeStyles().BarEmpty)
	sb.WriteString(padRightTruncate(fmt.Sprintf("%s%s%d/200", T(m.Lang, "ui.stress_short"), stBar, h.Stress), textWidth) + "\n")

	sb.WriteString(renderBeltAndStats(h, textWidth, m) + "\n")

	sb.WriteString(renderEquipLineThemed("⚔", h.Weapon, textWidth, m.Lang, m.themeStyles()))
	sb.WriteString(renderEquipLineThemed("🛡", h.Chest, textWidth, m.Lang, m.themeStyles()))
	sb.WriteString(renderEquipLineThemed("🪖", h.Head, textWidth, m.Lang, m.themeStyles()))
	sb.WriteString(renderEquipLineThemed("🥾", h.Legs, textWidth, m.Lang, m.themeStyles()))

	return sb.String()
}

func renderMediumHeroCard(h *Hero, textWidth int, m Model) string {
	var sb strings.Builder

	infoLine := shortenItemName(fmt.Sprintf("[%s | %s %d]", h.RaceName(m.Lang), h.ShortClass(m.Lang), h.Level), textWidth)
	sb.WriteString(m.themeStyles().Subtle.Render(padRightTruncate(infoLine, textWidth)) + "\n")

	barLen := textWidth - 9
	if barLen < 3 {
		barLen = 3
	}

	hpBar := renderBar(h.HP, h.MaxHP, barLen, m.themeStyles().HPColor, m.themeStyles().BarEmpty)
	sb.WriteString(padRightTruncate(fmt.Sprintf("%s%s%d", T(m.Lang, "ui.hp_short"), hpBar, h.HP), textWidth) + "\n")

	mpBar := renderBar(h.MP, h.MaxMP, barLen, m.themeStyles().MPColor, m.themeStyles().BarEmpty)
	sb.WriteString(padRightTruncate(fmt.Sprintf("%s%s%d", T(m.Lang, "ui.mp_short"), mpBar, h.MP), textWidth) + "\n")

	stressColor := m.themeStyles().StressColor
	if h.Stress >= 140 {
		stressColor = m.themeStyles().DangerColor
	}
	stBar := renderBar(h.Stress, 200, barLen, stressColor, m.themeStyles().BarEmpty)
	sb.WriteString(padRightTruncate(fmt.Sprintf("%s%s%d", T(m.Lang, "ui.stress_short"), stBar, h.Stress), textWidth) + "\n")

	sb.WriteString(renderBeltAndStats(h, textWidth, m) + "\n")

	halfW := textWidth / 2
	rightW := textWidth - halfW

	wCell := formatEquipCell("⚔", h.Weapon, halfW, m.Lang)
	cCell := formatEquipCell("🛡", h.Chest, rightW, m.Lang)
	sb.WriteString(m.themeStyles().Gold.Render(wCell) + m.themeStyles().Gold.Render(cCell) + "\n")

	hCell := formatEquipCell("🪖", h.Head, halfW, m.Lang)
	lCell := formatEquipCell("🥾", h.Legs, rightW, m.Lang)
	sb.WriteString(m.themeStyles().Gold.Render(hCell) + m.themeStyles().Gold.Render(lCell))

	return sb.String()
}

func renderCompactHeroCard(h *Hero, textWidth int, m Model) string {
	var sb strings.Builder

	infoLine := shortenItemName(fmt.Sprintf("[%s %d]", h.ShortClass(m.Lang), h.Level), textWidth)
	sb.WriteString(m.themeStyles().Subtle.Render(padRightTruncate(infoLine, textWidth)) + "\n")

	hpLine := padRightTruncate(fmt.Sprintf("HP %d/%d", h.HP, h.MaxHP), textWidth)
	if m.Theme.normalized() == ThemeDarkFantasy {
		hpLine = m.themeStyles().Heal.Render(hpLine)
	}
	sb.WriteString(hpLine + "\n")
	mpLine := padRightTruncate(fmt.Sprintf("MP %d/%d", h.MP, h.MaxMP), textWidth)
	if m.Theme.normalized() == ThemeDarkFantasy {
		mpLine = m.themeStyles().Fount.Render(mpLine)
	}
	sb.WriteString(mpLine + "\n")
	stLine := padRightTruncate(fmt.Sprintf("ST %d/200", h.Stress), textWidth)
	if m.Theme.normalized() == ThemeDarkFantasy {
		style := m.themeStyles().Stress
		if h.Stress >= 140 {
			style = m.themeStyles().Danger
		}
		stLine = style.Render(stLine)
	}
	sb.WriteString(stLine + "\n")

	potSlot := beltSymbols(h, m.MaxPotionSlots())
	leftBlock := fmt.Sprintf("[%s]", potSlot)

	atkStr := fmt.Sprintf("%d", h.TotalAtk())
	defStr := fmt.Sprintf("%d", h.TotalDef())
	if len(atkStr) > 2 {
		atkStr = atkStr[:2] + "+"
	}
	if len(defStr) > 2 {
		defStr = defStr[:2] + "+"
	}
	statText := fmt.Sprintf("A:%s D:%s", atkStr, defStr)

	leftW := runewidth.StringWidth(leftBlock)
	statW := runewidth.StringWidth(statText)
	gapW := textWidth - leftW - statW
	if gapW < 1 {
		gapW = 1
	}
	sb.WriteString(leftBlock + strings.Repeat(" ", gapW) +
		m.themeStyles().StatText.Render(statText) + "\n")

	wName := "-"
	if h.Weapon != nil {
		wName = shortenItemName(T(m.Lang, h.Weapon.BaseNameKey), 6)
	}
	cName := "-"
	if h.Chest != nil {
		cName = shortenItemName(T(m.Lang, h.Chest.BaseNameKey), 6)
	}
	sb.WriteString(m.themeStyles().Gold.Render(padRightTruncate(fmt.Sprintf("⚔%s 🛡%s", wName, cName), textWidth)))

	return sb.String()
}

func beltSymbols(h *Hero, maxSlots int) string {
	var sb strings.Builder
	for i := 0; i < maxSlots; i++ {
		if i < len(h.Potions) && h.Potions[i] != nil {
			sb.WriteString(h.Potions[i].Symbol)
		} else {
			sb.WriteString("·")
		}
	}
	return sb.String()
}

func buffBadge(h *Hero) string {
	return buffBadgeThemed(h, &classicStyles)
}

func buffBadgeThemed(h *Hero, styles *ThemeStyles) string {
	switch {
	case h.IsDowned:
		return styles.Gold.Render("[💤]")
	case h.ReviveCooldown > 0:
		return styles.Subtle.Render("[⏳]")
	case h.PoisonTurns > 0:
		return styles.Stress.Render("[☣]")
	case h.ChilledTurns > 0:
		return styles.Fount.Render("[❄]")
	case h.Affliction != AfflictionNone:
		return styles.Stress.Render("[👁]")
	case h.IsGuarding:
		return styles.Heal.Render("[🛡]")
	case h.IsBerserk:
		return styles.Fire.Render("[⚔]")
	case h.IsStealthed:
		return styles.Accent.Render("[🗡]")
	case h.IsCharged:
		return styles.Accent.Render("[🔮]")
	case h.IsAura:
		return styles.Fount.Render("[✨]")
	case h.ExpElixirPct > 0:
		return styles.Accent.Render("[📚]")
	default:
		return styles.Subtle.Render("[-]")
	}
}

func renderBeltAndStats(h *Hero, innerWidth int, m Model) string {
	potSlot := beltSymbols(h, m.MaxPotionSlots())
	styledBuff := buffBadgeThemed(h, m.themeStyles())
	leftBlock := fmt.Sprintf("[%s] %s", potSlot, styledBuff)

	atkStr := fmt.Sprintf("%d", h.TotalAtk())
	defStr := fmt.Sprintf("%d", h.TotalDef())
	statText := fmt.Sprintf("⚔%s 🛡%s", atkStr, defStr)
	styledStats := m.themeStyles().StatText.Render(statText)

	line := leftBlock + " " + styledStats
	return padRightTruncate(line, innerWidth)
}

func renderEquipLine(icon string, it *EquipItem, innerWidth int, lang Language) string {
	return renderEquipLineThemed(icon, it, innerWidth, lang, &classicStyles)
}

func renderEquipLineThemed(icon string, it *EquipItem, innerWidth int, lang Language, styles *ThemeStyles) string {
	if it == nil {
		return styles.Subtle.Render(padRightTruncate(icon+" -", innerWidth)) + "\n"
	}
	const iconW = 2
	statVal := fmt.Sprintf("%d", it.TotalStat())
	statW := runewidth.StringWidth(statVal)
	maxNameLen := innerWidth - iconW - statW - 2
	if maxNameLen < 3 {
		maxNameLen = 3
	}
	name := shortenItemName(T(lang, it.BaseNameKey), maxNameLen)

	line := styles.Gold.Render(icon+" "+name) + " " + styles.Subtle.Render(statVal)
	return padRightTruncate(line, innerWidth) + "\n"
}

func formatEquipCell(icon string, it *EquipItem, cellW int, lang Language) string {
	if it == nil {
		return padRightTruncate(icon+" -", cellW)
	}
	const iconW = 2
	maxNameLen := cellW - iconW - 1
	if maxNameLen < 2 {
		maxNameLen = 2
	}
	name := shortenItemName(T(lang, it.BaseNameKey), maxNameLen)
	return padRightTruncate(icon+" "+name, cellW)
}

func (m Model) renderPartyBanner(cardWidth int, forceMode ...CardMode) string {
	innerWidth, textWidth, mode := resolveCardMode(cardWidth, forceMode)
	targetLines := cardContentHeight(mode)

	relicName := T(m.Lang, "ui.none")
	relicDesc := T(m.Lang, "ui.no_relic")
	if m.Relic != nil {
		relicName = T(m.Lang, m.Relic.NameKey)
		relicDesc = T(m.Lang, m.Relic.DescKey)
	}
	legacyPart := int(float64(m.Gold) * LegacyTaxRate)

	var sb strings.Builder

	titleText := "👑 " + T(m.Lang, "ui.party_and_relic")
	if mode == CardCompact {
		titleText = "👑 " + shortenItemName(T(m.Lang, "ui.party_and_relic"), textWidth-2)
	}
	sb.WriteString(m.themeStyles().Gold.Render(shortenItemName(titleText, textWidth)) + "\n")

	switch mode {
	case CardWide:
		sb.WriteString(shortenItemName(fmt.Sprintf("%s: %s", T(m.Lang, "ui.relic_short"), relicName), textWidth) + "\n")
		sb.WriteString(m.themeStyles().Subtle.Render(shortenItemName(relicDesc, textWidth)) + "\n")
		sb.WriteString("\n")
		sb.WriteString(shortenItemName(fmt.Sprintf("🎒 %s: %d/%d %s", T(m.Lang, "ui.bag"), len(m.Bag), m.currentBagCapacity(), T(m.Lang, "ui.slots_short")), textWidth) + "\n")
		sb.WriteString(m.themeStyles().Heal.Render(shortenItemName(fmt.Sprintf("🏛️ +%dG (%s)", legacyPart, T(m.Lang, "ui.treasury")), textWidth)) + "\n")
		sb.WriteString(m.themeStyles().Subtle.Render(shortenItemName(T(m.Lang, "town.tax_active"), textWidth)) + "\n")
		sb.WriteString("\n\n")

	case CardMedium:
		sb.WriteString(shortenItemName(fmt.Sprintf("%s: %s", T(m.Lang, "ui.relic_short"), relicName), textWidth) + "\n")
		sb.WriteString(m.themeStyles().Subtle.Render(shortenItemName(relicDesc, textWidth)) + "\n")
		sb.WriteString("\n")
		sb.WriteString(shortenItemName(fmt.Sprintf("🎒 %s: %d/%d", T(m.Lang, "ui.bag"), len(m.Bag), m.currentBagCapacity()), textWidth) + "\n")
		sb.WriteString(m.themeStyles().Heal.Render(shortenItemName(fmt.Sprintf("🏛️ +%dG", legacyPart), textWidth)) + "\n")
		sb.WriteString(m.themeStyles().Subtle.Render(shortenItemName(T(m.Lang, "town.tax_active"), textWidth)) + "\n")
		sb.WriteString("\n")

	default: // CardCompact
		sb.WriteString(shortenItemName(relicName, textWidth) + "\n")
		sb.WriteString(shortenItemName(fmt.Sprintf("🎒 %d/%d", len(m.Bag), m.currentBagCapacity()), textWidth) + "\n")
		sb.WriteString(m.themeStyles().Heal.Render(shortenItemName(fmt.Sprintf("🏛️ +%dG", legacyPart), textWidth)) + "\n")
		sb.WriteString(m.themeStyles().Subtle.Render(shortenItemName(T(m.Lang, "town.tax_active"), textWidth)) + "\n")
		sb.WriteString("\n")
	}

	normalizedBody := normalizeLines(sb.String(), textWidth, targetLines)

	return m.themeStyles().HeroCard.
		Width(innerWidth).
		Height(targetLines).
		MaxHeight(targetLines + 2).
		Render(normalizedBody)
}
