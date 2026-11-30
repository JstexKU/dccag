package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderAutoBanner(summary string, width int) string {
	if summary == "" {
		summary = T(m.Lang, "shop.auto_idle")
	}
	tag := m.townThemeStyles().AutoTag.Render(" ⚙️ " + T(m.Lang, "shop.autopilot_tag") + " ")
	text := m.townThemeStyles().AutoSummary.Render(" " + summary)
	return lipgloss.NewStyle().Width(width).Render(tag + text)
}

// 1. РЫНОК
func (m Model) renderMarketScreen(state MarketServiceState, viewW, viewH int) string {
	innerW := max(34, viewW)
	halfW := (innerW - 3) / 2

	var sb strings.Builder
	bagStr := m.themeStyles().Subtle.Render(fmt.Sprintf("%s: %d/%d", T(m.Lang, "ui.bag"), len(m.Bag), m.currentBagCapacity()))
	sb.WriteString(m.renderShopTop("⚖ "+T(m.Lang, "town.market"), "shop.market.controls", state.ActionSummary, innerW, "🎒 "+bagStr))

	availRows := max(5, viewH-6)

	// --- ЛЕВАЯ КОЛОНКА: РЮКЗАК И ПРОДАЖА ЛУТА ---
	var leftLines []string
	bagHeaderTitle := "📦 " + T(m.Lang, "ui.bag")
	if len(m.Bag) > 0 {
		bagHeaderTitle += fmt.Sprintf(" (%d)", len(m.Bag))
	}
	leftHeader := lipgloss.NewStyle().Bold(true).Render(bagHeaderTitle)
	if state.Section == MarketSectionLoot {
		leftHeader = m.themeStyles().Accent.Render("▶ " + bagHeaderTitle)
	}
	leftLines = append(leftLines, leftHeader, m.themeStyles().Subtle.Render(strings.Repeat("─", halfW)))

	if len(m.Bag) == 0 {
		leftLines = append(leftLines, m.themeStyles().Subtle.Render("  ("+T(m.Lang, "ui.none")+")"))
	} else {
		reservedBottom := 1 // место под кнопку [ СДАТЬ ]
		availForItems := max(2, availRows-2-reservedBottom)
		pageSize := availForItems

		hasTopHint := state.LootScrollOffset > 0
		hasBotHint := state.LootScrollOffset+pageSize < len(m.Bag)
		if hasTopHint && pageSize > 2 {
			pageSize--
		}
		if hasBotHint && pageSize > 2 {
			pageSize--
		}
		pageSize = max(2, pageSize)

		// Удерживаем LootIdx внутри видимого скользящего окна
		if state.LootIdx < len(m.Bag) {
			if state.LootIdx < state.LootScrollOffset {
				state.LootScrollOffset = state.LootIdx
			} else if state.LootIdx >= state.LootScrollOffset+pageSize {
				state.LootScrollOffset = state.LootIdx - pageSize + 1
			}
		} else if state.LootIdx == len(m.Bag) {
			if state.LootScrollOffset < len(m.Bag)-pageSize {
				state.LootScrollOffset = max(0, len(m.Bag)-pageSize)
			}
		}
		maxOffset := max(0, len(m.Bag)-pageSize)
		if state.LootScrollOffset > maxOffset {
			state.LootScrollOffset = maxOffset
		}
		if state.LootScrollOffset < 0 {
			state.LootScrollOffset = 0
		}

		endIdx := min(len(m.Bag), state.LootScrollOffset+pageSize)

		if state.LootScrollOffset > 0 {
			leftLines = append(leftLines, m.themeStyles().Subtle.Render(T(m.Lang, "ui.scroll_more_above", state.LootScrollOffset)))
		}

		for i := state.LootScrollOffset; i < endIdx; i++ {
			it := m.Bag[i]
			val := it.Value * 2
			marker := "  "
			nameStyle := m.themeStyles().Subtle
			if state.Section == MarketSectionLoot && state.LootIdx == i {
				marker = m.themeStyles().Accent.Render("▶ ")
				nameStyle = m.townThemeStyles().RowText.Bold(true)
			}
			name := shortenItemName(it.DisplayName(m.Lang), max(4, halfW-11))
			leftLines = append(leftLines, fmt.Sprintf("%s%s +%dG", marker, nameStyle.Render(padRight(name, halfW-11)), val))
		}

		if endIdx < len(m.Bag) {
			leftLines = append(leftLines, m.themeStyles().Subtle.Render(T(m.Lang, "ui.scroll_more_below", len(m.Bag)-endIdx)))
		}
	}

	sellAllMarker := "  "
	sellAllStyle := m.themeStyles().Heal
	if state.Section == MarketSectionLoot && state.LootIdx == len(m.Bag) {
		sellAllMarker = m.themeStyles().Accent.Render("▶ ")
		sellAllStyle = m.themeStyles().Heal.Copy().Bold(true).Underline(true)
	}
	leftLines = append(leftLines, sellAllMarker+sellAllStyle.Render(fmt.Sprintf("[ %s ]", T(m.Lang, "ui.turn_in"))))

	// --- ПРАВАЯ КОЛОНКА: ВИТРИНА МАГАЗИНА ---
	var rightLines []string
	rightHeader := lipgloss.NewStyle().Bold(true).Render("🛒 " + T(m.Lang, "town.hub_title"))
	if state.Section == MarketSectionShop {
		rightHeader = m.themeStyles().Accent.Render("▶ 🛒 " + T(m.Lang, "town.hub_title"))
	}
	rightLines = append(rightLines, rightHeader, m.themeStyles().Subtle.Render(strings.Repeat("─", halfW)))

	if len(state.Offers) == 0 {
		rightLines = append(rightLines, m.themeStyles().Subtle.Render("  ("+T(m.Lang, "ui.none")+")"))
	} else {
		availForOffers := max(2, availRows-2)
		shopPageSize := availForOffers
		shopOffset := 0
		if len(state.Offers) > shopPageSize {
			if state.ShopIdx >= shopPageSize {
				shopOffset = state.ShopIdx - shopPageSize + 1
			}
			maxShopOffset := len(state.Offers) - shopPageSize
			if shopOffset > maxShopOffset {
				shopOffset = maxShopOffset
			}
		}
		endShop := min(len(state.Offers), shopOffset+shopPageSize)

		if shopOffset > 0 {
			rightLines = append(rightLines, m.themeStyles().Subtle.Render(T(m.Lang, "ui.scroll_more_above", shopOffset)))
		}

		for i := shopOffset; i < endShop; i++ {
			off := state.Offers[i]
			marker := "  "
			itemStyle := m.themeStyles().Gold
			isChosen := (!m.ManualMode && state.Section == MarketSectionShop && state.ShopIdx == i)
			if state.Section == MarketSectionShop && state.ShopIdx == i {
				marker = m.themeStyles().Accent.Render("▶ ")
				itemStyle = m.themeStyles().Party
			}
			heroName := "-"
			if off.HeroIdx >= 0 && off.HeroIdx < len(m.Party) {
				heroName = m.Party[off.HeroIdx].DisplayName(m.Lang)
			}
			statDiffStr := fmt.Sprintf("+%d", off.StatDiff)
			if off.IsMissing {
				statDiffStr = m.themeStyles().Subtle.Render(T(m.Lang, "ui.none"))
			} else {
				statDiffStr = m.themeStyles().Heal.Render(statDiffStr)
			}
			badge := ""
			if isChosen {
				badge = " " + m.townThemeStyles().Success.Render("✓")
			}
			name := shortenItemName(off.Item.DisplayName(m.Lang), max(4, halfW-20))
			rightLines = append(rightLines, fmt.Sprintf("%s%s (%s) %sG [%s]%s", marker, itemStyle.Render(name), heroName, m.themeStyles().Gold.Render(fmt.Sprintf("%d", off.Cost)), statDiffStr, badge))
		}

		if endShop < len(state.Offers) {
			rightLines = append(rightLines, m.themeStyles().Subtle.Render(T(m.Lang, "ui.scroll_more_below", len(state.Offers)-endShop)))
		}
	}

	maxRows := max(len(leftLines), len(rightLines))
	for len(leftLines) < maxRows {
		leftLines = append(leftLines, strings.Repeat(" ", halfW))
	}
	for len(rightLines) < maxRows {
		rightLines = append(rightLines, strings.Repeat(" ", halfW))
	}

	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(halfW).Render(strings.Join(leftLines, "\n")),
		" │ ",
		lipgloss.NewStyle().Width(halfW).Render(strings.Join(rightLines, "\n")),
	))

	return padTownLines(sb.String(), viewW, viewH)
}

