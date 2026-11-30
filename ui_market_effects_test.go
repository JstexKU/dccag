package main

import (
	"strings"
	"testing"
)

func TestMarketEffectsCompareActualWeaponEffects(t *testing.T) {
	m:=marketPreviewFixture(t,false,true)
	m.Lang=LangEN
	old:=m.Party[0].Weapon
	old.Prefix=&PrefixDef{Key:"prefix.fire",Element:ElemFire,Bonus:3}
	old.Enchant=&Enchant{Kind:EnchantFire,Level:2}
	old.Suffix=&SuffixDef{Key:"suffix.vampirism",Effect:SuffVampirism,Bonus:25}
	offer:=&m.MarketState.Offers[0].Item
	offer.Prefix=&PrefixDef{Key:"prefix.frost",Element:ElemFrost,Bonus:2}
	offer.CritBonus=3
	before:=fingerprint(*m)
	lost,gained:=m.marketEffectChanges(SlotWeapon,old,offer)
	l,g:=strings.Join(lost,"; "),strings.Join(gained,"; ")
	if strings.Count(l,T(m.Lang,"enchant.fire"))!=1 || !strings.Contains(l,"45%") || strings.Contains(l,"18%") {t.Fatalf("incorrect effective enchantments: %s",l)}
	if !strings.Contains(l,T(m.Lang,"char.suffix.vampirism")) || !strings.Contains(g,"9%") || !strings.Contains(g,T(m.Lang,"char.bonus.crit",3)) {t.Fatal("missing loss or gain")}
	for _,lang:=range SupportedLanguages {
		m.Lang=lang
		p:=m.planTownTransaction(160,40)
		frame:=strings.Join(p.lines,"\n")
		if !p.ready || !strings.Contains(frame,strings.Split(T(lang,"shop.market.effects_lost","x"),"x")[0]) || !strings.Contains(frame,strings.Split(T(lang,"shop.market.effects_gained","x"),"x")[0]) {t.Fatal("comparison missing")}
		if fingerprint(*m)!=before {t.Fatal("comparison mutated live equipment")}
	}
	lost,gained=m.marketEffectChanges(SlotWeapon,offer,offer)
	if len(lost)+len(gained)!=0 {t.Fatal("identical item reports a change")}
}

func TestMarketBulkEffectsAndResult(t *testing.T) {
	m:=transactionFixture(t,TownPhaseSellLoot)
	m.Lang=LangEN
	resizeTransaction(m,160,50)
	press(m," ")
	p:=m.planTownTransaction(100,20)
	if !p.ready || !strings.Contains(strings.Join(p.lines,"\n"),T(m.Lang,"shop.market.bulk_stress")) {t.Fatal("bulk effect must be visible before confirmation")}
	gold:=m.Gold
	credit:=m.Bag[0].Value*2
	press(m,"enter")
	if m.Gold!=gold+credit || m.MarketState.ActionSummary!=T(m.Lang,"shop.market.result_bulk",credit) {t.Fatal("incorrect actual bulk result")}
	p=m.planTownTransaction(100,20)
	if !strings.Contains(strings.Join(p.lines,"\n"),m.MarketState.ActionSummary) {t.Fatal("last trade missing")}
	press(m,"tab")
	if !strings.Contains(stripANSI(m.renderTownTransactionPanel(100,20)),T(m.Lang,"shop.tx.purchases")) {t.Fatal("active purchase section missing")}
}
