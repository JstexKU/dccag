package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestAutoServicePanelUsesRecordedSummary(t *testing.T) {
	r:=lipgloss.DefaultRenderer()
	old:=r.ColorProfile()
	t.Cleanup(func(){r.SetColorProfile(old)})
	for _,phase:=range []TownPhase{TownPhaseSellLoot,TownPhaseMagistrate,TownPhaseChurch,TownPhaseTavern,TownPhaseGuild,TownPhaseSmithy,TownPhaseTannery,TownPhaseAlchemist,TownPhaseDepart} {
		m:=transactionFixture(t,phase)
		m.ManualMode=false
		const report="Recorded result (-48G)"
		switch phase {
		case TownPhaseSellLoot: m.MarketState.ActionSummary=report
		case TownPhaseMagistrate: m.MagistrateState.ActionSummary=report
		case TownPhaseChurch: m.ChurchState.ActionSummary=report
		case TownPhaseTavern: m.TavernState.ActionSummary=report
		case TownPhaseGuild: m.GuildState.ActionSummary=report
		case TownPhaseSmithy: m.SmithyState.ActionSummary=report
		case TownPhaseTannery: m.TanneryState.ActionSummary=report
		case TownPhaseAlchemist: m.AlchemistState.ActionSummary=report
		case TownPhaseDepart: m.GateState.ActionSummary=report
		}
		for _,profile:=range []termenv.Profile{termenv.Ascii,termenv.ANSI,termenv.ANSI256,termenv.TrueColor} {
			r.SetColorProfile(profile)
			for _,theme:=range []ThemeID{ThemeClassic,ThemeDarkFantasy} {
				m.Theme=theme
				for _,lang:=range SupportedLanguages {
					m.Lang=lang
					for _,symbols:=range []SymbolProfile{SymbolUnicode,SymbolASCII} {
						m.Symbols=symbols
						for _,size:=range [][2]int{{40,24},{80,24},{120,40},{160,50},{60,80}} {
							resizeTransaction(m,size[0],size[1])
							before:=fingerprint(*m)
							b:=m.planPlayingFrame(size[0],size[1]).Budget
							frame:=m.renderAutoServicePanel(b.MapColumns-2,b.MapRows-2)
							if lipgloss.Width(frame)!=b.MapColumns-2 || lipgloss.Height(frame)!=b.MapRows-2 {t.Fatal("auto panel exceeds budget")}
							plain:=stripANSI(m.View())
							if !strings.Contains(plain,report) || !strings.Contains(plain,T(lang,"shop.auto_paused")) {t.Fatalf("phase %v size %v: auto report missing",phase,size)}
							if strings.Contains(stripANSI(frame),"[Enter]") {t.Fatal("autopilot advertises manual transaction")}
							if fingerprint(*m)!=before {t.Fatal("auto rendering mutated game")}
							assertThemeSGR(t,"auto service",frame,profile)
						}
					}
				}
			}
		}
	}
}

func TestAutoServiceStatusAndGatePlan(t *testing.T) {
	m:=transactionFixture(t,TownPhaseSellLoot)
	m.Lang=LangEN
	m.ManualMode=false
	m.AutoMode=true
	m.MarketState.ActionSummary=""
	frame:=stripANSI(m.renderAutoServicePanel(38,4))
	if !strings.Contains(frame,T(m.Lang,"shop.auto_waiting")) || !strings.Contains(frame,"Waiting for an autopilot decision.") {t.Fatal("initial visit reported a nonexistent action")}
	m.TownLeaving=true
	frame=stripANSI(m.renderAutoServicePanel(38,4))
	if !strings.Contains(frame,T(m.Lang,"shop.auto_finished")) || !strings.Contains(frame,T(m.Lang,"shop.auto_no_report")) {t.Fatal("completion without summary not shown")}
	m.TownLeaving=false
	m.MarketState.ActionSummary=strings.Repeat("long result ",30)
	frame=stripANSI(m.renderAutoServicePanel(38,4))
	if !strings.Contains(frame,"…") {t.Fatal("long report not marked as truncated")}
	m.TownPhase=TownPhaseDepart
	m.GateState.ActionSummary="Going to train on floor 2."
	frame=stripANSI(m.renderAutoServicePanel(38,4))
	if !strings.Contains(frame,T(m.Lang,"shop.auto_plan")) || strings.Contains(frame,T(m.Lang,"shop.auto_last")) {t.Fatal("gate plan mislabeled as executed")}
	m.ManualMode=true
	if m.autoTownService() {t.Fatal("auto panel leaks into manual mode")}
	m.ManualMode=false
	m.TownWalking=true
	if m.autoTownService() {t.Fatal("auto panel hides town map")}
}
