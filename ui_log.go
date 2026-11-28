package main

func renderLogEntry(e logEntry) string {
	return renderLogEntryWithTheme(e, &classicStyles)
}

func renderLogEntryWithTheme(e logEntry, styles *ThemeStyles) string {
	return renderLogText(e.Tone, e.text(), styles)
}

// Shorten the plain event first so ANSI sequences never count as text columns.
func renderShortLogEntry(e logEntry, width int, styles *ThemeStyles) string {
	return renderLogText(e.Tone, shortenItemName(e.text(), width), styles)
}

func renderLogText(tone logTone, text string, styles *ThemeStyles) string {
	switch tone {
	case logParty:
		return styles.Party.Render(text)
	case logDanger:
		return styles.Danger.Render(text)
	case logHeal:
		return styles.Heal.Render(text)
	case logAccent:
		return styles.Accent.Render(text)
	case logGold:
		return styles.Gold.Render(text)
	case logQuest:
		return styles.Quest.Render(text)
	case logSubtle:
		return styles.Subtle.Render(text)
	case logTownArt:
		return styles.TownArt.Render(text)
	case logAltar:
		return styles.Altar.Render(text)
	case logFount:
		return styles.Fount.Render(text)
	case logTrappedChest:
		return styles.TrappedChest.Render(text)
	case logBarrel:
		return styles.Barrel.Render(text)
	case logPotion:
		return styles.Potion.Render(text)
	case logRelicTile:
		return styles.RelicTile.Render(text)
	case logEventTile:
		return styles.EventTile.Render(text)
	case logStress:
		return styles.Stress.Render(text)
	case logTitle:
		return styles.Title.Render(text)
	case logFire:
		return styles.Fire.Render(text)
	default:
		return text
	}
}
