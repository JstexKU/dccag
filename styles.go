package main

// Classic remains the only active palette until all screen renderers are
// migrated. These aliases preserve the existing rendering and architecture
// guard during the incremental migration.
var (
	classicStyles = newThemeStyles(classicPalette())

	partyStyle         = classicStyles.Party
	dangerStyle        = classicStyles.Danger
	healStyle          = classicStyles.Heal
	accentStyle        = classicStyles.Accent
	goldStyle          = classicStyles.Gold
	questStyle         = classicStyles.Quest
	subtleStyle        = classicStyles.Subtle
	townArtStyle       = classicStyles.TownArt
	altarStyle         = classicStyles.Altar
	fountStyle         = classicStyles.Fount
	trappedChestStyle  = classicStyles.TrappedChest
	barrelStyle        = classicStyles.Barrel
	potionStyle        = classicStyles.Potion
	relicTileStyle     = classicStyles.RelicTile
	eventTileStyle     = classicStyles.EventTile
	stressStyle        = classicStyles.Stress
	titleStyle         = classicStyles.Title
	fireStyle          = classicStyles.Fire
	heroCardStyle      = classicStyles.HeroCard
	heroCardActive     = classicStyles.HeroActive
	heroCardDead       = classicStyles.HeroDead
	statsBoxStyle      = classicStyles.StatsBox
	menuBoxStyle       = classicStyles.MenuBox
)
