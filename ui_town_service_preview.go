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
	case TownPhaseSmithy:
		return m.withSmithyPreview(p,width,height)
	case TownPhaseTannery:
		return m.withTanneryPreview(p,width,height)
	case TownPhaseAlchemist:
		return m.withAlchemistPreview(p,width,height)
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


// The forecast copies both item and hero. In particular, an upgrade must
// not increment the live item through a pointer shared by a copied Model.
type forgeItemPreview struct {
	valid bool
	before, after EquipItem
	heroBefore, heroAfter marketHeroStats
	goldAfter int
	replacing bool
}

func (m Model) forgeItemForecast(o UpgradeOffer) forgeItemPreview {
	if o.HeroIdx<0 || o.HeroIdx>=len(m.Party) || m.Party[o.HeroIdx]==nil {return forgeItemPreview{}}
	h:=m.Party[o.HeroIdx]
	it:=h.GetItemInSlot(o.Slot)
	if it==nil || h.IsDead || h.IsDowned {return forgeItemPreview{}}
	p:=forgeItemPreview{valid:true,before:*it,after:*it,heroBefore:marketStats(h),goldAfter:m.Gold-o.Cost}
	if o.Enchant {
		if o.Slot!=SlotWeapon || !kindIn(m.enchantKindsAvailable(),o.EnchantKind) {return forgeItemPreview{}}
		want:=1
		if it.Enchant!=nil {
			p.replacing=it.Enchant.Kind!=o.EnchantKind
			if !p.replacing {want=it.Enchant.Level+1}
		}
		if want!=o.EnchantLevel || want>m.enchantLevelCap() || o.Cost!=m.enchantCost(it,want,p.replacing) {return forgeItemPreview{}}
		p.after.Enchant=&Enchant{Kind:o.EnchantKind,Level:want}
	} else {
		if it.UpgradeLevel>=maxUpgradeLevel {return forgeItemPreview{}}
		p.after.UpgradeLevel++
	}
	copyHero:=*h
	copyHero.SetItemInSlot(o.Slot,&p.after)
	p.heroAfter=marketStats(&copyHero)
	return p
}

// Describe actual effective weapon properties, not guaranteed combat
// damage. Piercing is a percentage of enemy defense, not weapon damage.
func (m Model) forgeWeaponEffects(it *EquipItem) string {
	h:=Hero{Weapon:it}
	var parts []string
	for _,ef:=range h.weaponEffects() {
		name:=T(m.Lang,"enchant."+string(ef.Kind))
		if ef.Innate {name+=" ("+T(m.Lang,"shop.forge.innate")+")"} else {name+=fmt.Sprintf(" %d",ef.Level)}
		parts=append(parts,fmt.Sprintf("%s %d%%",name,ef.pct()))
	}
	if len(parts)==0 {return T(m.Lang,"ui.none")}
	return strings.Join(parts,", ")
}

