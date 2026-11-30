package main

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) handleMarketKey(key string) (tea.Cmd, bool) {
	st := &m.MarketState
	switch key {
	case "tab":
		if st.Section == MarketSectionLoot {
			st.Section = MarketSectionShop
		} else {
			st.Section = MarketSectionLoot
		}
		return nil, true
	case "up", "k":
		if st.Section == MarketSectionLoot {
			maxIdx := len(m.Bag)
			if maxIdx > 0 {
				st.LootIdx = (st.LootIdx + maxIdx + 1) % (maxIdx + 1)
			}
			st.AdjustLootScroll(len(m.Bag))
		} else if len(st.Offers) > 0 {
			st.ShopIdx = (st.ShopIdx + len(st.Offers) - 1) % len(st.Offers)
		}
		return nil, true
	case "down", "j":
		if st.Section == MarketSectionLoot {
			maxIdx := len(m.Bag)
			if maxIdx > 0 {
				st.LootIdx = (st.LootIdx + 1) % (maxIdx + 1)
			}
			st.AdjustLootScroll(len(m.Bag))
		} else if len(st.Offers) > 0 {
			st.ShopIdx = (st.ShopIdx + 1) % len(st.Offers)
		}
		return nil, true
	case "pgup":
		if st.Section == MarketSectionLoot {
			st.LootIdx = max(0, st.LootIdx-5)
			st.AdjustLootScroll(len(m.Bag))
		} else if len(st.Offers) > 0 {
			st.ShopIdx = max(0, st.ShopIdx-5)
		}
		return nil, true
	case "pgdown":
		if st.Section == MarketSectionLoot {
			st.LootIdx = min(len(m.Bag), st.LootIdx+5)
			st.AdjustLootScroll(len(m.Bag))
		} else if len(st.Offers) > 0 {
			st.ShopIdx = min(len(st.Offers)-1, st.ShopIdx+5)
		}
		return nil, true
	case "enter":
		if st.Section == MarketSectionLoot {
			if st.LootIdx == len(m.Bag) {
				credit:=m.ExecuteMarketSellAll()
				st.ActionSummary=T(m.Lang,"shop.market.result_bulk",credit)
				st.LootIdx = 0
				st.LootScrollOffset = 0
			} else if len(m.Bag) > 0 && st.LootIdx < len(m.Bag) {
				item:=m.Bag[st.LootIdx]
				if m.ExecuteMarketSellLoot(st.LootIdx) {
					st.ActionSummary=T(m.Lang,"town.sum.market_sold",item.DisplayName(m.Lang),item.Value*2)
				}
				if st.LootIdx >= len(m.Bag) && st.LootIdx > 0 {
					st.LootIdx = len(m.Bag) - 1
				}
				st.AdjustLootScroll(len(m.Bag))
			}
		} else if len(st.Offers) > 0 && st.ShopIdx < len(st.Offers) {
			offer:=st.Offers[st.ShopIdx]
			goldBefore:=m.Gold
			if m.ExecuteMarketBuy(offer) {
				st.ActionSummary=T(m.Lang,"shop.market.result_buy",offer.Item.DisplayName(m.Lang),m.Gold-goldBefore)
				st.Offers = m.GenerateMarketOffers()
				if st.ShopIdx >= len(st.Offers) && len(st.Offers) > 0 {
					st.ShopIdx = len(st.Offers) - 1
				}
			}
		}
		return nil, true
	case " ":
		credit:=m.ExecuteMarketSellAll()
		st.ActionSummary=T(m.Lang,"shop.market.result_bulk",credit)
		st.LootIdx = 0
		st.LootScrollOffset = 0
		return nil, true
	case "esc":
		m.TownPhase = TownPhaseMagistrate
		m.initMagistrateScreen()
		return nil, true
	}
	return nil, false
}

