package main

import (
	"fmt"
	"strings"
)

type churchHeroState struct {
	hp,mp,stress int
	downed bool
	affliction AfflictionType
}

func churchState(h *Hero) churchHeroState {
	return churchHeroState{h.HP,h.MP,h.Stress,h.IsDowned,h.Affliction}
}

type churchPreview struct {
	valid,freeLeader bool
	cost,goldAfter int
	maxHP,maxMP int
	before,after churchHeroState
}

func (m Model) churchTreatmentPreview() churchPreview {
	st:=m.ChurchState
	if st.Cursor<0 || st.Cursor>=len(st.Offers) {return churchPreview{}}
	o:=st.Offers[st.Cursor]
	if o.HeroIdx<0 || o.HeroIdx>=len(m.Party) || m.Party[o.HeroIdx]==nil {return churchPreview{}}
	h:=m.Party[o.HeroIdx]
	if h.IsDead {return churchPreview{}}
	p:=churchPreview{valid:true,cost:o.Cost,maxHP:h.MaxHP,maxMP:h.MaxMP,before:churchState(h),after:churchState(h)}
	// Mirror ExecuteChurchAction's existing effects exactly, without
	// executing it on a model copy (which would share heroes and logs).
	switch o.Type {
	case ChurchActionStabilize:
		p.after.downed=false
		p.after.hp=h.MaxHP/2
		p.after.mp=h.MaxMP/2
		p.after.stress=70
		if h.IsLeader {p.cost=0;p.freeLeader=true}
	case ChurchActionCleanse:
		p.after.stress=max(0,h.Stress-60)
		p.after.affliction=AfflictionNone
	default:
		return churchPreview{}
	}
	p.goldAfter=m.Gold-p.cost
	return p
}

func (m Model) withChurchPreview(plan townTransactionPlan,width,height int) townTransactionPlan {
	if !plan.fits || width<2 {return plan}
	add:=func(text string) bool {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		rows:=strings.Split(wrapStyledBlock(text,width),"\n")
		if len(plan.lines)+len(rows)>height {return false}
		for _,row:=range rows {if terminalCellWidth(row)>width {return false}}
		plan.lines=append(plan.lines,rows...)
		return true
	}
	p:=m.churchTreatmentPreview()
	if p.valid {
		add(fmt.Sprintf("HP %d/%d → %d/%d | MP %d/%d → %d/%d",p.before.hp,p.maxHP,p.after.hp,p.maxHP,p.before.mp,p.maxMP,p.after.mp,p.maxMP))
		add(fmt.Sprintf("ST %d → %d",p.before.stress,p.after.stress))
		add(T(m.Lang,"shop.church.affliction",T(m.Lang,"affliction."+string(p.before.affliction)),T(m.Lang,"affliction."+string(p.after.affliction))))
		if p.freeLeader {add(T(m.Lang,"shop.church.free_leader"))}
		if p.before.downed && !p.after.downed {add(T(m.Lang,"shop.church.standing"))}
		if plan.ready {add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,p.goldAfter))}
	}
	if m.ChurchState.ActionSummary!="" {add(T(m.Lang,"shop.church.last",m.ChurchState.ActionSummary))}
	return plan
}