// 2. МАГИСТРАТ
func (m Model) renderMagistrateScreen(state MagistrateServiceState, viewW, viewH int) string {
	innerW := max(34, viewW)
	var sb strings.Builder

	sb.WriteString(m.renderShopTop("🏛 " + T(m.Lang, "town.magistrate"), "shop.magistrate.controls", state.ActionSummary, innerW))

	currentTier := militiaTierForInvestment(m.Legacy.TotalInvested)
	militiaStatus := fmt.Sprintf("🎖 %s: %s (%dG)", T(m.Lang, "stats.militia_tier"), m.themeStyles().Title.Render(T(m.Lang, currentTier.TitleKey)), m.Legacy.TotalInvested)
	if nxt := nextMilitiaTier(m.Legacy.TotalInvested); nxt != nil {
		militiaStatus += fmt.Sprintf(" → %s (%dG)", T(m.Lang, nxt.TitleKey), nxt.InvestFloor)
	}
	sb.WriteString(militiaStatus + "\n\n")

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render("📜 "+T(m.Lang, "town.management")+":") + "\n")
	availRows := max(2, viewH-8)
	displayed := 0
	for i, off := range state.Offers {
		if displayed >= availRows {
			break
		}
		isChosen := m.autoPicked(state.Cursor, i, state.ActionSummary)

		marker, nameStyle := m.shopRowStyle(state.Cursor == i)
		costStyle := m.themeStyles().Gold
		if !off.CanAfford {
			costStyle = m.themeStyles().Subtle
		}
		targetName := T(m.Lang, off.NameKey)
		typeLabel := T(m.Lang, off.DescKey)

		badge := m.badgeIf(isChosen, "shop.badge.upgraded")

		cleanType := shortenItemName(typeLabel, 26)
		cleanTarget := shortenItemName(targetName, 24)

		var line string
		if off.Target == MagistrateTreasuryGrant {
			line = fmt.Sprintf("%s%s — %s (%s)%s", marker, nameStyle.Render(cleanType), costStyle.Render(fmt.Sprintf("%dG", off.Cost)), m.themeStyles().Subtle.Render(T(m.Lang, "shop.treasury_plus", 100)), badge)
		} else {
			line = fmt.Sprintf("%s%s «%s» (%s.%d) — %s%s", marker, nameStyle.Render(cleanType), cleanTarget, T(m.Lang, "ui.level_short"), off.Level, costStyle.Render(fmt.Sprintf("%dG", off.Cost)), badge)
		}
		sb.WriteString(line + "\n")
		displayed++
	}

	return padTownLines(sb.String(), viewW, viewH)
}

