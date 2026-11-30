package main

import (
	"fmt"
	"strings"
	"testing"
)

func churchPreviewFixture(t *testing.T,kind ChurchActionType,leader bool) *Model {
	t.Helper()
	m:=transactionFixture(t,TownPhaseChurch)
	h:=m.Party[0]
	h.IsLeader=leader
	h.IsDead=false
	h.IsDowned=kind==ChurchActionStabilize
	h.HP,h.MaxHP=3,101
	h.MP,h.MaxMP=1,21
	h.Stress=80
	h.Affliction=AfflictionVirtuous
	m.ChurchState.Offers=m.GenerateChurchOffers()
	for i,o:=range m.ChurchState.Offers {
		if o.HeroIdx==0 && o.Type==kind {m.ChurchState.Cursor=i;return m}
	}
	t.Fatal("fixture offer missing")
	return m
}

func TestChurchPreviewMatchesActualTreatment(t *testing.T) {
	for _,kind:=range []ChurchActionType{ChurchActionStabilize,ChurchActionCleanse} {
		for _,leader:=range []bool{false,true} {
			m:=churchPreviewFixture(t,kind,leader)
			h:=m.Party[0]
			if kind==ChurchActionStabilize && leader {m.Gold=0}
			p:=m.churchTreatmentPreview()
			if !p.valid || p.freeLeader!=(leader&&kind==ChurchActionStabilize) {t.Fatal("invalid treatment preview")}
			before:=fingerprint(*m)
			for _,lang:=range SupportedLanguages {
				m.Lang=lang
				plan:=m.planTownTransaction(160,30)
				frame:=stripANSI(strings.Join(plan.lines,"\n"))
				if !plan.ready || !strings.Contains(frame,fmt.Sprintf("ST %d → %d",p.before.stress,p.after.stress)) {t.Fatal("stress preview missing")}
				if !strings.Contains(frame,fmt.Sprintf("HP %d/%d → %d/%d",p.before.hp,p.maxHP,p.after.hp,p.maxHP)) {t.Fatal("HP preview missing")}
				if p.freeLeader && !strings.Contains(frame,T(lang,"shop.church.free_leader")) {t.Fatal("free leader treatment missing")}
				if fingerprint(*m)!=before || churchState(h)!=p.before {t.Fatal("preview mutated treatment state")}
			}
			o:=m.ChurchState.Offers[m.ChurchState.Cursor]
			if !m.ExecuteChurchAction(o) {t.Fatal("actual treatment failed")}
			if churchState(h)!=p.after || m.Gold!=p.goldAfter {t.Fatal("preview differs from actual treatment")}
		}
	}
}

func TestChurchPreviewUnavailableAndResult(t *testing.T) {
	m:=churchPreviewFixture(t,ChurchActionCleanse,false)
	m.Lang=LangEN
	m.Gold=0
	if m.planTownTransaction(160,30).ready {t.Fatal("unaffordable cleanse enabled")}
	m.Gold=2000
	resizeTransaction(m,160,50)
	p:=m.churchTreatmentPreview()
	press(m,"enter")
	if m.Gold!=p.goldAfter || churchState(m.Party[0])!=p.after || m.ChurchState.ActionSummary=="" {t.Fatal("manual result missing")}
	m.ChurchState.Offers=nil
	plan:=m.planTownTransaction(160,30)
	frame:=stripANSI(strings.Join(plan.lines,"\n"))
	if plan.ready || !strings.Contains(frame,T(m.Lang,"shop.church.no_offers")) || !strings.Contains(frame,m.ChurchState.ActionSummary) {t.Fatal("empty state or last result missing")}
}
