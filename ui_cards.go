package main

import (
	"fmt"
	"strings"
)

var heroCardDowned = classicStyles.HeroDowned

// Lip Gloss Width includes horizontal padding, but excludes borders.
// Subtract the two border cells once, then reserve the two padding cells
// only in the text budget. Preserve the existing automatic breakpoints.
func resolveCardMode(cardWidth int, forceMode []CardMode) (innerWidth, textWidth int, mode CardMode) {
	innerWidth = max(14, cardWidth-2)
	textWidth = max(12, innerWidth-2)
	mode = detectCardMode(max(14, cardWidth-4))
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
	effects := heroEffectCount(h)
	badge := ""
	if effects > 0 {
		badge = fmt.Sprintf(" +%d", effects)
	}
	infoWidth := max(1, textWidth-terminalCellWidth(badge))
	info := fmt.Sprintf("[%s %d]", h.ShortClass(m.Lang), h.Level)
	fullClass := fmt.Sprintf("[%s %d]", T(m.Lang, "class."+string(h.Class)+".name"), h.Level)
	if terminalCellWidth(fullClass) <= infoWidth {
		info = fullClass
	}
	if mode != CardCompact && terminalCellWidth(h.RaceName(m.Lang)+" "+info) <= infoWidth {
		info = h.RaceName(m.Lang) + " " + info
	}
	status := styles.Subtle.Render(info)
	switch {
	case h.IsDead || h.LostInAbyss:
		status = styles.Danger.Render("X " + stripANSI(m.charStatusTag(h)))
	case h.IsDowned:
		status = styles.Gold.Render("! " + stripANSI(m.charStatusTag(h)))
	}
	if effects > 0 {
		status = truncateStyledLine(status, infoWidth) + badge
	}
	rows := []string{status}
	// Align every resource bar within this card, expanding to its actual
	// text budget while reserving the longest current/maximum value.
	resources := heroResources(h, styles)
	numberWidth := 0
	for _, resource := range resources {
		numberWidth = max(numberWidth, terminalCellWidth(resource.number()))
	}
	barWidth := max(0, textWidth-6-numberWidth)
	for _, resource := range resources {
		rows = append(rows, resource.render(textWidth, barWidth, styles))
	}
	if mode != CardCompact && (h.IsDead || h.IsDowned || h.LostInAbyss) {
		if h.CauseOfDeath != "" {
			rows = append(rows, styles.Subtle.Render(h.CauseOfDeath))
		}
	} else if mode != CardCompact {
		rows = append(rows, "["+beltSymbols(h, m.MaxPotionSlots())+"] "+buffBadgeThemed(h, styles))
		rows = append(rows, styles.StatText.Render(fmt.Sprintf("A:%d D:%d", h.TotalAtk(), h.TotalDef())))
		if mode == CardWide {
			// The wide card already has two spare rows. Show existing
			// equipment names only when the complete localized line fits.
			for _, entry := range []struct {
				key string
				item *EquipItem
			}{{"slot.weapon", h.Weapon}, {"slot.chest", h.Chest}} {
				if entry.item == nil || len(rows) >= cardContentHeight(mode)-1 {
					continue
				}
				line := T(m.Lang, entry.key) + ": " + entry.item.DisplayName(m.Lang)
				if terminalCellWidth(line) <= textWidth {
					rows = append(rows, styles.StatText.Render(line))
				}
			}
		}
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
	// Work with plain rows first. The card width is fixed by the grid.
	// Keep the full name (including its level) ahead of the decorative
	// heading and description when the compact card is short on rows.
	bag := fmt.Sprintf("%s: %d/%d", T(m.Lang, "ui.bag"), len(m.Bag), m.currentBagCapacity())
	treasury := fmt.Sprintf("🏛 %dG +%dG", m.Legacy.TreasuryGold, m.partyTreasuryShare())
	headingLine := truncatePlain("[H] "+heading, textWidth)
	type bannerLayout struct {
		head []string
		tail []string
	}
	wrap := func(line string) []string {
		return wrapScrollableRows([]string{line}, textWidth)
	}
	layouts := []bannerLayout{
		{append([]string{headingLine}, wrap(bag)...), wrap(treasury)},
	}
	if terminalCellWidth("[H] "+bag) <= textWidth {
		layouts = append(layouts, bannerLayout{[]string{"[H] "+bag}, wrap(treasury)})
	}
	if terminalCellWidth("[H] "+treasury) <= textWidth {
		layouts = append(layouts, bannerLayout{wrap(bag), []string{"[H] "+treasury}})
	}
	name := m.partyRelicName()
	names := [][]string{
		wrap(T(m.Lang, "ui.relic_short")+": "+name),
		wrap("* "+name),
		wrap(name),
	}
	chosen, chosenName := layouts[0], names[0]
	found := false
	for _, layout := range layouts {
		for _, candidate := range names {
			if len(layout.head)+len(candidate)+len(layout.tail) <= targetLines {
				chosen, chosenName = layout, candidate
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		// Choose the layout with the most room and the shortest intact
		// name representation before resorting to visible truncation.
		for _, layout := range layouts {
			if len(layout.head)+len(layout.tail) < len(chosen.head)+len(chosen.tail) {
				chosen = layout
			}
		}
		chosenName = names[0]
		for _, candidate := range names[1:] {
			if len(candidate) < len(chosenName) {
				chosenName = candidate
			}
		}
		room := max(0, targetLines-len(chosen.head)-len(chosen.tail))
		if len(chosenName) > room {
			chosenName = chosenName[:room]
			if room > 0 {
				chosenName[room-1] = strings.TrimSuffix(truncatePlain(chosenName[room-1], textWidth-1), "…") + "…"
			}
		}
	}
	var rows []string
	for _, line := range chosen.head {
		if strings.HasPrefix(line, "[H]") {
			line = styles.Gold.Render(line)
		}
		rows = append(rows, line)
	}
	rows = append(rows, chosenName...)
	for _, line := range chosen.tail {
		if strings.HasPrefix(line, "[H]") {
			line = styles.Gold.Render(line)
		}
		rows = append(rows, line)
	}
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
