package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Общие части карточек заведений: шапка, стиль строки с курсором, цена и значок
// «✓ …» после автоматического действия.

// renderShopTop — три верхние строки карточки: заголовок со счётом золота (и дополнительными
// полями через « | »), подсказка по клавишам либо баннер автопилота и разделитель.
func (m Model) renderShopTop(title, controlsKey, summary string, innerW int, extras ...string) string {
	var sb strings.Builder
	titleStr := m.themeStyles().Gold.Render(title)
	sb.WriteString(fmt.Sprintf("%s  |  💰 %s", titleStr, m.themeStyles().Gold.Render(fmt.Sprintf("%dG", m.Gold))))
	for _, extra := range extras {
		sb.WriteString("  |  " + extra)
	}
	sb.WriteString("\n")

	if m.ManualMode {
		controls := T(m.Lang, controlsKey)
		sb.WriteString(m.themeStyles().Subtle.Render(shortenItemName(controls, innerW)) + "\n")
	} else {
		sb.WriteString(m.renderAutoBanner(summary, innerW) + "\n")
	}
	sb.WriteString(m.themeStyles().Subtle.Render(strings.Repeat("─", innerW)) + "\n")
	return sb.String()
}

// shopRowStyle — маркер и стиль названия строки списка; у строки под курсором они выделены.
func shopRowStyle(selected bool) (string, lipgloss.Style) {
	return (Model{}).shopRowStyle(selected)
}

func (m Model) shopRowStyle(selected bool) (string, lipgloss.Style) {
	marker := "  "
	nameStyle := m.townThemeStyles().RowText
	if selected {
		marker = m.themeStyles().Accent.Render("▶ ")
		nameStyle = nameStyle.Bold(true).Underline(true)
	}
	return marker, nameStyle
}

// costText — цена в золоте: обычным цветом, если хватает денег, приглушённым — если нет.
func costText(cost int, affordable bool) string {
	return (Model{}).costText(cost, affordable)
}

func (m Model) costText(cost int, affordable bool) string {
	text := fmt.Sprintf("%dG", cost)
	if affordable {
		return m.themeStyles().Gold.Render(text)
	}
	return m.themeStyles().Subtle.Render(text)
}

// autoPicked — автопилот только что выбрал строку i (в ручном режиме значка нет).
func (m Model) autoPicked(cursor, i int, summary string) bool {
	return !m.ManualMode && cursor == i && summary != ""
}

// badgeIf — значок «✓ <текст по ключу>» после выбранной строки; для остальных пусто.
func (m Model) badgeIf(chosen bool, key string) string {
	if !chosen {
		return ""
	}
	return " " + m.townThemeStyles().Success.Render("✓ "+T(m.Lang, key))
}


// townServiceSelection is a read-only adapter over the existing service
// cursors. The list never generates an offer or changes a live cursor.
func (m Model) townServiceSelection() (index,count int, title string) {
	title=T(m.Lang,"shop.tx.offers")
	switch m.TownPhase {
	case TownPhaseSellLoot:
		if m.MarketState.Section==MarketSectionLoot {
			return m.MarketState.LootIdx,len(m.Bag)+1,T(m.Lang,"shop.tx.loot")
		}
		return m.MarketState.ShopIdx,len(m.MarketState.Offers),T(m.Lang,"shop.tx.purchases")
	case TownPhaseMagistrate: return m.MagistrateState.Cursor,len(m.MagistrateState.Offers),title
	case TownPhaseChurch: return m.ChurchState.Cursor,len(m.ChurchState.Offers),title
	case TownPhaseTavern: return m.TavernState.Cursor,len(m.TavernState.Offers),title
	case TownPhaseGuild: return m.GuildState.Cursor,len(m.GuildState.Offers),title
	case TownPhaseSmithy: return m.SmithyState.Cursor,len(m.SmithyState.Offers),title
	case TownPhaseTannery:
		count=len(m.TanneryState.Offers)
		if m.BagLevel<len(bagUpgrades)-1 {count++}
		return m.TanneryState.Cursor,count,title
	case TownPhaseAlchemist: return m.AlchemistState.Cursor,len(m.AlchemistState.Offers),title
	case TownPhaseDepart:
		if m.GateState.Mode==gateModeFloors {return m.GateState.FloorCursor,len(m.GateState.Floors),title}
		return m.GateState.Cursor,2,title
	}
	return -1,0,title
}

