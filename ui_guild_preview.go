package main

import (
	"fmt"
	"strings"
)

type guildPreview struct {
	valid,eligible,veteran bool
	reason string
	cost,goldAfter,floorEquiv,smithyBonus int
	tier MilitiaTier
}

// Do not generate a recruit for preview: its race, name, gear and
// other random properties are only determined at actual recruitment.
func (m Model) guildRecruitPreview() guildPreview {
	st:=m.GuildState
	if st.Cursor<0 || st.Cursor>=len(st.Offers) {return guildPreview{}}
	o:=st.Offers[st.Cursor]
	if o.SlotIdx<0 || o.SlotIdx>=len(m.Party) || m.Party[o.SlotIdx]==nil {return guildPreview{}}
	h:=m.Party[o.SlotIdx]
	p:=guildPreview{valid:true,veteran:o.IsVeteran,reason:T(m.Lang,"shop.guild.occupied"),floorEquiv:m.Floor,smithyBonus:m.Legacy.SmithyLevel}
	p.eligible=h.IsDead || h.LostInAbyss || (h.IsDowned && !h.IsLeader)
	switch {
	case h.LostInAbyss: p.reason=T(m.Lang,"ui.left_in_abyss_status")
	case h.IsDead: p.reason=T(m.Lang,"ui.dead")
	case h.IsDowned && !h.IsLeader: p.reason=T(m.Lang,"ui.downed")
	}
	if o.IsVeteran {p.cost=o.Cost} else {
		p.tier=militiaTierForInvestment(m.Legacy.TotalInvested)
		p.floorEquiv=min(p.tier.FloorEquiv,max(1,m.Floor-2))
		p.smithyBonus=m.Legacy.SmithyLevel/2
	}
	p.goldAfter=m.Gold-p.cost
	return p
}

func (m Model) withGuildPreview(plan townTransactionPlan,width,height int) townTransactionPlan {
	if !plan.fits || width<2 {return plan}
	add:=func(text string) bool {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		rows:=strings.Split(wrapStyledBlock(text,width),"\n")
		if len(plan.lines)+len(rows)>height {return false}
		for _,row:=range rows {if terminalCellWidth(row)>width {return false}}
		plan.lines=append(plan.lines,rows...)
		return true
	}
	p:=m.guildRecruitPreview()
	if p.valid {
		if plan.ready {add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,p.goldAfter))}
		if !p.veteran {add(T(m.Lang,"shop.guild.tier",T(m.Lang,p.tier.TitleKey)))}
		add(T(m.Lang,"shop.guild.floor_equiv",p.floorEquiv,p.smithyBonus))
		add(T(m.Lang,"shop.guild.random_recruit"))
	}
	// Quest payout is currently performed by the automatic guild step.
	// Never present it as a manual claim button or spendable gold.
	q:=m.CurrentQuest
	if q.TitleKey!="" {
		add(T(m.Lang,"shop.guild.contract",T(m.Lang,q.TitleKey),q.Current,q.TargetCount,q.RewardGold))
		if q.Completed {add(T(m.Lang,"shop.guild.reward_auto"))}
	}
	if m.GuildState.ActionSummary!="" {add(T(m.Lang,"shop.guild.last",m.GuildState.ActionSummary))}
	return plan
}
