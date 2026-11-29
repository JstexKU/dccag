package main

import (
	"fmt"
	"strings"
)

// The same pure plan is used by View and the manual input boundary. Never
// generate offers here: doing so would consume RNG or change the selected
// transaction between rendering and confirming it.
type townTransactionChoice struct {
	title, action, recipient string
	cost int
	credit, noCost, available, valid bool
}

func (m Model) manualTownService() bool {
	return m.State == StatePlaying && m.ManualMode && m.InTown && !m.TownWalking &&
		(m.TownPhase != TownPhaseDepart || m.TownVisit)
}

func (m Model) transactionHero(i int) string {
	if i < 0 || i >= len(m.Party) || m.Party[i] == nil {
		return ""
	}
	return fmt.Sprintf("#%d %s", i+1, m.Party[i].DisplayName(m.Lang))
}

func (m Model) townTransactionChoice() townTransactionChoice {
	var c townTransactionChoice
	for _, a := range m.townActions() {
		if a.phase == m.TownPhase { c.title = a.name; break }
	}
	// A choice is built only from the exact existing offer/selection.
	set := func(action, recipient string, cost int, available bool) {
		c.action, c.recipient, c.cost = action, recipient, cost
		c.available, c.valid = available, action != ""
	}
	switch m.TownPhase {
	case TownPhaseSellLoot:
		st := m.MarketState
		if st.Section == MarketSectionLoot {
			c.credit = true
			switch {
			case st.LootIdx == len(m.Bag):
				total := 0
				for _, item := range m.Bag { total += item.Value*2 }
				set(T(m.Lang,"shop.tx.sell_all",len(m.Bag)), "", total, true)
			case st.LootIdx >= 0 && st.LootIdx < len(m.Bag):
				it := m.Bag[st.LootIdx]
				set(T(m.Lang,"shop.tx.sell")+" "+it.DisplayName(m.Lang), "", it.Value*2, true)
			}
		} else if st.ShopIdx >= 0 && st.ShopIdx < len(st.Offers) {
			off := st.Offers[st.ShopIdx]
			hero := m.transactionHero(off.HeroIdx)
			set(T(m.Lang,"shop.tx.buy")+" "+off.Item.DisplayName(m.Lang), hero+" / "+T(m.Lang,"slot."+string(off.Slot)), off.Cost, hero!="" && !m.Party[off.HeroIdx].IsDead && m.Gold>=off.Cost)
		}
	case TownPhaseMagistrate:
		st:=m.MagistrateState
		if st.Cursor>=0 && st.Cursor<len(st.Offers) {
			o:=st.Offers[st.Cursor]
			name:=T(m.Lang,o.DescKey)+" "+T(m.Lang,o.NameKey)
			if o.Target!=MagistrateTreasuryGrant {name+=fmt.Sprintf(" %d → %d",o.Level,o.Level+1)}
			set(name,"",o.Cost,m.Gold>=o.Cost)
		}
	case TownPhaseChurch:
		st:=m.ChurchState
		if st.Cursor>=0 && st.Cursor<len(st.Offers) {
			o:=st.Offers[st.Cursor]
			key:="shop.church.cleanse"
			if o.Type==ChurchActionStabilize {key="shop.church.stabilize"}
			hero:=m.transactionHero(o.HeroIdx)
			set(T(m.Lang,key)+" ("+o.Desc+")",hero,o.Cost,hero!="" && m.Gold>=o.Cost)
		}
	case TownPhaseTavern:
		st:=m.TavernState
		if st.Cursor>=0 && st.Cursor<len(st.Offers) {
			o:=st.Offers[st.Cursor]
			key:="shop.tavern.barn_desc"
			if o.IsLuxury {key="shop.tavern.inn_desc"}
			set(T(m.Lang,key),"",o.Cost,m.Gold>=o.Cost)
		}
	case TownPhaseGuild:
		st:=m.GuildState
		if st.Cursor>=0 && st.Cursor<len(st.Offers) {
			o:=st.Offers[st.Cursor]
			key:="shop.guild.militia"
			if o.IsVeteran {key="shop.guild.veteran"}
			set(T(m.Lang,key)+" "+TranslateEnum(m.Lang,"class",string(o.Class)+".short"),m.transactionHero(o.SlotIdx),o.Cost,o.SlotIdx>=0 && o.SlotIdx<len(m.Party) && m.Gold>=o.Cost)
		}
	case TownPhaseSmithy, TownPhaseTannery:
		st:=m.SmithyState
		if m.TownPhase==TownPhaseTannery {st=m.TanneryState}
		idx:=st.Cursor
		if m.TownPhase==TownPhaseTannery && m.BagLevel<len(bagUpgrades)-1 {
			if idx==0 {
				o:=bagUpgrades[m.BagLevel+1]
				set(fmt.Sprintf("%s (%d)",T(m.Lang,o.NameKey),o.Capacity),"",o.Cost,m.Gold>=o.Cost && o.Level<=m.Legacy.TanneryLevel+1)
				return c
			}
			idx--
		}
		if idx>=0 && idx<len(st.Offers) {
			o:=st.Offers[idx]
			name:=fmt.Sprintf("%s +%d",o.ItemName,o.Level+1)
			if o.Enchant {name=fmt.Sprintf("%s / %s %d",o.ItemName,enchantLabel(m.Lang,o.EnchantKind),o.EnchantLevel)}
			hero:=m.transactionHero(o.HeroIdx)
			set(name,hero+" / "+T(m.Lang,"slot."+string(o.Slot)),o.Cost,hero!="" && m.Gold>=o.Cost)
		}
	case TownPhaseAlchemist:
		st:=m.AlchemistState
		if st.Cursor>=0 && st.Cursor<len(st.Offers) {
			o:=st.Offers[st.Cursor]
			hero:=m.transactionHero(o.HeroIdx)
			set(o.ItemTitle,hero,o.Cost,hero!="" && m.Gold>=o.Cost)
		}
	case TownPhaseDepart:
		c.title=T(m.Lang,"town.gate")
		c.noCost=true
		st:=m.GateState
		switch {
		case st.Mode==gateModeMain && st.Cursor==0:
			f:=max(1,m.MaxFloor)
			set(T(m.Lang,"gate.opt.continue",f,recommendedLevel(f)),"",0,true)
		case st.Mode==gateModeMain && st.Cursor==1:
			set(T(m.Lang,"gate.opt.training"),"",0,len(st.Floors)>0)
		case st.Mode==gateModeFloors && st.FloorCursor>=0 && st.FloorCursor<len(st.Floors):
			o:=st.Floors[st.FloorCursor]
			set(T(m.Lang,"town.gate_floor",o.Floor)+" / "+T(m.Lang,"biome."+string(o.Biome)),"",0,true)
		}
	}
	return c
}

