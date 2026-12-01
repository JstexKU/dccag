package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// Historical schema fixture authored from the v3.5.0 SaveData definition;
// not a claim that the old executable generated these exact bytes.
func TestUX015HistoricalProfileAndRestart(t *testing.T) {
	raw,err:=os.ReadFile(filepath.Join("testdata","profile-v350-schema.json"))
	if err!=nil {t.Fatal(err)}
	path:=useTempSave(t)
	writeTestFile(t,path,string(raw))
	sd,ok:=loadSave()
	if !ok || sd.Lang!=LangEN || sd.Legacy.TreasuryGold!=123 || sd.Legacy.SmithyLevel!=2 || sd.Tactics.RetreatHPPct!=50 || sd.Hero==nil || sd.Hero.Name!="Arin" {
		t.Fatalf("historical profile lost fields: %+v",sd)
	}
	original,err:=os.ReadFile(path)
	if err!=nil || string(original)!=string(raw) {t.Fatal("loading modified the original profile")}
	for _,gold:=range []int{0,1234} {
		m:=initialModelWithRNG(newSessionRNG(42),sd.Legacy,sd.Hero,sd.Companions...)
		m.Lang,m.Tactics=sd.Lang,sd.Tactics
		m.ManualMode=true
		m.Gold,m.Floor,m.MaxFloor=gold,4,8
		m.Bag=[]EquipItem{{Slot:SlotWeapon,Value:99}}
		m.Stats.TotalSteps=100
		m.Party[0].Level=7
		want:=legacyAfterRun(m)
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			if !strings.Contains(stripANSI(m.renderNextExpedition()),T(lang,"stats.next.gold",want.TreasuryGold,50+want.TreasuryGold,want.TotalInvested)) {
				t.Fatal("next expedition preview differs from existing formula")
			}
		}
		m.Lang=sd.Lang
		fresh:=resetExpedition(m)
		if fresh.Gold!=50+want.TreasuryGold || fresh.Floor!=1 || fresh.MaxFloor!=1 ||
			len(fresh.Bag)!=0 || fresh.Stats.TotalSteps!=0 || fresh.Party[0].Level!=1 ||
			fresh.Lang!=sd.Lang || fresh.Tactics!=sd.Tactics || !fresh.ManualMode ||
			!equalTownLegacy(fresh.Legacy,want) || fresh.Blueprint==nil || *fresh.Blueprint!=*sd.Hero {
			t.Fatal("reset differs from documented retained/reset contract")
		}
		loaded,ok:=loadSave()
		if !ok || !equalTownLegacy(loaded.Legacy,want) || loaded.Tactics!=sd.Tactics || loaded.Hero==nil || *loaded.Hero!=*sd.Hero {
			t.Fatal("restart did not persist the next profile")
		}
		if gold==0 {
			backup,err:=os.ReadFile(path+".bak")
			if err!=nil || string(backup)!=string(raw) {t.Fatal("original historical bytes were not backed up")}
		}
	}
}

func TestUX015ArmoryAndMarketComparison(t *testing.T) {
	for _,filled:=range []bool{false,true} {
		for _,replace:=range []bool{false,true} {
			m:=marketPreviewFixture(t,filled,replace)
			if filled {m.Bag=append(m.Bag,EquipItem{Slot:SlotHead,Value:5})}
			h:=m.Party[0]
			offer:=m.MarketState.Offers[0]
			before:=fingerprint(*m)
			old:=h.GetItemInSlot(offer.Slot)
			prior,next:=gearComparison(h,offer.Slot,offer.Item)
			p:=m.marketTradePreview()
			if !p.valid || p.before!=prior || p.after!=next || p.overflow!=(filled&&replace) {
				t.Fatal("market and shared comparison disagree")
			}
			if h.GetItemInSlot(offer.Slot)!=old || fingerprint(*m)!=before {t.Fatal("preview mutated live hero")}
			if !m.ExecuteMarketBuy(offer) || marketStats(h)!=next || m.Gold!=p.goldAfter || len(m.Bag)!=p.bagAfter {
				t.Fatal("forecast differs from actual purchase")
			}
		}
	}
	m:=benchmarkViewModel(t,"dungeon",120,40)
	m.State=StateArmory
	for _,count:=range []int{0,m.currentBagCapacity(),m.currentBagCapacity()+3} {
		m.Bag=make([]EquipItem,count)
		for i:=range m.Bag {
			m.Bag[i]=EquipItem{Slot:SlotWeapon,BaseNameKey:"item.sword",Material:MetalMaterials[0],BaseStat:7+i,BonusHP:2}
		}
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			before:=fingerprint(m)
			for _,size:=range [][2]int{{120,40},{40,24},{80,24}} {
				next,_:=m.Update(tea.WindowSizeMsg{Width:size[0],Height:size[1]})
				m=next.(Model)
				m.StatsScroll=m.secondaryMaxScroll()
				body:=stripANSI(m.armoryBody())
				if !strings.Contains(body,fmt.Sprintf("%s: %d/%d",T(lang,"ui.bag"),count,m.currentBagCapacity())) {
					t.Fatal("inventory capacity lost")
				}
				if count>0 && !strings.Contains(body,T(lang,"armory.bag.item_delta")) {
					t.Fatal("read-only comparison missing")
				}
				view:=m.View()
				if !strings.Contains(stripANSI(view),"[E/Esc]") || fingerprint(m)!=before || len(m.Bag)!=count {
					t.Fatal("resize lost controls or mutated expedition")
				}
			}
		}
	}
}
