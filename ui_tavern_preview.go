package main

import (
	"fmt"
	"strings"
)

type tavernHeroForecast struct {
	index int
	hp,mp,maxHP,maxMP int
	nextHP,nextMP int
	dead,downed bool
}

type tavernForecast struct {
	valid bool
	cost,goldAfter,hpDelta,mpDelta int
	heroes []tavernHeroForecast
}

// Preserve the actual existing rest rules, including the hayloft's
// HP-based mana floor. Do not silently cap mana or change game balance.
func (m Model) tavernRestForecast(index int) tavernForecast {
	if index<0 || index>=len(m.TavernState.Offers) {return tavernForecast{}}
	o:=m.TavernState.Offers[index]
	p:=tavernForecast{valid:true,cost:o.Cost,goldAfter:m.Gold-o.Cost}
	for i,h:=range m.Party {
		if h==nil {continue}
		v:=tavernHeroForecast{index:i,hp:h.HP,mp:h.MP,maxHP:h.MaxHP,maxMP:h.MaxMP,nextHP:h.HP,nextMP:h.MP,dead:h.IsDead,downed:h.IsDowned}
		if !h.IsDead && !h.IsDowned {
			if o.IsLuxury {
				v.nextHP,v.nextMP=h.MaxHP,h.MaxMP
			} else {
				floor:=int(float64(h.MaxHP)*0.40)
				v.nextHP=max(h.HP,max(1,floor))
				v.nextMP=hayloftMana(h.MP,h.MaxMP)
			}
		}
		p.hpDelta+=v.nextHP-v.hp
		p.mpDelta+=v.nextMP-v.mp
		p.heroes=append(p.heroes,v)
	}
	return p
}

func (m Model) withTavernPreview(plan townTransactionPlan,width,height int) townTransactionPlan {
	if !plan.fits || width<2 {return plan}
	add:=func(text string) bool {
		text=strings.Join(strings.Fields(stripANSI(text))," ")
		rows:=strings.Split(wrapStyledBlock(text,width),"\n")
		if len(plan.lines)+len(rows)>height {return false}
		for _,row:=range rows {if terminalCellWidth(row)>width {return false}}
		plan.lines=append(plan.lines,rows...)
		return true
	}
	p:=m.tavernRestForecast(m.TavernState.Cursor)
	if !p.valid {return plan}
	// Compare both actual offers, not only the selected option. Deltas
	// are signed because a full rest can reset pre-existing excess MP.
	var comparison []string
	for i,o:=range m.TavernState.Offers {
		v:=m.tavernRestForecast(i)
		key:="shop.tavern.barn_short"
		if o.IsLuxury {key="shop.tavern.inn_short"}
		status:=""
		if m.Gold<o.Cost {status=" !"}
		comparison=append(comparison,fmt.Sprintf("%s: %dG | HP %+d MP %+d%s",T(m.Lang,key),o.Cost,v.hpDelta,v.mpDelta,status))
	}
	add(strings.Join(comparison," | "))
	if plan.ready {add(fmt.Sprintf("%s: %dG → %dG",T(m.Lang,"ui.treasury"),m.Gold,p.goldAfter))}
	add(T(m.Lang,"shop.tavern.no_stress"))
	if !m.TavernState.Offers[m.TavernState.Cursor].IsLuxury {add(T(m.Lang,"shop.tavern.barn_rule"))}
	// Show every hero if space permits; never imply a partial list is
	// complete. Reserve a row for the resize notice before adding rows.
	for i,v:=range p.heroes {
		name:=m.transactionHero(v.index)
		line:=fmt.Sprintf("%s: HP %d→%d/%d | MP %d→%d/%d",name,v.hp,v.nextHP,v.maxHP,v.mp,v.nextMP,v.maxMP)
		if v.dead {line=name+": "+T(m.Lang,"ui.dead")} else if v.downed {line=name+": "+T(m.Lang,"ui.downed")}
		limit:=height
		if i<len(p.heroes)-1 {height--}
		ok:=add(line)
		height=limit
		if !ok {add(T(m.Lang,"shop.tavern.more_heroes",len(p.heroes)-i));break}
	}
	return plan
}