func (m *Model) handleMagistrateKey(key string) (tea.Cmd, bool) {
	st := &m.MagistrateState
	switch key {
	case "up", "k":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + len(st.Offers) - 1) % len(st.Offers)
		}
		return nil, true
	case "down", "j":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + 1) % len(st.Offers)
		}
		return nil, true
	case "enter":
		if len(st.Offers) > 0 && st.Cursor < len(st.Offers) {
			offer := st.Offers[st.Cursor]
			goldBefore := m.Gold
			if m.ExecuteMagistrateInvest(offer) {
				name := T(m.Lang,offer.NameKey)
				if offer.Target == MagistrateTreasuryGrant {name=T(m.Lang,"shop.magistrate.grant_name")}
				st.ActionSummary=T(m.Lang,"shop.magistrate.result",name,goldBefore-m.Gold)
				st.Offers = m.GenerateMagistrateOffers()
			}
		}
		return nil, true
	case "esc":
		m.TownPhase = TownPhaseChurch
		m.initChurchScreen()
		return nil, true
	}
	return nil, false
}

func (m *Model) handleChurchKey(key string) (tea.Cmd, bool) {
	st := &m.ChurchState
	switch key {
	case "up", "k":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + len(st.Offers) - 1) % len(st.Offers)
		}
		return nil, true
	case "down", "j":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + 1) % len(st.Offers)
		}
		return nil, true
	case "enter":
		if len(st.Offers) > 0 && st.Cursor < len(st.Offers) {
			offer:=st.Offers[st.Cursor]
			goldBefore:=m.Gold
			if m.ExecuteChurchAction(offer) {
				h:=m.Party[offer.HeroIdx]
				key:="shop.church.cleanse"
				if offer.Type==ChurchActionStabilize {key="shop.church.stabilize"}
				st.ActionSummary=T(m.Lang,"shop.church.result",T(m.Lang,key),h.DisplayName(m.Lang),goldBefore-m.Gold,h.Stress)
				st.Offers = m.GenerateChurchOffers()
				if st.Cursor >= len(st.Offers) && len(st.Offers) > 0 {
					st.Cursor = len(st.Offers) - 1
				}
			}
		}
		return nil, true
	case "esc":
		m.TownPhase = TownPhaseTavern
		m.initTavernScreen()
		return nil, true
	}
	return nil, false
}

func (m *Model) handleTavernKey(key string) (tea.Cmd, bool) {
	st := &m.TavernState
	switch key {
	case "up", "k":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + len(st.Offers) - 1) % len(st.Offers)
		}
		return nil, true
	case "down", "j":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + 1) % len(st.Offers)
		}
		return nil, true
	case "enter":
		if len(st.Offers) > 0 && st.Cursor < len(st.Offers) {
			offer:=st.Offers[st.Cursor]
			goldBefore:=m.Gold
			if m.ExecuteTavernRest(offer) {
				key:="shop.tavern.barn_short"
				if offer.IsLuxury {key="shop.tavern.inn_short"}
				st.ActionSummary=T(m.Lang,"shop.tavern.result",T(m.Lang,key),goldBefore-m.Gold)
				m.TownPhase = TownPhaseGuild
				m.initGuildScreen()
				return nil, true
			}
		}
		return nil, true
	case "esc":
		m.TownPhase = TownPhaseGuild
		m.initGuildScreen()
		return nil, true
	}
	return nil, false
}

func (m *Model) handleGuildKey(key string) (tea.Cmd, bool) {
	st := &m.GuildState
	switch key {
	case "up", "k":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + len(st.Offers) - 1) % len(st.Offers)
		}
		return nil, true
	case "down", "j":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + 1) % len(st.Offers)
		}
		return nil, true
	case "enter":
		if len(st.Offers) > 0 && st.Cursor < len(st.Offers) {
			offer:=st.Offers[st.Cursor]
			goldBefore:=m.Gold
			if m.ExecuteGuildRecruit(offer) {
				h:=m.Party[offer.SlotIdx]
				st.ActionSummary=T(m.Lang,"shop.guild.result",h.DisplayName(m.Lang),h.Level,goldBefore-m.Gold)
				st.Offers = m.GenerateGuildOffers()
				if st.Cursor >= len(st.Offers) && len(st.Offers) > 0 {
					st.Cursor = len(st.Offers) - 1
				}
			}
		}
		return nil, true
	case "esc":
		m.TownPhase = TownPhaseSmithy
		m.initSmithyScreen()
		return nil, true
	}
	return nil, false
}

