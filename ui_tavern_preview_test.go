package main

import (
	"fmt"
	"strings"
	"testing"
)

func tavernForecastFixture(t *testing.T) *Model {
	t.Helper()
	m:=transactionFixture(t,TownPhaseTavern)
	for i,h:=range m.Party {
		h.IsDead,h.IsDowned=false,false
		h.MaxHP,h.MaxMP=101,21
		h.HP,h.MP=3,1
		h.Stress=80
		if i==1 {h.IsDead=true}
		if i==2 {h.IsDowned=true}
		if i==3 {h.HP,h.MP=101,50}
	}
	m.TavernState.Offers=m.GenerateTavernOffers()
	return m
}

func TestTavernForecastMatchesActualRest(t *testing.T) {
	for index:=0;index<2;index++ {
		m:=tavernForecastFixture(t)
		m.TavernState.Cursor=index
		p:=m.tavernRestForecast(index)
		if !p.valid || len(p.heroes)!=len(m.Party) {t.Fatal("forecast missing heroes")}
		if index==1 && (p.heroes[0].nextHP!=40 || p.heroes[0].nextMP!=40) {t.Fatal("existing hayloft HP-based mana rule changed")}
		if p.heroes[1].nextHP!=3 || p.heroes[2].nextMP!=1 {t.Fatal("rest revives ineligible hero")}
		before:=fingerprint(*m)
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			plan:=m.planTownTransaction(160,40)
			frame:=stripANSI(strings.Join(plan.lines,"\n"))
			if !plan.ready || !strings.Contains(frame,fmt.Sprintf("%dG → %dG",m.Gold,p.goldAfter)) || !strings.Contains(frame,T(lang,"shop.tavern.no_stress")) {t.Fatal("forecast missing")}
			if !strings.Contains(frame,T(lang,"shop.tavern.inn_short")) || !strings.Contains(frame,T(lang,"shop.tavern.barn_short")) {t.Fatal("comparison missing")}
			if fingerprint(*m)!=before {t.Fatal("forecast mutated state")}
		}
		if !m.ExecuteTavernRest(m.TavernState.Offers[index]) {t.Fatal("rest failed")}
		if m.Gold!=p.goldAfter {t.Fatal("treasury forecast differs")}
		for _,v:=range p.heroes {
			h:=m.Party[v.index]
			if h.HP!=v.nextHP || h.MP!=v.nextMP || h.Stress!=80 || h.IsDead!=v.dead || h.IsDowned!=v.downed {t.Fatal("hero forecast differs")}
		}
	}
}

func TestTavernForecastManualRestAndUnavailable(t *testing.T) {
	m:=tavernForecastFixture(t)
	m.Lang=LangEN
	m.Gold=0
	if m.planTownTransaction(160,30).ready {t.Fatal("unaffordable rest enabled")}
	m.Gold=2000
	m.TavernState.Cursor=1
	resizeTransaction(m,160,50)
	p:=m.tavernRestForecast(1)
	press(m,"enter")
	if m.Gold!=p.goldAfter || m.TavernState.ActionSummary=="" || !m.TownWalking || m.TownVisit {t.Fatal("manual rest result or existing exit lost")}
	m.TavernState.Offers=nil
	if m.tavernRestForecast(0).valid {t.Fatal("empty offer forecast")}
}
