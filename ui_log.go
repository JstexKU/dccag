package main

func renderLogEntry(e logEntry) string {
	text := e.text()
	switch e.Tone {
	case logParty:
		return partyStyle.Render(text)
	case logDanger:
		return dangerStyle.Render(text)
	case logHeal:
		return healStyle.Render(text)
	case logAccent:
		return accentStyle.Render(text)
	case logGold:
		return goldStyle.Render(text)
	case logQuest:
		return questStyle.Render(text)
	case logSubtle:
		return subtleStyle.Render(text)
	case logTownArt:
		return townArtStyle.Render(text)
	case logAltar:
		return altarStyle.Render(text)
	case logFount:
		return fountStyle.Render(text)
	case logTrappedChest:
		return trappedChestStyle.Render(text)
	case logBarrel:
		return barrelStyle.Render(text)
	case logPotion:
		return potionStyle.Render(text)
	case logRelicTile:
		return relicTileStyle.Render(text)
	case logEventTile:
		return eventTileStyle.Render(text)
	case logStress:
		return stressStyle.Render(text)
	case logTitle:
		return titleStyle.Render(text)
	case logFire:
		return fireStyle.Render(text)
	default:
		return text
	}
}
