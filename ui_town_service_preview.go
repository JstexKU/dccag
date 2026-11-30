package main

import (
	"fmt"
	"strings"
)

// Optional previews do not displace the authoritative choice.
func (m Model) withServicePreview(p townTransactionPlan,width,height int) townTransactionPlan {
	switch m.TownPhase {
	case TownPhaseSellLoot:
		return m.withMarketPreview(p,width,height)
	case TownPhaseMagistrate:
		return m.withMagistratePreview(p,width,height)
	case TownPhaseChurch:
		return m.withChurchPreview(p,width,height)
	case TownPhaseTavern:
		return m.withTavernPreview(p,width,height)
	case TownPhaseGuild:
		return m.withGuildPreview(p,width,height)
	default:
		return p
	}
}

type magistratePreview struct {
	valid bool
	gold,invested,treasury int
	tier MilitiaTier
	next *MilitiaTier
	effects []string
}

func (m Model) magistrateInvestmentPreview() magistratePreview {
	st:=m.MagistrateState
	if st.Cursor<0 || st.Cursor>=len(st.Offers) {return magistratePreview{}}
	o:=st.Offers[st.Cursor]
	p:=magistratePreview{valid:true,gold:m.Gold-o.Cost,invested:m.Legacy.TotalInvested+o.Cost,treasury:m.Legacy.TreasuryGold}
	p.tier=militiaTierForInvestment(p.invested)
	p.next=nextMilitiaTier(p.invested)
	// Copy scalar legacy levels; never execute a transaction or generate
	// a random hero or equipment to obtain a preview.
	after:=m
	add:=func(key string,args ...any) {p.effects=append(p.effects,T(m.Lang,key,args...))}
	switch o.Target {
	case MagistrateSmithy:
		after.Legacy.SmithyLevel++
		add("shop.magistrate.forge_discount",m.Legacy.SmithyLevel*18,after.Legacy.SmithyLevel*18)
		add("shop.magistrate.enchant_discount",min(enchantDiscountCap,enchantDiscountStep*max(0,m.Legacy.SmithyLevel)),min(enchantDiscountCap,enchantDiscountStep*max(0,after.Legacy.SmithyLevel)))
		add("shop.magistrate.enchant_cap",m.enchantLevelCap(),after.enchantLevelCap())
		add("shop.magistrate.enchant_kinds",len(m.enchantKindsAvailable()),len(after.enchantKindsAvailable()))
		add("shop.magistrate.recruit_atk",m.Legacy.SmithyLevel,after.Legacy.SmithyLevel)
	case MagistrateTannery:
		after.Legacy.TanneryLevel++
		add("shop.magistrate.forge_discount",m.Legacy.TanneryLevel*14,after.Legacy.TanneryLevel*14)
		beforeCap:=bagUpgrades[min(len(bagUpgrades)-1,max(0,m.Legacy.TanneryLevel))].Capacity
		afterCap:=bagUpgrades[min(len(bagUpgrades)-1,max(0,after.Legacy.TanneryLevel))].Capacity
		add("shop.magistrate.bag_cap",beforeCap,afterCap)
	case MagistrateChurch:
		after.Legacy.ChurchLevel++
		add("shop.magistrate.church_price",m.ChurchBaseCost(),after.ChurchBaseCost())
		add("shop.magistrate.cleanse_price",m.ChurchBaseCost()/3,after.ChurchBaseCost()/3)
		add("shop.magistrate.veteran_price",max(45,60+m.Floor*25-m.Legacy.ChurchLevel*8),max(45,60+m.Floor*25-after.Legacy.ChurchLevel*8))
	case MagistrateTavern:
		after.Legacy.TavernLevel++
		// Tavern prices use pure arithmetic, no RNG.
		before,now:=m.GenerateTavernOffers(),after.GenerateTavernOffers()
		add("shop.magistrate.inn_price",before[0].Cost,now[0].Cost)
		add("shop.magistrate.barn_price",before[1].Cost,now[1].Cost)
	case MagistrateTreasuryGrant:
		p.treasury+=o.Cost
	default:
		return magistratePreview{}
	}
	return p
}

func (m Model) withMagistratePreview(plan townTransactionPlan,width,height int) townTransactionPlan {
	if !plan.fits || width<2 {return plan}
	add:=func(text string) bool {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		rows:=strings.Split(wrapStyledBlock(text,width),"\n")
		if len(plan.lines)+len(rows)>height {return false}
		for _,row:=range rows {if terminalCellWidth(row)>width {return false}}
		plan.lines=append(plan.lines,rows...)
		return true
	}
	p:=m.magistrateInvestmentPreview()
	if p.valid {
		if plan.ready {
			add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,p.gold))
		}
		for _,effect:=range p.effects {add(effect)}
		add(T(m.Lang,"shop.magistrate.invested",m.Legacy.TotalInvested,p.invested))
		before:=militiaTierForInvestment(m.Legacy.TotalInvested)
		add(T(m.Lang,"shop.magistrate.militia",T(m.Lang,before.TitleKey),T(m.Lang,p.tier.TitleKey)))
		if p.next!=nil {
			add(T(m.Lang,"shop.magistrate.next_tier",T(m.Lang,p.next.TitleKey),p.next.InvestFloor-p.invested))
		} else {add(T(m.Lang,"shop.magistrate.max_tier"))}
	}
	if m.MagistrateState.ActionSummary!="" {add(T(m.Lang,"shop.magistrate.last",m.MagistrateState.ActionSummary))}
	return plan
}