func (m *Model) handleSmithyKey(key string) (tea.Cmd, bool) {
	st := &m.SmithyState
	switch key {
	case "up", "k":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + len(st.Offers) - 1) % len(st.Offers)
		}
		return nil, true
	case "down", "j":
		if len(st.Offers) > 0 {
			st.Cursor = (st.Cursor + 1) % len(st.Offers)
		}
		return nil, true
	case "enter":
		if len(st.Offers) > 0 && st.Cursor < len(st.Offers) {
			if m.ExecuteSmithyUpgrade(st.Offers[st.Cursor]) {
				st.Offers = m.GenerateSmithyOffers()
				if st.Cursor >= len(st.Offers) && len(st.Offers) > 0 {
					st.Cursor = len(st.Offers) - 1
				}
			}
		}
		return nil, true
	case "left", "h":
		m.cycleEnchantKind(-1)
		return nil, true
	case "right", "l":
		m.cycleEnchantKind(1)
		return nil, true
	case "esc":
		m.TownPhase = TownPhaseTannery
		m.initTanneryScreen()
		return nil, true
	}
	return nil, false
}

func (m *Model) handleTanneryKey(key string) (tea.Cmd, bool) {
	st := &m.TanneryState
	hasBag := m.BagLevel < len(bagUpgrades)-1
	totalRows := len(st.Offers)
	if hasBag {
		totalRows++
	}

	switch key {
	case "up", "k":
		if totalRows > 0 {
			st.Cursor = (st.Cursor + totalRows - 1) % totalRows
		}
		return nil, true
	case "down", "j":
		if totalRows > 0 {
			st.Cursor = (st.Cursor + 1) % totalRows
		}
		return nil, true
	case "enter":
		if hasBag && st.Cursor == 0 {
			if m.ExecuteBagUpgrade() {
				st.Offers = m.GenerateTanneryOffers()
			}
			return nil, true
		}
		offerIdx := st.Cursor
		if hasBag {
			offerIdx--
		}
		if offerIdx >= 0 && offerIdx < len(st.Offers) {
			if m.ExecuteTanneryUpgrade(st.Offers[offerIdx]) {
				st.Offers = m.GenerateTanneryOffers()
				if st.Cursor >= len(st.Offers)+1 && len(st.Offers) > 0 {
					st.Cursor = len(st.Offers)
				}
			}
		}
		return nil, true
	case "esc":
		m.TownPhase = TownPhaseAlchemist
		m.initAlchemistScreen()
		return nil, true
	}
	return nil, false
}

func (m *Model) handleAlchemistKey(key string) (tea.Cmd, bool) {
	st := &m.AlchemistState
	switch key {
	case "up", "k":
		if len(st.Offers) > 0 {
			st.RequiresSelection = false
			st.Cursor = (st.Cursor + len(st.Offers) - 1) % len(st.Offers)
		}
		return nil, true
	case "down", "j":
		if len(st.Offers) > 0 {
			st.RequiresSelection = false
			st.Cursor = (st.Cursor + 1) % len(st.Offers)
		}
		return nil, true
	case "enter":
		if st.RequiresSelection {
			return nil, true
		}
		if st.Cursor >= 0 && st.Cursor < len(st.Offers) {
			if m.ExecuteAlchemistOffer(st.Offers[st.Cursor]) {
				st.Offers = m.GenerateAlchemistOffers()
				st.RequiresSelection = true
				if st.Cursor >= len(st.Offers) && len(st.Offers) > 0 {
					st.Cursor = len(st.Offers) - 1
				}
			}
		}
		return nil, true
	case "esc":
		m.TownPhase = TownPhaseDepart
		m.stepTown()
		return nil, true
	}
	return nil, false
}