// Copy-by-value only: cursors are value fields. Underlying offers, party
// and inventory are read by townTransactionChoice, never mutated.
func (m Model) townServiceChoiceAt(index int) townTransactionChoice {
	switch m.TownPhase {
	case TownPhaseSellLoot:
		if m.MarketState.Section==MarketSectionLoot {m.MarketState.LootIdx=index} else {m.MarketState.ShopIdx=index}
	case TownPhaseMagistrate: m.MagistrateState.Cursor=index
	case TownPhaseChurch: m.ChurchState.Cursor=index
	case TownPhaseTavern: m.TavernState.Cursor=index
	case TownPhaseGuild: m.GuildState.Cursor=index
	case TownPhaseSmithy: m.SmithyState.Cursor=index
	case TownPhaseTannery: m.TanneryState.Cursor=index
	case TownPhaseAlchemist: m.AlchemistState.Cursor=index
	case TownPhaseDepart:
		if m.GateState.Mode==gateModeFloors {m.GateState.FloorCursor=index} else {m.GateState.Cursor=index}
	}
	return m.townTransactionChoice()
}

// Return the visible window of list indices. Always include the selected
// item when its index is valid; the header reports the absolute position.
func townServiceWindow(index,count,rows int) (start,end int) {
	if rows<=0 || count<=0 {return 0,0}
	index=max(0,min(index,count-1))
	start=max(0,min(index-rows/2,max(0,count-rows)))
	return start,min(count,start+rows)
}

func (m Model) renderTownServiceList(width,height int) []string {
	if height<=0 || width<=0 {return nil}
	index,count,title:=m.townServiceSelection()
	position:="0/0"
	if count>0 {
		if index>=0 && index<count {position=fmt.Sprintf("%d/%d",index+1,count)} else {position=fmt.Sprintf("-/%d",count)}
	}
	titleWidth:=max(0,width-terminalCellWidth(position)-1)
	header:=padRightTruncate(title,titleWidth)+" "+position
	lines:=[]string{m.themeStyles().Title.Render(truncatePlain(header,width))}
	if count==0 && height>1 {
		lines=append(lines,m.themeStyles().Subtle.Render(T(m.Lang,"ui.none")))
	}
	start,end:=townServiceWindow(index,count,height-1)
	for i:=start;i<end;i++ {
		c:=m.townServiceChoiceAt(i)
		marker,style:=m.shopRowStyle(index==i)
		name:=strings.Join(strings.Fields(stripANSI(c.action))," ")
		if !c.valid {name=T(m.Lang,"ui.none")}
		amount:=""
		if c.valid && !c.noCost {
			sign:="-"
			if c.credit {sign="+"}
			if c.cost==0 {sign=""}
			amount=fmt.Sprintf(" %s%dG",sign,c.cost)
		}
		if !c.available {amount+=" !"}
		// Amount and unavailability marker have priority over the
		// abbreviated list label. The full selection lives in details.
		nameWidth:=max(0,width-terminalCellWidth(marker)-terminalCellWidth(amount))
		line:=marker+style.Render(padRightTruncate(name,nameWidth))+m.themeStyles().Gold.Render(amount)
		lines=append(lines,line)
	}
	return strings.Split(normalizeLines(strings.Join(lines,"\n"),width,height),"\n")
}


// Market forecasts are computed from existing offers and the actual
// equipped item, never cached StatDiff or a newly generated offer.
type marketHeroStats struct { atk,def,speed,hp,mp int }

func marketStats(h *Hero) marketHeroStats {
	return marketHeroStats{h.TotalAtk(),h.TotalDef(),h.TotalSpeed(),h.MaxHP,h.MaxMP}
}

type marketPreview struct {
	valid,purchase,replace,overflow,all bool
	oldName string
	cost,credit,goldAfter,bagAfter int
	before,after marketHeroStats
	oldStat,newStat int
	slot EquipSlot
}

