package main

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func transactionFixture(t *testing.T,phase TownPhase) *Model {
	t.Helper()
	m:=townModel(t)
	m.ManualMode,m.AutoMode=true,false
	m.Gold=2000
	m.Legacy.TanneryLevel=2
	m.Party[0].Stress=80
	m.Party[1].IsDead=true
	m.Bag=[]EquipItem{generateItemForClass(ClassRogue,1)}
	m.enterTown(RetreatNone)
	m.enterBuilding(m.Town.buildingFor(phase))
	if phase==TownPhaseSellLoot {m.MarketState.Section=MarketSectionShop}
	if phase==TownPhaseDepart {m.GateState.Cursor=0}
	return m
}

func resizeTransaction(m *Model,w,h int) {
	next,_:=m.Update(tea.WindowSizeMsg{Width:w,Height:h})
	*m=next.(Model)
}

func TestTownTransactionChoicePinnedAcrossResize(t *testing.T) {
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	for _,phase:=range []TownPhase{TownPhaseSellLoot,TownPhaseMagistrate,TownPhaseChurch,TownPhaseTavern,TownPhaseGuild,TownPhaseSmithy,TownPhaseTannery,TownPhaseAlchemist,TownPhaseDepart} {
		m:=transactionFixture(t,phase)
		for _,profile:=range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
			r.SetColorProfile(profile)
			for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
				m.Theme=theme
				for _,lang:=range SupportedLanguages {
					m.Lang=lang
					for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
						m.Symbols=symbols
						for _,size:=range [][2]int{{120,40},{40,24},{80,24},{60,80},{160,50}} {
							resizeTransaction(m,size[0],size[1])
							b:=m.planPlayingFrame(size[0],size[1]).Budget
							p:=m.planTownTransaction(b.MapColumns-2,b.MapRows-2)
							before:=fingerprint(*m)
							frame:=m.View()
							if lipgloss.Width(frame)>size[0] || lipgloss.Height(frame)>size[1] {t.Fatal("transaction outside frame")}
							plain:=stripANSI(frame)
							for _,line:=range p.lines {
								if !strings.Contains(plain,m.applySymbolProfile(stripANSI(line))) {t.Fatalf("phase=%v size=%v: pinned line invisible: %q",phase,size,line)}
							}
							if m.townTransactionChoice().valid && !p.ready && strings.Contains(strings.Join(p.lines,"\n"),"[Enter]") {t.Fatal("disabled choice advertises confirmation")}
							if fingerprint(*m)!=before {t.Fatal("render modified expedition")}
						}
					}
				}
			}
		}
	}
}

func TestTownHiddenTransactionCannotSpendOrChangeState(t *testing.T) {
	for _,phase:=range []TownPhase{TownPhaseSellLoot,TownPhaseMagistrate,TownPhaseChurch,TownPhaseTavern,TownPhaseGuild,TownPhaseSmithy,TownPhaseTannery,TownPhaseAlchemist,TownPhaseDepart} {
		m:=transactionFixture(t,phase)
		// A one-row plan cannot expose any complete choice. The actual
		// undersized viewport must reject Enter regardless of offer type.
		before:=fingerprint(*m)
		resizeTransaction(m,39,23)
		press(m,"enter")
		if fingerprint(*m)!=before {t.Fatalf("phase %v: hidden transaction changed game",phase)}
		// At the supported minimum, a complete visible choice may be
		// executed; an unavailable/oversized choice must be inert.
		resizeTransaction(m,40,24)
		b:=m.planPlayingFrame(40,24).Budget
		if !m.planTownTransaction(b.MapColumns-2,b.MapRows-2).ready {
			before=fingerprint(*m)
			press(m,"enter")
			if fingerprint(*m)!=before {t.Fatalf("phase %v: blocked transaction changed game",phase)}
		}
	}
}

