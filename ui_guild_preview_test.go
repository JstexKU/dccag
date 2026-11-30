package main

import (
	"strings"
	"testing"
)

func TestGuildPreviewMatchesRecruitment(t *testing.T) {
	for _,veteran:=range []bool{false,true} {
		m:=transactionFixture(t,TownPhaseGuild)
		m.Floor=5
		m.Legacy.TotalInvested=12000
		m.Legacy.SmithyLevel=5
		m.GuildState.Offers=[]GuildRecruitOffer{{SlotIdx:1,Class:ClassWarrior,IsVeteran:veteran,Cost:0}}
		if veteran {m.GuildState.Offers[0].Cost=120}
		m.GuildState.Cursor=0
		p:=m.guildRecruitPreview()
		if !p.valid || !p.eligible || p.veteran!=veteran {t.Fatal("invalid recruit preview")}
		if !veteran && (p.cost!=0 || p.floorEquiv!=3 || p.smithyBonus!=2) {t.Fatal("militia cap or smithy bonus incorrect")}
		if veteran && (p.floorEquiv!=5 || p.smithyBonus!=5) {t.Fatal("veteran forecast incorrect")}
		before:=fingerprint(*m)
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			plan:=m.planTownTransaction(160,30)
			if !plan.ready || !strings.Contains(stripANSI(strings.Join(plan.lines,"\n")),T(lang,"shop.guild.random_recruit")) {t.Fatal("recruit preview missing")}
			if fingerprint(*m)!=before {t.Fatal("preview changed expedition")}
		}
		resizeTransaction(m,160,50)
		old:=m.Party[1]
		press(m,"enter")
		if m.Party[1]==old || m.Party[1].Class!=ClassWarrior || m.Gold!=p.goldAfter || m.GuildState.ActionSummary=="" {t.Fatal("actual recruitment differs")}
	}
}

func TestGuildOccupiedSlotAndContract(t *testing.T) {
	m:=transactionFixture(t,TownPhaseGuild)
	m.Lang=LangEN
	m.Party[0].IsDead,m.Party[0].IsDowned,m.Party[0].LostInAbyss=false,false,false
	m.GuildState.Offers=[]GuildRecruitOffer{{SlotIdx:0,Class:ClassWarrior,IsVeteran:true,Cost:120}}
	m.GuildState.Cursor=0
	m.CurrentQuest=AutoQuest{TitleKey:"quest.hunt.title",Current:3,TargetCount:3,RewardGold:150,Completed:true}
	resizeTransaction(m,160,50)
	before:=fingerprint(*m)
	plan:=m.planTownTransaction(160,30)
	frame:=stripANSI(strings.Join(plan.lines,"\n"))
	if plan.ready || !strings.Contains(frame,T(m.Lang,"shop.guild.occupied")) || !strings.Contains(frame,T(m.Lang,"shop.guild.reward_auto")) {t.Fatal("occupied slot or contract status incorrect")}
	press(m,"enter")
	if fingerprint(*m)!=before {t.Fatal("occupied hero replaced")}
	m.GuildState.Offers=nil
	plan=m.planTownTransaction(160,30)
	if plan.ready || !strings.Contains(stripANSI(strings.Join(plan.lines,"\n")),T(m.Lang,"shop.guild.no_offers")) {t.Fatal("empty recruitment incorrect")}
}