// 3. ХРАМ
func (m Model) renderChurchScreen(state ChurchServiceState, viewW, viewH int) string {
	innerW := max(34, viewW)
	var sb strings.Builder

	sb.WriteString(m.renderShopTop("⛪ " + T(m.Lang, m.TownEst.ChurchKey), "shop.church.controls", state.ActionSummary, innerW))

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "shop.church.header")) + "\n")
	availRows := max(2, viewH-7)
	displayed := 0
	if len(state.Offers) == 0 {
		sb.WriteString(m.themeStyles().Heal.Render("  " + T(m.Lang, "shop.church.all_healthy")) + "\n")
	} else {
		for i, off := range state.Offers {
			if displayed >= availRows {
				break
			}
			isChosen := m.autoPicked(state.Cursor, i, state.ActionSummary)

			marker, nameStyle := m.shopRowStyle(state.Cursor == i)
			costStr := m.themeStyles().Gold.Render(fmt.Sprintf("%dG", off.Cost))
			if off.Cost == 0 {
				costStr = m.themeStyles().Fount.Render("[" + T(m.Lang, "shop.free") + "]")
			} else if !off.CanAfford {
				costStr = m.themeStyles().Subtle.Render(fmt.Sprintf("%dG", off.Cost))
			}
			actionLabel := T(m.Lang, "shop.church.cleanse")
			if off.Type == ChurchActionStabilize {
				actionLabel = m.themeStyles().Danger.Render(T(m.Lang, "shop.church.stabilize"))
			}
			badge := m.badgeIf(isChosen, "shop.badge.healed")
			cleanHero := shortenItemName(off.HeroName, 18)
			cleanDesc := shortenItemName(off.Desc, 22)
			sb.WriteString(fmt.Sprintf("%s%s: %s [%s] — %s%s\n", marker, actionLabel, nameStyle.Render(cleanHero), m.themeStyles().Subtle.Render(cleanDesc), costStr, badge))
			displayed++
		}
	}

	return padTownLines(sb.String(), viewW, viewH)
}

