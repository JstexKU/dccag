package main

import (
	"fmt"
	"strings"
	"testing"
)

func smithyPreviewFixture(t *testing.T) *Model {
	t.Helper()
	m:=transactionFixture(t,TownPhaseSmithy)
	m.Gold=10000
	m.Legacy.SmithyLevel=2
	h:=m.Party[0]
	h.Class=ClassWarrior
	h.IsDead,h.IsDowned=false,false
	h.SetItemInSlot(SlotWeapon,&EquipItem{BaseNameKey:"item.sword",Slot:SlotWeapon,Material:MetalMaterials[0],BaseStat:7,UpgradeLevel:1,Prefix:&PrefixDef{Key:"prefix.fire",Element:ElemFire,Bonus:3}})
	return m
}

func TestSmithyForecastMatchesExecution(t *testing.T) {
	for _,mode:=range []string{"upgrade","new","replace","enchant-upgrade"} {
		m:=smithyPreviewFixture(t)
		h:=m.Party[0]
		m.SmithyState.EnchantKind=EnchantFire
		if mode=="replace" {h.Weapon.Enchant=&Enchant{Kind:EnchantPoison,Level:2}}
		if mode=="enchant-upgrade" {h.Weapon.Enchant=&Enchant{Kind:EnchantFire,Level:1}}
		m.SmithyState.Offers=m.GenerateSmithyOffers()
		found:=false
		for i,o:=range m.SmithyState.Offers {
			if o.HeroIdx==0 && o.Slot==SlotWeapon && o.Enchant==(mode!="upgrade") {m.SmithyState.Cursor=i;found=true;break}
		}
		if !found {t.Fatalf("%s: missing offer",mode)}
		o:=m.SmithyState.Offers[m.SmithyState.Cursor]
		p:=m.forgeItemForecast(o)
		if !p.valid || p.replacing!=(mode=="replace") {t.Fatal("invalid forecast")}
		before:=fingerprint(*m)
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			plan:=m.planTownTransaction(160,40)
			frame:=stripANSI(strings.Join(plan.lines,"\n"))
			if !plan.ready || !strings.Contains(frame,fmt.Sprintf("%dG → %dG",m.Gold,p.goldAfter)) {t.Fatal("forecast treasury missing")}
			if o.Enchant {
				if !strings.Contains(frame,fmt.Sprintf("%s %d",T(lang,"enchant.fire"),o.EnchantLevel)) {t.Fatal("enchantment missing")}
				if strings.Count(m.forgeWeaponEffects(&p.after),T(lang,"enchant.fire"))!=1 {t.Fatal("duplicate innate effect")}
			}
			if fingerprint(*m)!=before || *h.Weapon!=p.before {t.Fatal("preview modified live equipment")}
		}
		if !m.ExecuteSmithyUpgrade(o) {t.Fatalf("%s: execution failed",mode)}
		if m.Gold!=p.goldAfter || h.Weapon.TotalStat()!=p.after.TotalStat() || marketStats(h)!=p.heroAfter {t.Fatal("forecast differs from execution")}
		if o.Enchant && *h.Weapon.Enchant!=*p.after.Enchant {t.Fatal("enchantment differs")}
	}
}

func TestSmithyForecastLimitsAndEmpty(t *testing.T) {
	m:=smithyPreviewFixture(t)
	m.Lang=LangEN
	h:=m.Party[0]
	h.Weapon.UpgradeLevel=maxUpgradeLevel
	if m.forgeItemForecast(UpgradeOffer{HeroIdx:0,Slot:SlotWeapon}).valid {t.Fatal("forecast exceeded upgrade limit")}
	h.Weapon.Enchant=&Enchant{Kind:EnchantFire,Level:maxEnchantLevel}
	if m.forgeItemForecast(UpgradeOffer{HeroIdx:0,Slot:SlotWeapon,Enchant:true,EnchantKind:EnchantFire,EnchantLevel:maxEnchantLevel+1}).valid {t.Fatal("forecast exceeded enchant limit")}
	m.SmithyState.Offers=nil
	plan:=m.planTownTransaction(160,30)
	frame:=stripANSI(strings.Join(plan.lines,"\n"))
	if plan.ready || !strings.Contains(frame,T(m.Lang,"shop.forge.no_items")) {t.Fatal("empty state missing")}
}
