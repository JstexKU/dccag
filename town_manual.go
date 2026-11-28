package main

func (m *Model) initMarketScreen() {
	m.MarketState = MarketServiceState{
		Section:          MarketSectionLoot,
		LootIdx:          0,
		LootScrollOffset: 0,
		ShopIdx:          0,
		Offers:           m.GenerateMarketOffers(),
	}
}

func (m *Model) initMagistrateScreen() {
	m.MagistrateState = MagistrateServiceState{
		Cursor: 0,
		Offers: m.GenerateMagistrateOffers(),
	}
}

func (m *Model) initChurchScreen() {
	m.ChurchState = ChurchServiceState{
		Cursor: 0,
		Offers: m.GenerateChurchOffers(),
	}
}

func (m *Model) initTavernScreen() {
	m.TavernState = TavernServiceState{
		Cursor: 0,
		Offers: m.GenerateTavernOffers(),
	}
}

func (m *Model) initGuildScreen() {
	m.GuildState = GuildServiceState{
		Cursor: 0,
		Offers: m.GenerateGuildOffers(),
	}
}

func (m *Model) initSmithyScreen() {
	// Выбранный вид зачарования сохраняется между заходами в кузницу.
	m.SmithyState = ForgeServiceState{Cursor: 0, EnchantKind: m.SmithyState.EnchantKind}
	m.SmithyState.Offers = m.GenerateSmithyOffers()
}

func (m *Model) initTanneryScreen() {
	m.TanneryState = ForgeServiceState{
		Cursor: 0,
		Offers: m.GenerateTanneryOffers(),
	}
}

func (m *Model) initAlchemistScreen() {
	m.AlchemistState = AlchemistServiceState{
		Cursor: 0,
		Offers: m.GenerateAlchemistOffers(),
	}
}
