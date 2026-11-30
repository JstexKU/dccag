package main

import (
	"fmt"
	"strings"
	"testing"
)

func alchemistForecastFixture(t *testing.T) *Model {
	t.Helper()
	m:=transactionFixture(t,TownPhaseAlchemist)
	m.Gold=10000
	h:=m.Party[0]
	h.IsDead,h.IsDowned=false,false
	h.Mutations=HeroMutations{}
	h.Potions=nil
	h.ExpElixirPct=0
	return m
}

func TestAlchemistForecastMatchesActualOffer(t *testing.T) {
	var offers []AlchemistOffer
	for _,kind:=range []MutationType{MutChimera,MutFury,MutTitan,MutAether,MutBastion} {
		offers=append(offers,AlchemistOffer{Type:AlchemistActionMutation,MutType:kind,Cost:200,ItemTitle:"Mutation"})
	}
	for _,kind:=range []PotionType{PotionHP,PotionMP,PotionStress} {
		offers=append(offers,AlchemistOffer{Type:AlchemistActionPotion,PotType:kind,Cost:35,ItemTitle:"Potion"})
	}
	offers=append(offers,AlchemistOffer{Type:AlchemistActionElixir,ExpPct:80,Cost:120,ItemTitle:"Elixir"})
	for _,o:=range offers {
		m:=alchemistForecastFixture(t)
		h:=m.Party[0]
		m.AlchemistState.Offers=[]AlchemistOffer{o}
		m.AlchemistState.Cursor=0
		p:=m.alchemistOfferForecast(o)
		if !p.valid || !p.eligible {t.Fatal("invalid forecast")}
		before:=fingerprint(*m)
		for _,lang:=range SupportedLanguages {
			m.Lang=lang
			plan:=m.planTownTransaction(160,30)
			frame:=stripANSI(strings.Join(plan.lines,"\n"))
			if !plan.ready || !strings.Contains(frame,fmt.Sprintf("%dG → %dG",m.Gold,p.goldAfter)) {t.Fatal("forecast missing")}
			if fingerprint(*m)!=before || marketStats(h)!=p.before || len(h.Potions)!=p.slots || h.Mutations.Total()!=p.mutations {t.Fatal("forecast mutated state")}
		}
		if !m.ExecuteAlchemistOffer(o) {t.Fatal("purchase failed")}
		if m.Gold!=p.goldAfter || marketStats(h)!=p.after || h.HP!=p.nextHP || h.MP!=p.nextMP || h.ExpElixirPct!=p.expAfter {t.Fatal("forecast differs from execution")}
		if o.Type==AlchemistActionMutation && h.Mutations.Total()!=p.mutations+1 {t.Fatal("mutation count differs")}
		if o.Type==AlchemistActionPotion && (len(h.Potions)!=p.slots+1 || *h.Potions[len(h.Potions)-1]!=p.potion) {t.Fatal("potion purchase differs")}
	}
}

func TestAlchemistForecastLimitsAndEmpty(t *testing.T) {
	m:=alchemistForecastFixture(t)
	m.Lang=LangEN
	h:=m.Party[0]
	h.Mutations.ChimeraCount=maxHeroMutations(h.Level)
	h.ExpElixirPct=25
	for len(h.Potions)<m.MaxPotionSlots() {p:=createPotion(PotionHP,SizeSmall,m.Floor);h.Potions=append(h.Potions,&p)}
	for _,o:=range []AlchemistOffer{{Type:AlchemistActionMutation,MutType:MutChimera},{Type:AlchemistActionPotion,PotType:PotionHP},{Type:AlchemistActionElixir,ExpPct:80}} {
		p:=m.alchemistOfferForecast(o)
		if !p.valid || p.eligible {t.Fatal("limit not reflected")}
	}
	m.AlchemistState.Offers=nil
	plan:=m.planTownTransaction(160,30)
	if plan.ready || !strings.Contains(stripANSI(strings.Join(plan.lines,"\n")),T(m.Lang,"shop.alchemist.no_offers")) {t.Fatal("empty state missing")}
}

