package main

import (
	"fmt"
	"strings"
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

	isActiveTurn := m.partyTurnHero() == h

	var sb strings.Builder

	fullName := h.FullName(m.Lang)
	if h.IsLeader {
		fullName = "★ " + fullName
	}
	if isActiveTurn {
		fullName = "▶ " + fullName
	}
	nameRaw := shortenItemName(fullName, textWidth)
	nameStr := nameRaw
	if h.TitleKey != "" {
		nameStr = m.themeStyles().Title.Render(nameRaw)
	}
	sb.WriteString(padRightTruncate(nameStr, textWidth) + "\n")

	sb.WriteString(m.renderHeroCardVitals(h, textWidth, mode))

	normalizedBody := normalizeLines(sb.String(), textWidth, targetLines)

	baseStyle := m.themeStyles().HeroCard
	if h.IsDead || h.LostInAbyss {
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

func (m Model) renderHeroCardVitals(h *Hero, textWidth int, mode CardMode) string {
	styles := m.themeStyles()
	info := fmt.Sprintf("[%s %d]", h.ShortClass(m.Lang), h.Level)
	if mode == CardWide && terminalCellWidth(h.RaceName(m.Lang)+" "+info) <= textWidth {
		info = h.RaceName(m.Lang) + " " + info
	}
	status := styles.Subtle.Render(info)
	switch {
	case h.IsDead || h.LostInAbyss:
		status = styles.Danger.Render("X " + stripANSI(m.charStatusTag(h)))
	case h.IsDowned:
		status = styles.Gold.Render("! " + stripANSI(m.charStatusTag(h)))
	}
	if effects := heroEffectCount(h); effects > 0 {
		badge := fmt.Sprintf(" +%d", effects)
		status = truncateStyledLine(status, textWidth-terminalCellWidth(badge)) + badge
	}
	rows := []string{status}
	// Reserve the same bar width for the usual values on every resource.
	// Very narrow cards prioritize the complete current/maximum numbers.
	barWidth := min(16, max(0, textWidth-15))
	for _, resource := range heroResources(h, styles) {
		rows = append(rows, resource.render(textWidth, barWidth, styles))
	}
	if mode != CardCompact && (h.IsDead || h.IsDowned || h.LostInAbyss) {
		if h.CauseOfDeath != "" {
			rows = append(rows, styles.Subtle.Render(h.CauseOfDeath))
		}
	} else if mode != CardCompact {
		rows = append(rows, "["+beltSymbols(h, m.MaxPotionSlots())+"] "+buffBadgeThemed(h, styles))
		rows = append(rows, styles.StatText.Render(fmt.Sprintf("A:%d D:%d", h.TotalAtk(), h.TotalDef())))
	}
	return strings.Join(rows, "\n")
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

func (m Model) partyTurnHero() *Hero {
	if m.Combat == nil || len(m.Combat.TurnQueue) == 0 {
		return nil
	}
	index := m.Combat.TurnIdx
	if index < 0 || index >= len(m.Combat.TurnQueue) {
		index = 0
	}
	entry := m.Combat.TurnQueue[index]
	if entry.Type == CombatantHero && entry.HeroRef != nil && !entry.HeroRef.IsDead && !entry.HeroRef.IsDowned {
		return entry.HeroRef
	}
	return nil
}

func (m Model) partyTreasuryShare() int {
	return int(float64(m.Gold) * LegacyTaxRate)
}

func (m Model) partyTreasuryText() string {
	return fmt.Sprintf("🏛 %s: %dG (+%dG)", T(m.Lang, "ui.treasury"), m.Legacy.TreasuryGold, m.partyTreasuryShare())
}

func (m Model) partyRelicName() string {
	if m.Relic != nil {
		return T(m.Lang, m.Relic.NameKey)
	}
	return T(m.Lang, "ui.none")
}

func (m Model) renderPartyBanner(cardWidth int, forceMode ...CardMode) string {
	innerWidth, textWidth, mode := resolveCardMode(cardWidth, forceMode)
	targetLines := cardContentHeight(mode)
	styles := m.themeStyles()
	heading := T(m.Lang, "ui.party_and_relic")
	if terminalCellWidth("[H] "+heading) > textWidth {
		heading = T(m.Lang, "char.btn_back_details")
	}
	rows := wrapScrollableRows([]string{styles.Gold.Render("[H] " + heading)}, textWidth)
	bag := fmt.Sprintf("%s: %d/%d", T(m.Lang, "ui.bag"), len(m.Bag), m.currentBagCapacity())
	rows = append(rows, wrapScrollableRows([]string{bag}, textWidth)...)
	treasury := fmt.Sprintf("🏛 %dG +%dG", m.Legacy.TreasuryGold, m.partyTreasuryShare())
	name := T(m.Lang, "ui.relic_short") + ": " + m.partyRelicName()
	remaining := max(1, targetLines-len(rows)-1)
	nameRows := wrapScrollableRows([]string{name}, textWidth)
	if len(nameRows) > remaining {
		// The map and Codex already use '*' for a relic. Prefer the
		// complete name to a long label when the card is narrow.
		nameRows = wrapScrollableRows([]string{"* " + m.partyRelicName()}, textWidth)
	}
	if len(nameRows) > remaining {
		nameRows = nameRows[:remaining]
		nameRows[remaining-1] = truncatePlain(nameRows[remaining-1], textWidth-1) + "…"
	}
	rows = append(rows, nameRows...)
	rows = append(rows, treasury)
	if m.Relic != nil && len(rows) < targetLines {
		for _, line := range boundedRelicDescription(T(m.Lang, m.Relic.DescKey), textWidth, targetLines-len(rows)) {
			rows = append(rows, styles.Subtle.Render(line))
		}
	}
	body := normalizeLines(strings.Join(rows, "\n"), textWidth, targetLines)
	return styles.HeroCard.Width(innerWidth).Height(targetLines).MaxHeight(targetLines + 2).Render(body)
}


// Wrap before styling; reserve cells for a visible ASCII ellipsis when
// physical rows are omitted. The full description is still available via H.
func boundedRelicDescription(description string, width, room int) []string {
	if width <= 0 || room <= 0 {
		return nil
	}
	rows := wrapScrollableRows([]string{description}, width)
	if len(rows) <= room {
		return rows
	}
	rows = rows[:room]
	marker := strings.Repeat(".", min(3, width))
	last := strings.TrimSpace(rows[room-1])
	last = strings.TrimSuffix(truncatePlain(last, width-terminalCellWidth(marker)), "…")
	rows[room-1] = strings.TrimRight(last, " ") + marker
	return rows
}