func (m Model) withSmithyPreview(plan townTransactionPlan,width,height int) townTransactionPlan {
	if !plan.fits || width<2 {return plan}
	add:=func(text string) bool {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		rows:=strings.Split(wrapStyledBlock(text,width),"\n")
		if len(plan.lines)+len(rows)>height {return false}
		for _,row:=range rows {if terminalCellWidth(row)>width {return false}}
		plan.lines=append(plan.lines,rows...)
		return true
	}
	st:=m.SmithyState
	kinds:=m.enchantKindsAvailable()
	kind:=st.EnchantKind
	if !kindIn(kinds,kind) {kind=kinds[0]}
	add(T(m.Lang,"shop.forge.kind_selected",T(m.Lang,"enchant."+string(kind)),m.enchantLevelCap()))
	if st.Cursor>=0 && st.Cursor<len(st.Offers) {
		o:=st.Offers[st.Cursor]
		p:=m.forgeItemForecast(o)
		if p.valid {
			if o.Enchant {
				before:=T(m.Lang,"ui.none")
				if p.before.Enchant!=nil {before=fmt.Sprintf("%s %d",T(m.Lang,"enchant."+string(p.before.Enchant.Kind)),p.before.Enchant.Level)}
				after:=fmt.Sprintf("%s %d",T(m.Lang,"enchant."+string(o.EnchantKind)),o.EnchantLevel)
				add(T(m.Lang,"shop.forge.enchant_change",before,after))
				if p.replacing {add(T(m.Lang,"shop.forge.replace_notice",replaceSurchargePct))}
			} else {
				add(T(m.Lang,"shop.forge.upgrade_change",p.before.UpgradeLevel,p.after.UpgradeLevel,maxUpgradeLevel))
			}
			stat:=T(m.Lang,"ui.def_short")
			if o.Slot==SlotWeapon {stat=T(m.Lang,"ui.atk_short")}
			add(fmt.Sprintf("%s %s: %d → %d (%+d)",T(m.Lang,"shop.market.preview_item"),stat,p.before.TotalStat(),p.after.TotalStat(),p.after.TotalStat()-p.before.TotalStat()))
			add(fmt.Sprintf("%s %d→%d (%+d) | %s %d→%d (%+d)",T(m.Lang,"ui.atk_short"),p.heroBefore.atk,p.heroAfter.atk,p.heroAfter.atk-p.heroBefore.atk,T(m.Lang,"ui.def_short"),p.heroBefore.def,p.heroAfter.def,p.heroAfter.def-p.heroBefore.def))
			if o.Slot==SlotWeapon {
				add(T(m.Lang,"shop.forge.effects_change",m.forgeWeaponEffects(&p.before),m.forgeWeaponEffects(&p.after)))
				if o.Enchant {
					key:="shop.forge.effect_"+string(o.EnchantKind)
					add(T(m.Lang,key))
				}
			}
			if plan.ready {add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,p.goldAfter))}
		}
	} else {add(T(m.Lang,"shop.forge.no_items"))}
	var names []string
	for _,k:=range kinds {names=append(names,T(m.Lang,"enchant."+string(k)))}
	add(T(m.Lang,"shop.forge.available_kinds",strings.Join(names,", ")))
	return plan
}


// The bag row is synthetic and precedes actual equipment offers while
// another bag tier exists. Match the existing manual input offset exactly.
type tanneryBagForecast struct {
	valid, unlocked bool
	current, next BagUpgrade
	occupied, goldAfter, requiredLevel int
}

func (m Model) tanneryBagPreview() tanneryBagForecast {
	if m.BagLevel<0 || m.BagLevel>=len(bagUpgrades)-1 {return tanneryBagForecast{}}
	p:=tanneryBagForecast{valid:true,current:bagUpgrades[m.BagLevel],next:bagUpgrades[m.BagLevel+1],occupied:len(m.Bag)}
	p.requiredLevel=p.next.Level-1
	p.unlocked=m.Legacy.TanneryLevel>=p.requiredLevel
	p.goldAfter=m.Gold-p.next.Cost
	return p
}