func TestMarketVisiblePurchaseAfterResize(t *testing.T) {
	m:=transactionFixture(t,TownPhaseSellLoot)
	if len(m.MarketState.Offers)==0 {t.Fatal("need market offers")}
	offer:=m.MarketState.Offers[0]
	m.MarketState.ShopIdx=0
	resizeTransaction(m,120,40)
	resizeTransaction(m,40,24)
	b:=m.planPlayingFrame(40,24).Budget
	p:=m.planTownTransaction(b.MapColumns-2,b.MapRows-2)
	before:=m.Gold
	if p.ready {
		plain:=stripANSI(m.View())
		if !strings.Contains(plain,fmt.Sprintf("-%dG",offer.Cost)) {t.Fatal("purchase price missing at minimum")}
		press(m,"enter")
		if m.Gold>=before {t.Fatal("visible affordable purchase did not execute")}
	} else {
		fp:=fingerprint(*m)
		press(m,"enter")
		if fingerprint(*m)!=fp {t.Fatal("hidden purchase executed")}
		resizeTransaction(m,160,50)
		b=m.planPlayingFrame(160,50).Budget
		if !m.planTownTransaction(b.MapColumns-2,b.MapRows-2).ready {t.Fatal("normal size still blocks purchase")}
		press(m,"enter")
		if m.Gold>=before {t.Fatal("purchase did not resume")}
	}
}

func TestMarketBulkSaleRequiresVisibleChoice(t *testing.T) {
	m:=transactionFixture(t,TownPhaseSellLoot)
	resizeTransaction(m,120,40)
	before:=fingerprint(*m)
	press(m," ")
	if fingerprint(*m)!=before || m.MarketState.Section!=MarketSectionLoot || m.MarketState.LootIdx!=len(m.Bag) {t.Fatal("Space must select bulk sale before committing")}
	gold:=m.Gold
	value:=m.Bag[0].Value*2
	press(m,"enter")
	if len(m.Bag)!=0 || m.Gold!=gold+value {t.Fatal("visible bulk sale did not execute")}
}

func TestTownUnavailableAndEmptyChoicesAreInert(t *testing.T) {
	m:=transactionFixture(t,TownPhaseMagistrate)
	m.Gold=0
	resizeTransaction(m,120,40)
	before:=fingerprint(*m)
	press(m,"enter")
	if fingerprint(*m)!=before {t.Fatal("unaffordable investment changed game")}
	m.MagistrateState.Offers=nil
	before=fingerprint(*m)
	press(m,"enter")
	if fingerprint(*m)!=before {t.Fatal("empty choice changed game")}
	press(m,"esc")
	if m.TownVisit || !m.TownWalking {t.Fatal("Esc must still leave service")}
}

func TestTownManualServiceGlobalKeysVisible(t *testing.T) {
	for _, phase := range []TownPhase{TownPhaseSellLoot,TownPhaseMagistrate,TownPhaseChurch,TownPhaseTavern,TownPhaseGuild,TownPhaseSmithy,TownPhaseTannery,TownPhaseAlchemist,TownPhaseDepart} {
		m := transactionFixture(t,phase)
		for _, lang := range SupportedLanguages {
			m.Lang = lang
			for _, theme := range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
				m.Theme = theme
				for _, symbols := range []SymbolProfile{SymbolUnicode,SymbolASCII} {
					m.Symbols = symbols
					for _, size := range [][2]int{{40,24},{60,30},{80,24},{100,35},{120,40},{160,50},{240,65},{60,80}} {
						resizeTransaction(m,size[0],size[1])
						before := fingerprint(*m)
						frame := strings.Split(stripANSI(m.View()),"\n")
						if len(frame)<2 {t.Fatal("missing controls")}
						footer := strings.Join(frame[len(frame)-2:],"\n")
						for _, key := range []string{"[Esc]","[Q]","[L]","[M]"} {
							if !strings.Contains(footer,key) {t.Fatalf("phase=%v lang=%v size=%v missing %s in %q",phase,lang,size,key,footer)}
						}
						if fingerprint(*m)!=before {t.Fatal("render mutated state")}
					}
				}
			}
		}
	}
}
