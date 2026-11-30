package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestTownServiceWindowKeepsCursorVisible(t *testing.T) {
	for count:=0;count<=100;count++ {
		for rows:=0;rows<=15;rows++ {
			for index:=-1;index<=count;index++ {
				start,end:=townServiceWindow(index,count,rows)
				if start<0 || end<start || end>count || end-start>rows {t.Fatal("invalid list window")}
				if rows>0 && index>=0 && index<count && (index<start || index>=end) {t.Fatal("selection outside list")}
			}
		}
	}
}

func TestTownServiceListUsesExistingOffers(t *testing.T) {
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	r.SetColorProfile(termenv.Ascii)
	t.Cleanup(func(){r.SetColorProfile(old)})
	for _,phase:=range []TownPhase{TownPhaseSellLoot,TownPhaseMagistrate,TownPhaseChurch,TownPhaseTavern,TownPhaseGuild,TownPhaseSmithy,TownPhaseTannery,TownPhaseAlchemist,TownPhaseDepart} {
		m:=transactionFixture(t,phase)
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			index,count,_:=m.townServiceSelection()
			before:=fingerprint(*m)
			if index>=0 && index<count && m.townServiceChoiceAt(index)!=m.townTransactionChoice() {t.Fatalf("phase %v selection mismatch",phase)}
			for _,size:=range [][2]int{{38,4},{55,10},{72,6},{100,12}} {
				p:=m.planTownTransaction(size[0],size[1])
				frame:=m.renderTownTransactionPanel(size[0],size[1])
				if lipgloss.Width(frame)!=size[0] || lipgloss.Height(frame)!=size[1] {t.Fatalf("phase %v size %v outside panel",phase,size)}
				for _,line:=range p.lines {
					if !strings.Contains(stripANSI(frame),stripANSI(line)) {t.Fatalf("authoritative choice clipped: %q",line)}
				}
				if p.listWidth>0 {
					if !p.fits || p.listWidth>=size[0] {t.Fatal("unsafe split")}
					if count>0 && index>=0 && index<count && !strings.Contains(stripANSI(frame),fmt.Sprintf("%d/%d",index+1,count)) {t.Fatal("missing list position")}
				}
			}
			after,n,_:=m.townServiceSelection()
			if after!=index || n!=count || fingerprint(*m)!=before {t.Fatal("render mutated selection or expedition")}
		}
	}
}

func TestTownServiceWideListAndCompactFallback(t *testing.T) {
	m:=transactionFixture(t,TownPhaseMagistrate)
	m.Lang=LangEN
	m.Gold=0
	m.MagistrateState.Cursor=len(m.MagistrateState.Offers)-1
	p:=m.planTownTransaction(100,10)
	if p.listWidth==0 || p.ready || !p.fits {t.Fatal("unaffordable selection should retain wide list and details")}
	frame:=stripANSI(m.renderTownTransactionPanel(100,10))
	if !strings.Contains(frame,T(m.Lang,"shop.tx.funds")) || !strings.Contains(frame,fmt.Sprintf("%d/%d",len(m.MagistrateState.Offers),len(m.MagistrateState.Offers))) {t.Fatal("unavailable selection missing")}
	if strings.Contains(frame,"[Enter]") {t.Fatal("unavailable selection advertises purchase")}
	if m.planTownTransaction(38,4).listWidth!=0 {t.Fatal("compact layout must not split")}
	m.MagistrateState.Offers=nil
	frame=stripANSI(m.renderTownTransactionPanel(100,10))
	if !strings.Contains(frame,"0/0") || strings.Contains(frame,"[Enter]") {t.Fatal("empty state missing or confirm enabled")}
}

func TestMarketServiceListFollowsSectionAndSellAll(t *testing.T) {
	m:=transactionFixture(t,TownPhaseSellLoot)
	m.Lang=LangEN
	_,n,title:=m.townServiceSelection()
	if n!=len(m.MarketState.Offers) || title!=T(m.Lang,"shop.tx.purchases") {t.Fatal("purchase list mismatch")}
	m.MarketState.Section=MarketSectionLoot
	m.MarketState.LootIdx=len(m.Bag)
	idx,n,title:=m.townServiceSelection()
	c:=m.townServiceChoiceAt(idx)
	if n!=len(m.Bag)+1 || idx!=n-1 || !c.credit || title!=T(m.Lang,"shop.tx.loot") {t.Fatal("bulk sale list mismatch")}
	lines:=m.renderTownServiceList(38,2)
	if !strings.Contains(stripANSI(lines[1]),fmt.Sprintf("+%dG",c.cost)) {t.Fatal("bulk sale amount clipped")}
}