func (m Model) withTanneryPreview(plan townTransactionPlan,width,height int) townTransactionPlan {
	if !plan.fits || width<2 {return plan}
	add:=func(text string) bool {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		rows:=strings.Split(wrapStyledBlock(text,width),"\n")
		if len(plan.lines)+len(rows)>height {return false}
		for _,row:=range rows {if terminalCellWidth(row)>width {return false}}
		plan.lines=append(plan.lines,rows...)
		return true
	}
	st:=m.TanneryState
	idx:=st.Cursor
	bag:=m.tanneryBagPreview()
	if bag.valid && idx==0 {
		// Put the lock reason before supplementary capacity and price rows.
		if !bag.unlocked {
			add(T(m.Lang,"shop.tannery.locked",bag.requiredLevel,m.Legacy.TanneryLevel))
		}
		add(T(m.Lang,"shop.tannery.capacity",bag.current.Capacity,bag.next.Capacity,bag.next.Capacity-bag.current.Capacity))
		add(T(m.Lang,"shop.tannery.occupied",bag.occupied,bag.current.Capacity,bag.next.Capacity))
		add(T(m.Lang,"shop.tannery.current_bag",T(m.Lang,bag.current.NameKey)))
		if bag.unlocked {add(T(m.Lang,"shop.tannery.required",bag.requiredLevel,m.Legacy.TanneryLevel))}
		if plan.ready {add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,bag.goldAfter))}
		return plan
	}
	if bag.valid {idx--}
	if idx>=0 && idx<len(st.Offers) {
		o:=st.Offers[idx]
		p:=m.forgeItemForecast(o)
		if p.valid {
			if p.before.Category==ArmorLight || p.before.Category==ArmorMedium || p.before.Category==ArmorHeavy {
				add(T(m.Lang,"shop.tannery.category",T(m.Lang,"shop.tannery.armor_"+string(p.before.Category))))
			}
			add(T(m.Lang,"shop.tannery.upgrade",p.before.UpgradeLevel,p.after.UpgradeLevel,maxUpgradeLevel))
			stat:=T(m.Lang,"ui.def_short")
			if o.Slot==SlotWeapon {stat=T(m.Lang,"ui.atk_short")}
			add(fmt.Sprintf("%s %s: %d → %d (%+d)",T(m.Lang,"shop.market.preview_item"),stat,p.before.TotalStat(),p.after.TotalStat(),p.after.TotalStat()-p.before.TotalStat()))
			add(fmt.Sprintf("%s %d→%d (%+d) | %s %d→%d (%+d)",T(m.Lang,"ui.atk_short"),p.heroBefore.atk,p.heroAfter.atk,p.heroAfter.atk-p.heroBefore.atk,T(m.Lang,"ui.def_short"),p.heroBefore.def,p.heroAfter.def,p.heroAfter.def-p.heroBefore.def))
			if plan.ready {add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,p.goldAfter))}
		}
	} else if len(st.Offers)==0 && !bag.valid {add(T(m.Lang,"shop.forge.no_items"))}
	add(fmt.Sprintf("%s: %d/%d",T(m.Lang,"ui.bag"),len(m.Bag),m.currentBagCapacity()))
	if !bag.valid && m.BagLevel==len(bagUpgrades)-1 {add(T(m.Lang,"shop.tannery.max_bag"))}
	return plan
}


// The alchemist preview is purely descriptive. Purchasing a potion adds
// it to the belt, whereas mutations and elixirs take effect immediately.
type alchemistForecast struct {
	valid, eligible bool
	before, after marketHeroStats
	hp,mp,nextHP,nextMP int
	mutations,mutationCap,slots,slotCap int
	potion Potion
	expBefore,expAfter,goldAfter int
}

func (m Model) alchemistOfferForecast(o AlchemistOffer) alchemistForecast {
	if o.HeroIdx<0 || o.HeroIdx>=len(m.Party) || m.Party[o.HeroIdx]==nil {return alchemistForecast{}}
	h:=m.Party[o.HeroIdx]
	p:=alchemistForecast{valid:true,eligible:!h.IsDead&&!h.IsDowned,before:marketStats(h),hp:h.HP,mp:h.MP,mutations:h.Mutations.Total(),mutationCap:maxHeroMutations(h.Level),slots:len(h.Potions),slotCap:m.MaxPotionSlots(),expBefore:h.ExpElixirPct,expAfter:h.ExpElixirPct,goldAfter:m.Gold-o.Cost}
	copyHero:=*h
	switch o.Type {
	case AlchemistActionMutation:
		p.eligible=p.eligible && p.mutations<p.mutationCap
		switch o.MutType {
		case MutChimera:
			copyHero.MaxHP+=8;copyHero.HP+=8;copyHero.MaxMP+=5;copyHero.MP+=5;copyHero.BaseAtk++;copyHero.BaseDef++
		case MutFury:
			copyHero.BaseAtk+=3;copyHero.MaxHP+=2;copyHero.HP+=2
		case MutTitan:
			copyHero.MaxHP+=20;copyHero.HP+=20
		case MutAether:
			copyHero.MaxMP+=14;copyHero.MP+=14;copyHero.BaseAtk++
		case MutBastion:
			copyHero.BaseDef+=2;copyHero.MaxHP+=6;copyHero.HP+=6
		default:
			return alchemistForecast{}
		}
	case AlchemistActionPotion:
		p.eligible=p.eligible && m.alchemistPotionHasRoom(o)
		p.potion=createPotion(o.PotType,SizeSmall,m.Floor)
	case AlchemistActionElixir:
		p.eligible=p.eligible && h.ExpElixirPct==0
		p.expAfter=o.ExpPct
	default:
		return alchemistForecast{}
	}
	p.after=marketStats(&copyHero)
	p.nextHP,p.nextMP=copyHero.HP,copyHero.MP
	return p
}

