package main

import (
	"fmt"
	"strings"
	"testing"
)

func marketPreviewFixture(t *testing.T,filled,replace bool) *Model {
	t.Helper()
	m:=transactionFixture(t,TownPhaseSellLoot)
	h:=m.Party[0]
	if replace {
		h.SetItemInSlot(SlotWeapon,&EquipItem{BaseNameKey:"item.sword",Slot:SlotWeapon,Material:MetalMaterials[0],BaseStat:7,BonusHP:8,BonusMP:3,SpeedBonus:2,Value:21})
	} else {h.SetItemInSlot(SlotWeapon,nil)}
	m.Bag=nil
	if filled {
		for i:=0;i<m.currentBagCapacity();i++ {
			m.Bag=append(m.Bag,EquipItem{Slot:SlotHead,Value:5})
		}
	}
	m.MarketState.Section=MarketSectionShop
	m.MarketState.ShopIdx=0
	m.MarketState.Offers=[]MarketOffer{{Item:EquipItem{BaseNameKey:"item.sword",Slot:SlotWeapon,Material:MetalMaterials[1],BaseStat:9,BonusHP:2,BonusMP:9,SpeedBonus:1,BlockBonus:2,Value:48},HeroIdx:0,Slot:SlotWeapon,Cost:48,StatDiff:999,IsMissing:!replace}}
	return m
}

func TestMarketPreviewMatchesRealPurchase(t *testing.T) {
	for _,filled:=range []bool{false,true} {
		for _,replace:=range []bool{false,true} {
			m:=marketPreviewFixture(t,filled,replace)
			before:=fingerprint(*m)
			p:=m.marketTradePreview()
			if !p.valid || !p.purchase || p.replace!=replace || p.overflow!=(filled&&replace) || p.newStat-p.oldStat==999 {t.Fatal("incorrect market forecast")}
			if p.overflow && p.credit!=21 {t.Fatal("automatic sale credit must equal base value")}
			for _,lang:=range SupportedLanguages {
				m.Lang=lang
				plan:=m.planTownTransaction(120,24)
				frame:=stripANSI(m.renderTownTransactionPanel(120,24))
				if !plan.ready || !strings.Contains(frame,fmt.Sprintf("%dG → %dG",m.Gold,p.goldAfter)) {t.Fatal("forecast missing")}
				if p.overflow && !strings.Contains(frame,"+21G") {t.Fatal("automatic sale warning missing")}
				if !strings.Contains(frame,fmt.Sprintf("(%+d)",p.newStat-p.oldStat)) {t.Fatal("actual item delta missing")}
				if fingerprint(*m)!=before {t.Fatal("market preview mutated state")}
			}
			if !m.ExecuteMarketBuy(m.MarketState.Offers[0]) {t.Fatal("fixture purchase failed")}
			if m.Gold!=p.goldAfter || len(m.Bag)!=p.bagAfter || marketStats(m.Party[0])!=p.after {t.Fatal("forecast differs from actual purchase")}
		}
	}
}

func TestMarketPreviewMatchesSales(t *testing.T) {
	for _,all:=range []bool{false,true} {
		m:=marketPreviewFixture(t,false,true)
		m.Bag=[]EquipItem{{Value:12},{Value:24}}
		m.MarketState.Section=MarketSectionLoot
		m.MarketState.LootIdx=0
		if all {m.MarketState.LootIdx=len(m.Bag)}
		p:=m.marketTradePreview()
		if !p.valid || p.purchase || p.all!=all {t.Fatal("invalid sale preview")}
		if all {m.ExecuteMarketSellAll()} else {m.ExecuteMarketSellLoot(0)}
		if m.Gold!=p.goldAfter || len(m.Bag)!=p.bagAfter {t.Fatal("sale preview differs from actual")}
	}
}

func TestMarketOverflowNoticeIsAuthoritative(t *testing.T) {
	m:=marketPreviewFixture(t,true,true)
	m.Lang=LangEN
	p:=m.planTownTransaction(100,16)
	if !p.ready || !strings.Contains(strings.Join(p.lines,"\n"),"+21G") {t.Fatal("visible auto-sale warning required")}
	p=m.planTownTransaction(38,3)
	if p.ready {t.Fatal("hidden auto-sale warning must block confirmation")}
	m.Gold=0
	p=m.planTownTransaction(120,24)
	if p.ready || strings.Contains(strings.Join(p.lines,"\n"),"[Enter]") {t.Fatal("unaffordable purchase enabled")}
	m.MarketState.Offers=nil
	if m.marketTradePreview().valid {t.Fatal("empty offers forecasted purchase")}
}