func TestAlchemistRequiresSelectionAfterPurchase(t *testing.T) {
	for _, key := range []string{"up", "down", "k", "j"} {
		t.Run(key, func(t *testing.T) {
			m := alchemistForecastFixture(t)
			st := &m.AlchemistState
			st.Offers = []AlchemistOffer{{Type: AlchemistActionElixir, ExpPct: 25, Cost: 120, ItemTitle: "Elixir"}}
			st.Cursor = 0
			m.handleAlchemistKey("enter")
			if m.Gold != 9880 || !st.RequiresSelection {
				t.Fatal("first purchase did not lock refreshed offers")
			}
			before := fingerprint(*m)
			for i := 0; i < 10; i++ {
				m.handleAlchemistKey("enter")
			}
			if fingerprint(*m) != before || m.Gold != 9880 {
				t.Fatal("repeat Enter changed economy")
			}
			if len(st.Offers) == 0 {
				t.Fatal("expected refreshed offers")
			}
			for _, lang := range SupportedLanguages {
				m.Lang = lang
				if m.planTownTransaction(160, 30).ready {
					t.Fatal("locked choice advertised confirmation")
				}
			}
			m.handleAlchemistKey(key)
			if st.RequiresSelection || !m.planTownTransaction(160, 30).ready {
				t.Fatal("explicit selection did not unlock")
			}
			cost := st.Offers[st.Cursor].Cost
			m.handleAlchemistKey("enter")
			if m.Gold != 9880-cost || !st.RequiresSelection {
				t.Fatal("explicitly selected purchase failed")
			}
		})
	}
}

func TestAlchemistStalePotionCapacity(t *testing.T) {
	for _, kind := range []PotionType{PotionHP, PotionMP, PotionStress} {
		m := alchemistForecastFixture(t)
		h := m.Party[0]
		capacity := m.MaxPotionSlots()
		if capacity < 1 { t.Fatal("fixture must have a potion slot") }
		o := AlchemistOffer{Type: AlchemistActionPotion, PotType: kind, Cost: 35, ItemTitle: "Potion"}
		m.AlchemistState.Offers = []AlchemistOffer{o}
		m.AlchemistState.Cursor = 0
		for len(h.Potions) < capacity-1 {
			p := createPotion(PotionHP, SizeSmall, m.Floor)
			h.Potions = append(h.Potions, &p)
		}
		if !m.planTownTransaction(160,30).ready || !m.ExecuteAlchemistOffer(o) {
			t.Fatal("last free slot must be purchasable")
		}
		if len(h.Potions) != capacity || m.Gold != 9965 { t.Fatal("last purchase mismatch") }
		for _, extra := range []bool{false,true} {
			if extra {
				p := createPotion(PotionHP, SizeSmall, m.Floor)
				h.Potions = append(h.Potions, &p)
			}
			before := fingerprint(*m)
			count := len(h.Potions)
			for _, lang := range SupportedLanguages {
				m.Lang = lang
				if m.planTownTransaction(160,30).ready || m.alchemistOfferForecast(o).eligible {
					t.Fatal("stale offer must be unavailable")
				}
				m.handleAlchemistKey("enter")
				if m.ExecuteAlchemistOffer(o) {
					t.Fatal("execution accepted full or overfull belt")
				}
				if m.Gold != 9965 || len(h.Potions) != count || fingerprint(*m) != before {
					t.Fatal("rejected purchase mutated state")
				}
			}
		}
	}
}

func TestAlchemistOfferLiveLocalization(t *testing.T) {
	m := alchemistForecastFixture(t)
	m.Lang = LangRU
	m.AlchemistState.Offers = m.GenerateAlchemistOffers()
	st := &m.AlchemistState
	if len(st.Offers) == 0 { t.Fatal("missing offers") }
	original := append([]AlchemistOffer(nil), st.Offers...)
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for i, o := range original {
			st.Cursor = i
			var want string
			switch o.Type {
			case AlchemistActionMutation:
				want = T(lang, "mut."+string(o.MutType)+".name")
			case AlchemistActionPotion:
				p := createPotion(o.PotType, SizeSmall, m.Floor)
				want = fmt.Sprintf("%s %s", p.Symbol, getPotionName(p, lang))
			case AlchemistActionElixir:
				want = T(lang, "elixir.exp.title", o.ExpPct)
			}
			choice := m.townTransactionChoice()
			if choice.action != want || choice.cost != o.Cost {
				t.Fatal("choice did not localize existing offer")
			}
			_ = m.renderTownTransactionPanel(160, 30)
			if st.Cursor != i || len(st.Offers) != len(original) || st.Offers[i] != o {
				t.Fatal("localization changed offer or selection")
			}
		}
	}
	seedRNG(20261130)
	wantNext := rng.Int63()
	seedRNG(20261130)
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		_ = m.renderTownTransactionPanel(160, 30)
		_ = m.renderAlchemistScreen(*st, 160, 30)
	}
	if rng.Int63() != wantNext { t.Fatal("localization consumed RNG") }
	if m.Gold != 10000 { t.Fatal("localization changed gold") }
}