// 4. ТАВЕРНА
func (m Model) renderTavernScreen(state TavernServiceState, viewW, viewH int) string {
	innerW := max(34, viewW)
	var sb strings.Builder

	sb.WriteString(m.renderShopTop("🍻 " + T(m.Lang, m.TownEst.TavernKey), "shop.tavern.controls", state.ActionSummary, innerW))

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "shop.tavern.header")) + "\n")
	for i, off := range state.Offers {
		isChosen := m.autoPicked(state.Cursor, i, state.ActionSummary)

		marker, nameStyle := m.shopRowStyle(state.Cursor == i)
		costStr := m.costText(off.Cost, off.CanAfford)
		badge := m.badgeIf(isChosen, "shop.badge.paid")
		roomDesc := T(m.Lang, "shop.tavern.barn_desc")
		pctDesc := "(40% HP & MP)"
		if off.IsLuxury {
			roomDesc = T(m.Lang, "shop.tavern.inn_desc")
			pctDesc = "(100% HP & MP)"
		}
		sb.WriteString(fmt.Sprintf("%s%s — %s %s%s\n", marker, nameStyle.Render(roomDesc), costStr, pctDesc, badge))
	}

	return padTownLines(sb.String(), viewW, viewH)
}

// 5. ГИЛЬДИЯ
func (m Model) renderGuildScreen(state GuildServiceState, viewW, viewH int) string {
	innerW := max(34, viewW)
	var sb strings.Builder

	sb.WriteString(m.renderShopTop("⚔ " + T(m.Lang, m.TownEst.GuildKey), "shop.guild.controls", state.ActionSummary, innerW))

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "shop.guild.header")) + "\n")
	availRows := max(2, viewH-7)
	displayed := 0
	if len(state.Offers) == 0 {
		sb.WriteString(m.themeStyles().Heal.Render("  " + T(m.Lang, "shop.guild.full", partySize)) + "\n")
	} else {
		for i, off := range state.Offers {
			if displayed >= availRows {
				break
			}
			isChosen := m.autoPicked(state.Cursor, i, state.ActionSummary)

			marker, nameStyle := m.shopRowStyle(state.Cursor == i)
			clsName := TranslateEnum(m.Lang, "class", string(off.Class)+".short")
			costStr := m.themeStyles().Gold.Render(fmt.Sprintf("%dG", off.Cost))
			recType := T(m.Lang, "shop.guild.veteran")
			if !off.IsVeteran {
				recType = T(m.Lang, "shop.guild.militia")
				costStr = m.themeStyles().Fount.Render("[" + T(m.Lang, "shop.free") + "]")
			} else if !off.CanAfford {
				costStr = m.themeStyles().Subtle.Render(fmt.Sprintf("%dG", off.Cost))
			}
			badge := m.badgeIf(isChosen, "shop.badge.recruited")
			sb.WriteString(T(m.Lang, "shop.guild.row", marker, nameStyle.Render(recType), clsName, off.SlotIdx+1, costStr, badge) + "\n")
			displayed++
		}
	}

	return padTownLines(sb.String(), viewW, viewH)
}