func (m Model) marketTradePreview() marketPreview {
	p:=marketPreview{goldAfter:m.Gold,bagAfter:len(m.Bag)}
	st:=m.MarketState
	if st.Section==MarketSectionLoot {
		switch {
		case st.LootIdx==len(m.Bag):
			p.valid,p.all=true,true
			for _,it:=range m.Bag {p.credit+=it.Value*2}
			p.bagAfter=0
		case st.LootIdx>=0 && st.LootIdx<len(m.Bag):
			p.valid=true
			p.credit=m.Bag[st.LootIdx].Value*2
			p.bagAfter--
		}
		p.goldAfter+=p.credit
		return p
	}
	if st.ShopIdx<0 || st.ShopIdx>=len(st.Offers) {return p}
	o:=st.Offers[st.ShopIdx]
	if o.HeroIdx<0 || o.HeroIdx>=len(m.Party) || m.Party[o.HeroIdx]==nil || m.Party[o.HeroIdx].IsDead {return p}
	h:=m.Party[o.HeroIdx]
	p.valid,p.purchase=true,true
	p.cost,p.slot=o.Cost,o.Slot
	p.newStat=o.Item.TotalStat()
	p.goldAfter-=o.Cost
	if old:=h.GetItemInSlot(o.Slot); old!=nil {
		p.replace=true
		p.oldName=old.DisplayName(m.Lang)
		p.oldStat=old.TotalStat()
		if len(m.Bag)<m.currentBagCapacity() {p.bagAfter++} else {
			p.overflow=true
			p.credit=old.Value // ExecuteMarketBuy credits Value, not the loot-sale 2*Value.
			p.goldAfter+=p.credit
		}
	}
	p.before=marketStats(h)
	// SetItemInSlot only assigns a slot and refreshes the scalar gear
	// bonuses. The copied hero and item leave live equipment untouched.
	copyHero,copyItem:=*h,o.Item
	copyHero.SetItemInSlot(o.Slot,&copyItem)
	p.after=marketStats(&copyHero)
	return p
}

// Optional details are appended as whole wrapped groups only. They never
// displace the authoritative action/recipient/price or resize warning.
func (m Model) withMarketPreview(plan townTransactionPlan,width,height int) townTransactionPlan {
	if m.TownPhase!=TownPhaseSellLoot || !plan.fits || width<2 {return plan}
	p:=m.marketTradePreview()
	if !p.valid {return plan}
	add:=func(text string) bool {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		rows:=strings.Split(wrapStyledBlock(text,width),"\n")
		if len(plan.lines)+len(rows)>height {return false}
		for _,row:=range rows {if terminalCellWidth(row)>width {return false}}
		plan.lines=append(plan.lines,rows...)
		return true
	}
	if plan.ready {
		add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,p.goldAfter))
	}
	add(fmt.Sprintf("%s: %d → %d/%d",T(m.Lang,"ui.bag"),len(m.Bag),p.bagAfter,m.currentBagCapacity()))
	if !p.purchase {return plan}
	old:=p.oldName
	if !p.replace {old=T(m.Lang,"char.empty_slot")}
	add(T(m.Lang,"shop.market.preview_current",old))
	if p.replace && !p.overflow {add(T(m.Lang,"shop.market.preview_store"))}
	stat:=T(m.Lang,"ui.def_short")
	if p.slot==SlotWeapon {stat=T(m.Lang,"ui.atk_short")}
	add(fmt.Sprintf("%s %s: %d → %d (%+d)",T(m.Lang,"shop.market.preview_item"),stat,p.oldStat,p.newStat,p.newStat-p.oldStat))
	diff:=func(label string,before,after int) string {return fmt.Sprintf("%s %d→%d (%+d)",label,before,after,after-before)}
	add(diff(T(m.Lang,"ui.atk_short"),p.before.atk,p.after.atk)+" | "+diff(T(m.Lang,"ui.def_short"),p.before.def,p.after.def))
	add(diff(T(m.Lang,"ui.hp_short"),p.before.hp,p.after.hp)+" | "+diff(T(m.Lang,"ui.mp_short"),p.before.mp,p.after.mp))
	add(diff(T(m.Lang,"char.spd"),p.before.speed,p.after.speed))
	return plan
}
