package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestMagistratePreviewMatchesInvestment(t *testing.T) {
	for i:=0;i<5;i++ {
		m:=transactionFixture(t,TownPhaseMagistrate)
		m.Floor=10
		m.Legacy.TotalInvested=150
		m.Legacy.TreasuryGold=30
		m.MagistrateState.Offers=m.GenerateMagistrateOffers()
		m.MagistrateState.Cursor=i
		o:=m.MagistrateState.Offers[i]
		before:=fingerprint(*m)
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			p:=m.magistrateInvestmentPreview()
			plan:=m.planTownTransaction(160,30)
			text:=stripANSI(strings.Join(plan.lines,"\n"))
			if !p.valid || !plan.ready || !strings.Contains(text,fmt.Sprintf("%dG → %dG",m.Gold,p.gold)) {t.Fatalf("target %v missing forecast",o.Target)}
			for _,effect:=range p.effects {
				if !strings.Contains(text,effect) {t.Fatalf("target %v missing effect %q",o.Target,effect)}
			}
			if o.Target==MagistrateTreasuryGrant && !strings.Contains(text,"30G → 130G") {t.Fatal("inheritance transfer hidden")}
			if fingerprint(*m)!=before {t.Fatal("preview modified state")}
		}
		p:=m.magistrateInvestmentPreview()
		if !m.ExecuteMagistrateInvest(o) {t.Fatal("fixture investment failed")}
		if m.Gold!=p.gold || m.Legacy.TotalInvested!=p.invested || m.Legacy.TreasuryGold!=p.treasury || militiaTierForInvestment(m.Legacy.TotalInvested)!=p.tier {t.Fatal("forecast diverged from actual investment")}
	}
}

func TestMagistratePreviewCapsAndManualResult(t *testing.T) {
	m:=transactionFixture(t,TownPhaseMagistrate)
	m.Lang=LangEN
	m.Gold=10000
	m.Legacy.SmithyLevel=10
	m.Legacy.TanneryLevel=10
	m.Legacy.ChurchLevel=10
	m.Legacy.TavernLevel=10
	m.Legacy.TotalInvested=12000
	m.MagistrateState.Offers=m.GenerateMagistrateOffers()
	m.MagistrateState.Cursor=0
	p:=m.magistrateInvestmentPreview()
	if p.next!=nil || !strings.Contains(strings.Join(p.effects,"\n"),"25% → 25%") {t.Fatal("enchant cap or maximum militia missing")}
	m.MagistrateState.Cursor=1
	if !strings.Contains(strings.Join(m.magistrateInvestmentPreview().effects,"\n"),"50 → 50") {t.Fatal("bag capacity exceeds max")}
	m.MagistrateState.Cursor=3
	if !strings.Contains(strings.Join(m.magistrateInvestmentPreview().effects,"\n"),"40G → 40G") {t.Fatal("inn price floor missing")}
	resizeTransaction(m,160,50)
	gold:=m.Gold
	cost:=m.MagistrateState.Offers[3].Cost
	press(m,"enter")
	if m.Gold!=gold-cost || m.MagistrateState.ActionSummary=="" {t.Fatal("manual result missing")}
	if !strings.Contains(stripANSI(m.renderTownTransactionPanel(160,30)),m.MagistrateState.ActionSummary) {t.Fatal("last investment not displayed")}
	m.Gold=0
	if m.planTownTransaction(160,30).ready {t.Fatal("unaffordable investment enabled")}
	m.MagistrateState.Offers=nil
	if m.magistrateInvestmentPreview().valid || m.planTownTransaction(160,30).ready {t.Fatal("empty investment enabled")}
}