// 6. КУЗНИЦА И КОЖЕВНИК
func (m Model) renderForgeScreen(title string, state ForgeServiceState, isTannery bool, viewW, viewH int) string {
	innerW := max(34, viewW)
	var sb strings.Builder

	controlsKey := "shop.forge.controls"
	if !isTannery {
		controlsKey = "shop.smithy.controls" // у кузнеца есть выбор вида зачарования
	}
	sb.WriteString(m.renderShopTop(title, controlsKey, state.ActionSummary, innerW))

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "shop.forge.header")) + "\n")
	availRows := max(2, viewH-7)
	displayed := 0
	rowIdx := 0

	// Выбранный вид зачарования оружия (кузница, ручной режим)
	if !isTannery && m.ManualMode {
		kind := state.EnchantKind
		if !kindIn(m.enchantKindsAvailable(), kind) {
			kind = m.enchantKindsAvailable()[0]
		}
		sb.WriteString(m.themeStyles().Accent.Render(T(m.Lang, "shop.forge.enchant_pick", enchantLabel(m.Lang, kind), m.enchantLevelCap())) + "\n")
		availRows = max(2, availRows-1)
	}

	// 1. Пошив сумки
	if isTannery && m.BagLevel < len(bagUpgrades)-1 {
		nextBag := bagUpgrades[m.BagLevel+1]
		isChosen := (!m.ManualMode && state.ChosenIdx == 999)

		marker, nameStyle := m.shopRowStyle(state.Cursor == rowIdx)
		costStr := m.themeStyles().Gold.Render(fmt.Sprintf("%dG", nextBag.Cost))
		badge := m.badgeIf(isChosen, "shop.badge.stitched")
		bagName := shortenItemName(T(m.Lang, nextBag.NameKey), 28)
		sb.WriteString(T(m.Lang, "shop.bag.row", marker, nameStyle.Render(bagName), nextBag.Capacity, costStr, badge) + "\n")
		rowIdx++
		displayed++
	}

	// 2. Список заточки и выделки экипировки
	if len(state.Offers) == 0 && (!isTannery || m.BagLevel >= len(bagUpgrades)-1) {
		sb.WriteString(m.themeStyles().Subtle.Render("  " + T(m.Lang, "shop.forge.no_items")) + "\n")
	} else {
		// Окно прокрутки: курсор всегда остаётся на экране, даже если предложений больше строк.
		avail := max(1, availRows-displayed)
		start := 0
		if len(state.Offers) > avail {
			start = max(0, min(state.Cursor-rowIdx-avail+1, len(state.Offers)-avail))
		}
		for i := start; i < len(state.Offers) && i-start < avail; i++ {
			off := state.Offers[i]
			targetIdx := rowIdx + i
			isChosen := (!m.ManualMode && state.ChosenIdx == targetIdx)

			marker, nameStyle := m.shopRowStyle(state.Cursor == targetIdx)
			heroName := m.Party[off.HeroIdx].DisplayName(m.Lang)
			costStr := m.costText(off.Cost, off.CanAfford)
			cleanItem := shortenItemName(off.ItemName, max(10, innerW-42))

			if off.Enchant {
				badge := m.badgeIf(isChosen, "shop.badge.enchanted")
				line := T(m.Lang, "shop.forge.enchant_row", marker, nameStyle.Render(cleanItem),
					enchantLabel(m.Lang, off.EnchantKind), off.EnchantLevel, heroName, costStr, badge)
				if off.Replaces != "" {
					line += m.themeStyles().Subtle.Render(T(m.Lang, "shop.forge.enchant_replaces", off.Replaces))
				}
				sb.WriteString(line + "\n")
				displayed++
				continue
			}

			badge := m.badgeIf(isChosen, "shop.badge.sharpened")
			slotName := T(m.Lang, "slot."+string(off.Slot))
			sb.WriteString(fmt.Sprintf("%s%s (%s +%d) [%s] — %s%s\n", marker, nameStyle.Render(cleanItem), slotName, off.Level+1, heroName, costStr, badge))
			displayed++
		}
	}

	return padTownLines(sb.String(), viewW, viewH)
}

