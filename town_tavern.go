package main

// ============================================================
// 4. ТАВЕРНА (TAVERN)
// ============================================================

type TavernOffer struct {
	IsLuxury  bool
	Cost      int
	CanAfford bool
}

type TavernServiceState struct {
	Cursor        int
	Offers        []TavernOffer
	ActionSummary string
	ChosenIdx     int
}

func (m *Model) GenerateTavernOffers() []TavernOffer {
	luxCost := max(40, (25*m.Floor)-(m.Legacy.TavernLevel*10))
	barnCost := max(5, luxCost/4)

	return []TavernOffer{
		{IsLuxury: true, Cost: luxCost, CanAfford: m.Gold >= luxCost},
		{IsLuxury: false, Cost: barnCost, CanAfford: m.Gold >= barnCost},
	}
}

// hayloftMana preserves valid current mana and corrects legacy overflow.
func hayloftMana(current, maximum int) int {
	return min(maximum, max(current, int(float64(maximum)*0.40)))
}

func (m *Model) ExecuteTavernRest(offer TavernOffer) bool {
	if m.Gold < offer.Cost {
		return false
	}
	tavernName := T(m.Lang, m.TownEst.TavernKey)
	m.Gold -= offer.Cost

	if offer.IsLuxury {
		m.recordSpend(spendTavernInn, offer.Cost)
		for _, h := range m.Party {
			if !h.IsDead && !h.IsDowned {
				h.HP = h.MaxHP
				h.MP = h.MaxMP
			}
		}
		m.addEvent(logHeal, "town.log.tavern_rest", tavernName, offer.Cost)
		m.logTownAction("🍻", tavernName, T(m.Lang, "town.log.tavern_hist", offer.Cost))
	} else {
		m.recordSpend(spendTavernBarn, offer.Cost)
		for _, h := range m.Party {
			if !h.IsDead && !h.IsDowned {
				// Сарай даёт отдых, но не отнимает силы у тех, кто уже в порядке.
				h.HP = max(h.HP, max(1, int(float64(h.MaxHP)*0.40)))
				h.MP = hayloftMana(h.MP, h.MaxMP)
			}
		}
		m.addEvent(logDanger, "town.log.tavern_barn")
		m.logTownAction("🏚️", tavernName, T(m.Lang, "town.log.tavern_barn_hist"))
	}
	return true
}