type townTransactionPlan struct {
	lines []string
	ready bool
}

// Full labels are wrapped, never abbreviated for the authoritative choice.
// If the entire choice (including recipient and price) cannot fit, replace
// it with a clear disabled notice and fail closed at the input boundary.
func (m Model) planTownTransaction(width,height int) townTransactionPlan {
	c:=m.townTransactionChoice()
	if width<=0 || height<=0 {return townTransactionPlan{}}
	header:=m.themeStyles().Gold.Render(truncatePlain(c.title,width))
	p:=townTransactionPlan{lines:[]string{header}}
	add:=func(text string) {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		p.lines=append(p.lines,strings.Split(wrapStyledBlock(text,width),"\n")...)
	}
	if !c.valid {
		add(T(m.Lang,"ui.none"))
	} else {
		add("> "+c.action)
		if c.recipient!="" {add(c.recipient)}
		status:=T(m.Lang,"shop.tx.unavailable")
		if c.available {status="[Enter] "+T(m.Lang,"shop.tx.confirm")}
		if !c.credit && !c.noCost && c.cost>m.Gold {status=T(m.Lang,"shop.tx.funds")}
		if !c.noCost {
			amount:=fmt.Sprintf("-%dG",c.cost)
			if c.credit {amount=fmt.Sprintf("+%dG",c.cost)}
			if c.cost==0 {amount="0G"}
			status=amount+" | "+status
		}
		add(status)
	}
	fits:=len(p.lines)<=height
	for _,line:=range p.lines {if terminalCellWidth(line)>width {fits=false}}
	if !fits {
		p.lines=[]string{header}
		add(T(m.Lang,"shop.tx.resize"))
		if len(p.lines)>height {p.lines=p.lines[:height]}
		for i,line:=range p.lines {p.lines[i]=truncateStyledLine(line,width)}
		return p
	}
	p.ready=c.valid && c.available
	return p
}

func (m Model) renderTownTransactionPanel(width,height int) string {
	p:=m.planTownTransaction(width,height)
	content:=strings.Join(p.lines,"\n")
	// The legacy service detail panel remains available on larger screens.
	// It is supplementary; the pinned choice above is authoritative.
	if remaining:=height-len(p.lines); p.ready && remaining>=7 {
		content+="\n"+m.renderTownHub(width,remaining)
	}
	return normalizeLines(content,width,height)
}

// Keyboard shortcuts select the corresponding visible choice first. A
// subsequent explicit confirmation is subject to exactly the same plan.
func (m *Model) blockHiddenTownTransaction(key string) bool {
	if !m.manualTownService() {return false}
	if m.TownPhase==TownPhaseSellLoot && key==" " {
		st:=&m.MarketState
		if st.Section!=MarketSectionLoot || st.LootIdx!=len(m.Bag) {
			st.Section,st.LootIdx=MarketSectionLoot,len(m.Bag)
			st.AdjustLootScroll(len(m.Bag))
			return true
		}
	}
	if m.TownPhase==TownPhaseDepart && m.GateState.Mode==gateModeMain && (key=="1" || key=="2") {
		idx:=0
		if key=="2" {idx=1}
		if m.GateState.Cursor!=idx {m.GateState.Cursor=idx;return true}
	}
	confirm:=key=="enter" || (key==" " && (m.TownPhase==TownPhaseSellLoot || m.TownPhase==TownPhaseDepart)) ||
		(m.TownPhase==TownPhaseDepart && m.GateState.Mode==gateModeMain && (key=="1" || key=="2"))
	if !confirm {return false}
	b:=m.planPlayingFrame(m.TermWidth,m.TermHeight).Budget
	return b.TooSmall || !m.planTownTransaction(b.MapColumns-2,b.MapRows-2).ready
}

func (m Model) townTransactionControls(width int) []string {
	nav:="[↑/↓] "+T(m.Lang,"shop.tx.select")
	switch m.TownPhase {
	case TownPhaseSellLoot: nav+=" | [Tab] | [Space]"
	case TownPhaseSmithy: nav+=" | [←/→]"
	}
	style:=m.themeStyles().Subtle
	return []string{style.Render(truncatePlain(nav,width)),style.Render(truncatePlain(T(m.Lang,"ctl.fixed.shop"),width))}
}