// Resolve labels from the existing offer, without regenerating the assortment.
func (m Model) alchemistOfferTitle(o AlchemistOffer) string {
	switch o.Type {
	case AlchemistActionMutation:
		switch o.MutType {
		case MutChimera, MutFury, MutTitan, MutAether, MutBastion:
			return T(m.Lang, "mut."+string(o.MutType)+".name")
		}
	case AlchemistActionPotion:
		switch o.PotType {
		case PotionHP, PotionMP, PotionStress:
			p := createPotion(o.PotType, SizeSmall, m.Floor)
			return fmt.Sprintf("%s %s", p.Symbol, getPotionName(p, m.Lang))
		}
	case AlchemistActionElixir:
		return T(m.Lang, "elixir.exp.title", o.ExpPct)
	}
	return o.ItemTitle
}

// Keep the legacy card's name format while resolving the current language.
func (m Model) alchemistOfferHeroName(o AlchemistOffer) string {
	if o.HeroIdx >= 0 && o.HeroIdx < len(m.Party) && m.Party[o.HeroIdx] != nil {
		return m.Party[o.HeroIdx].DisplayName(m.Lang)
	}
	return o.HeroName
}

// 7. ЛАВКА АЛХИМИКА
func (m Model) renderAlchemistScreen(state AlchemistServiceState, viewW, viewH int) string {
	innerW := max(34, viewW)
	var sb strings.Builder

	sb.WriteString(m.renderShopTop("🧪 " + T(m.Lang, m.TownEst.AlchemistKey), "shop.alchemist.controls", state.ActionSummary, innerW))

	sb.WriteString(lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "shop.alchemist.header")) + "\n")
	availRows := max(2, viewH-7)
	displayed := 0
	if len(state.Offers) == 0 {
		sb.WriteString(m.themeStyles().Subtle.Render("  " + T(m.Lang, "shop.alchemist.belts_full")) + "\n")
	} else {
		for i, off := range state.Offers {
			if displayed >= availRows {
				break
			}
			isChosen := m.autoPicked(state.Cursor, i, state.ActionSummary)

			marker, nameStyle := m.shopRowStyle(state.Cursor == i)
			costStr := m.costText(off.Cost, off.CanAfford)
			cat := T(m.Lang, "shop.alchemist.mutation")
			switch off.Type {
			case AlchemistActionPotion:
				cat = T(m.Lang, "shop.alchemist.potion")
			case AlchemistActionElixir:
				cat = T(m.Lang, "shop.alchemist.elixir")
			}
			badge := m.badgeIf(isChosen, "shop.badge.accepted")
			cleanTitle := shortenItemName(m.alchemistOfferTitle(off), max(10, innerW-38))
			sb.WriteString(fmt.Sprintf("%s[%s] %s (%s) — %s%s\n", marker, cat, nameStyle.Render(cleanTitle), m.alchemistOfferHeroName(off), costStr, badge))
			displayed++
		}
	}

	return padTownLines(sb.String(), viewW, viewH)
}