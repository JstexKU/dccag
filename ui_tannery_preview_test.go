package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestTanneryBagPreviewMatchesUpgrade(t *testing.T) {
	m:=transactionFixture(t,TownPhaseTannery)
	m.BagLevel=0
	m.Legacy.TanneryLevel=1
	m.TanneryState.Cursor=0
	p:=m.tanneryBagPreview()
	if !p.valid || !p.unlocked || p.current.Capacity!=5 || p.next.Capacity!=8 || p.requiredLevel!=1 {t.Fatal("invalid bag forecast")}
	before:=fingerprint(*m)
	for _,lang:=range SupportedLanguages {
		m.Lang=lang
		plan:=m.planTownTransaction(160,30)
		frame:=stripANSI(strings.Join(plan.lines,"\n"))
		if !plan.ready || !strings.Contains(frame,T(lang,"shop.tannery.capacity",5,8,3)) || !strings.Contains(frame,fmt.Sprintf("%dG → %dG",m.Gold,p.goldAfter)) {t.Fatal("bag forecast missing")}
		if fingerprint(*m)!=before || len(m.Bag)!=p.occupied {t.Fatal("forecast mutated state")}
	}
	if !m.ExecuteBagUpgrade() || m.currentBagCapacity()!=p.next.Capacity || m.Gold!=p.goldAfter || len(m.Bag)!=p.occupied {t.Fatal("forecast differs from actual bag purchase")}
}

func TestTanneryBagPreviewLockedAndMaximum(t *testing.T) {
	m:=transactionFixture(t,TownPhaseTannery)
	m.Lang=LangEN
	m.BagLevel=1
	m.Legacy.TanneryLevel=1
	m.TanneryState.Cursor=0
	p:=m.tanneryBagPreview()
	plan:=m.planTownTransaction(160,30)
	if p.unlocked || plan.ready || !strings.Contains(stripANSI(strings.Join(plan.lines,"\n")),T(m.Lang,"shop.tannery.locked",2,1)) {t.Fatal("locked bag reason missing")}
	m.Legacy.TanneryLevel=2
	m.Gold=0
	if m.planTownTransaction(160,30).ready {t.Fatal("unaffordable bag enabled")}
	m.BagLevel=len(bagUpgrades)-1
	m.TanneryState.Offers=nil
	plan=m.planTownTransaction(160,30)
	if m.tanneryBagPreview().valid || plan.ready || !strings.Contains(stripANSI(strings.Join(plan.lines,"\n")),T(m.Lang,"shop.tannery.max_bag")) {t.Fatal("maximum bag state missing")}
}

func TestTanneryEquipmentPreviewMatchesUpgrade(t *testing.T) {
	for _,bagLevel:=range []int{0,len(bagUpgrades)-1} {
		m:=transactionFixture(t,TownPhaseTannery)
		m.BagLevel=bagLevel
		h:=m.Party[0]
		h.IsDead,h.IsDowned=false,false
		h.SetItemInSlot(SlotChest,&EquipItem{Slot:SlotChest,Category:ArmorLight,Material:MetalMaterials[0],BaseStat:7,UpgradeLevel:1})
		m.TanneryState.Offers=m.GenerateTanneryOffers()
		found:=false
		for i,o:=range m.TanneryState.Offers {
			if o.HeroIdx==0 && o.Slot==SlotChest {
				m.TanneryState.Cursor=i
				if bagLevel<len(bagUpgrades)-1 {m.TanneryState.Cursor++}
				found=true
				break
			}
		}
		if !found {t.Fatal("fixture armor offer missing")}
		idx:=m.TanneryState.Cursor
		if bagLevel<len(bagUpgrades)-1 {idx--}
		o:=m.TanneryState.Offers[idx]
		p:=m.forgeItemForecast(o)
		if !p.valid {t.Fatal("invalid armor forecast")}
		before:=fingerprint(*m)
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			plan:=m.planTownTransaction(160,30)
			frame:=stripANSI(strings.Join(plan.lines,"\n"))
			if !plan.ready || !strings.Contains(frame,T(lang,"shop.tannery.armor_light")) || !strings.Contains(frame,fmt.Sprintf("%dG → %dG",m.Gold,p.goldAfter)) {t.Fatal("wrong equipment selection")}
			if fingerprint(*m)!=before || *h.GetItemInSlot(SlotChest)!=p.before {t.Fatal("forecast mutated equipment")}
		}
		if !m.ExecuteTanneryUpgrade(o) || m.Gold!=p.goldAfter || h.GetItemInSlot(SlotChest).TotalStat()!=p.after.TotalStat() || marketStats(h)!=p.heroAfter {t.Fatal("forecast differs from actual armor upgrade")}
	}
}