func (m Model) withAlchemistPreview(plan townTransactionPlan,width,height int) townTransactionPlan {
	if !plan.fits || width<2 {return plan}
	add:=func(text string) bool {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		rows:=strings.Split(wrapStyledBlock(text,width),"\n")
		if len(plan.lines)+len(rows)>height {return false}
		for _,row:=range rows {if terminalCellWidth(row)>width {return false}}
		plan.lines=append(plan.lines,rows...)
		return true
	}
	st:=m.AlchemistState
	if st.Cursor<0 || st.Cursor>=len(st.Offers) {
		if len(st.Offers)==0 {add(T(m.Lang,"shop.alchemist.no_offers"))}
		// Report real per-hero limits, not the claim that every belt is full.
		for i,h:=range m.Party {
			if h==nil || h.IsDead || h.IsDowned {continue}
			if !add(fmt.Sprintf("%s | %s | %s | XP +%d%%",m.transactionHero(i),T(m.Lang,"shop.alchemist.mutation_count",h.Mutations.Total(),maxHeroMutations(h.Level)),T(m.Lang,"shop.alchemist.belt_count",len(h.Potions),m.MaxPotionSlots()),h.ExpElixirPct)) {break}
		}
		return plan
	}
	o:=st.Offers[st.Cursor]
	p:=m.alchemistOfferForecast(o)
	if !p.valid {return plan}
	switch o.Type {
	case AlchemistActionMutation:
		add(T(m.Lang,"shop.alchemist.mutation_now"))
		add(T(m.Lang,"shop.alchemist.mutation_count",p.mutations,p.mutationCap)+fmt.Sprintf(" → %d/%d",p.mutations+1,p.mutationCap))
		if !p.eligible {add(T(m.Lang,"shop.alchemist.limit"))}
		add(fmt.Sprintf("HP %d/%d → %d/%d | MP %d/%d → %d/%d",p.hp,p.before.hp,p.nextHP,p.after.hp,p.mp,p.before.mp,p.nextMP,p.after.mp))
		add(fmt.Sprintf("%s %d→%d (%+d) | %s %d→%d (%+d)",T(m.Lang,"ui.atk_short"),p.before.atk,p.after.atk,p.after.atk-p.before.atk,T(m.Lang,"ui.def_short"),p.before.def,p.after.def,p.after.def-p.before.def))
	case AlchemistActionPotion:
		add(T(m.Lang,"shop.alchemist.potion_later"))
		if p.eligible {
			add(T(m.Lang,"shop.alchemist.belt_count",p.slots,p.slotCap)+fmt.Sprintf(" → %d/%d",p.slots+1,p.slotCap))
		} else {
			add(T(m.Lang,"shop.alchemist.belt_count",p.slots,p.slotCap))
		}
		if !p.eligible {add(T(m.Lang,"shop.alchemist.limit"))}
		switch p.potion.Type {
		case PotionHP: add(T(m.Lang,"shop.alchemist.potion_hp",p.potion.Power))
		case PotionMP: add(T(m.Lang,"shop.alchemist.potion_mp",p.potion.Power))
		case PotionStress: add(T(m.Lang,"shop.alchemist.potion_stress",p.potion.Power))
		}
	case AlchemistActionElixir:
		add(T(m.Lang,"shop.alchemist.elixir_duration",p.expBefore,p.expAfter))
		add(T(m.Lang,"shop.alchemist.elixir_gap",m.Party[o.HeroIdx].Level,m.targetLevel()))
		if !p.eligible {add(T(m.Lang,"shop.alchemist.limit"))}
	}
	if plan.ready && p.eligible {add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,p.goldAfter))}
	return plan
}
