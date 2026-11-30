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
		if index==1 && (p.heroes[0].nextHP!=40 || p.heroes[0].nextMP!=8) {t.Fatal("hayloft must use MaxMP")}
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

func TestManaRecoveryUsesManaMaximum(t *testing.T) {
	for _, tc := range []struct{ hp, mp, current, power, want int }{
		{101, 21, 10, 30, 21},
		{20, 100, 1, 30, 31},
		{101, 21, 1, 5, 6},
		{101, 21, 0, 30, 21},
	} {
		for _, manual := range []bool{false,true} {
			m := tavernForecastFixture(t)
			m.InTown, m.ManualMode, m.AutoMode = false, manual, !manual
			m.Combat, m.Relic = nil, nil
			h := m.Party[0]
			h.MaxHP, h.MaxMP, h.MP, h.SkillCost = tc.hp, tc.mp, tc.current, tc.mp
			p := createPotion(PotionMP, SizeSmall, m.Floor)
			p.Power = tc.power
			h.Potions = []*Potion{&p}
			if manual { m.drinkPotion(h,h,0) } else { m.checkAndDrinkPotions(h) }
			if h.MP != tc.want || len(h.Potions) != 0 {
				t.Fatalf("manual=%v case=%+v got MP=%d, potions=%d",manual,tc,h.MP,len(h.Potions))
			}
		}
	}
}

func TestHayloftManaBounds(t *testing.T) {
	for _, tc := range []struct{ current, maximum, want int }{
		{1,21,8},{15,21,15},{50,21,21},{1,100,40},{0,0,0},
	} {
		if got := hayloftMana(tc.current,tc.maximum); got != tc.want {
			t.Fatalf("case=%+v got=%d",tc,got)
		}
	}
}
