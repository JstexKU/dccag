package main

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

// ============================================================
// Стили Кодекса (единый источник правды)
// ============================================================

// Classic aliases remain available for existing package callers.
var (
	codexHeaderStyle = classicStyles.Title
	codexSecStyle    = classicStyles.Quest
	codexSubStyle    = classicStyles.Gold
	codexMobStyle    = classicStyles.MobName
	codexBossStyle   = classicStyles.Danger
	codexHpStyle     = classicStyles.Heal.Bold(false)
	codexAtkStyle    = classicStyles.TrappedChest.Bold(false)
	codexDefStyle    = classicStyles.Fount.Bold(false)
	codexSpdStyle    = classicStyles.Party.Bold(false)
	codexTierStyle   = classicStyles.EventTile
	codexItemStyle   = classicStyles.ReferenceItem
	codexNoteStyle   = classicStyles.MutedText
	codexValStyle    = classicStyles.StatText
	codexTabActive   = classicStyles.Party.Reverse(true)
	codexTabIdle     = classicStyles.MutedText
)

const (
	codexArrow    = "→"
	codexTabCount = 7
)

// codexTabIDs — идентификаторы вкладок Кодекса; названия лежат в словарях (codex.tab.<id>).
var codexTabIDs = []string{"world", "classes", "bestiary", "affixes", "crafts", "alchemy", "titles"}

func codexTabNames(lang Language) []string {
	names := make([]string, len(codexTabIDs))
	for i, id := range codexTabIDs {
		names[i] = T(lang, "codex.tab."+id)
	}
	return names
}

// ============================================================
// Таб-бар
// ============================================================

func (m Model) renderCodexTabBar(innerW int) string {
	names := codexTabNames(m.Lang)
	active := max(0, min(m.CodexTab, len(names)-1))
	labels := make([]string, len(names))
	for i, name := range names {
		labels[i] = fmt.Sprintf(" %d.%s ", i+1, name)
	}
	if terminalCellWidth(strings.Join(labels, " ")) > innerW {
		// Keep the active tab identifiable even when the complete strip
		// cannot fit. All seven tabs remain reachable by number or Tab.
		label := fmt.Sprintf("[%d/%d] %s", active+1, len(names), names[active])
		return m.themeStyles().Party.Reverse(true).Render(truncatePlain(label, innerW))
	}
	for i, label := range labels {
		style := m.themeStyles().MutedText
		if i == active {
			style = m.themeStyles().Party.Reverse(true)
		}
		labels[i] = style.Render(label)
	}
	return strings.Join(labels, " ")
}

// ============================================================
// Вкладка 1: Мир (биомы + 7 рас)
// ============================================================

func (m Model) renderCodexTabWorld() string {
	var sb strings.Builder

	styles := m.themeStyles()
	biome := getBiome(m.Floor)
	palette := m.dungeonPalette(biome)
	wall := lipgloss.NewStyle().Foreground(lipgloss.Color(palette.wall)).Render(string(m.dungeonWallSymbol()))
	floor := lipgloss.NewStyle().Foreground(lipgloss.Color(palette.floor)).Render(string(m.dungeonFloorSymbol(biome)))
	sb.WriteString(styles.Quest.Render(T(m.Lang, "map.legend.title")) + "\n")
	sb.WriteString(T(m.Lang, "map.legend.terrain", styles.Party.Render("@"), wall, floor,
		styles.Passage.Render("<"), styles.Passage.Render(">")) + "\n")
	material := biomeMaterial(biome.Name)
	sb.WriteString(T(m.Lang, "map.legend.materials", T(m.Lang, "biome."+string(biome.Name)),
		string(m.symbolRune(material.wall, '%')), string(m.symbolRune(material.floor, material.asciiFloor))) + "\n")

	sb.WriteString(T(m.Lang, "map.legend.objects", styles.Gold.Render("$"), styles.RelicTile.Render("*"),
		styles.TrappedChest.Render(string(dungeonTrapGlyph)), styles.Barrel.Render(string(dungeonBarrelGlyph)),
		styles.Fount.Render(string(dungeonFountainGlyph)), styles.Altar.Render("_"),
		styles.Lore.Render(string(dungeonLoreGlyph)), styles.EventTile.Render("?")) + "\n")
	sb.WriteString(T(m.Lang, "map.legend.enemies") + "\n\n")

	// Биомы
	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.1")) + "\n")
	for i := 1; i <= 11; i++ {
		tKey := fmt.Sprintf("codex.biome.%d.title", i)
		dKey := fmt.Sprintf("codex.biome.%d.desc", i)
		sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Gold.Render(T(m.Lang, tKey)), T(m.Lang, dKey)))
	}
	sb.WriteString("\n")

	// Расы (7 рас с врождёнными дарами)
	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.races")) + "\n")
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Gold.Render(T(m.Lang, "race.human.name")), T(m.Lang, "codex.race.human.desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Gold.Render(T(m.Lang, "race.elf.name")), T(m.Lang, "codex.race.elf.desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Gold.Render(T(m.Lang, "race.beastman.name")), T(m.Lang, "codex.race.beastman.desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Gold.Render(T(m.Lang, "race.olongr.name")), T(m.Lang, "codex.race.olongr.desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Gold.Render(T(m.Lang, "race.dwarf.name")), T(m.Lang, "codex.race.dwarf.desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Gold.Render(T(m.Lang, "race.demonkin.name")), T(m.Lang, "codex.race.demonkin.desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Gold.Render(T(m.Lang, "race.dragonkin.name")), T(m.Lang, "codex.race.dragonkin.desc")))

	return sb.String()
}

// ============================================================
// Вкладка 2: Классы (10 классов × 3 умения + прокачка)
// ============================================================

func (m Model) renderCodexTabClasses() string {
	var sb strings.Builder

	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.spells")) + "\n")
	classes := []struct {
		nameKey string
		prefix  string
	}{
		{"class.tank.name", "tank"},
		{"class.paladin.name", "pala"},
		{"class.warrior.name", "warr"},
		{"class.monk.name", "monk"},
		{"class.rogue.name", "rogue"},
		{"class.ranger.name", "rang"},
		{"class.mage.name", "mage"},
		{"class.warlock.name", "lock"},
		{"class.cleric.name", "cleric"},
		{"class.bard.name", "bard"},
	}
	for _, c := range classes {
		sb.WriteString(fmt.Sprintf(" • %s: %s | %s | %s\n",
			m.themeStyles().Gold.Render(T(m.Lang, c.nameKey)),
			T(m.Lang, "codex.spell."+c.prefix+".major"),
			T(m.Lang, "codex.spell."+c.prefix+".med"),
			T(m.Lang, "codex.spell."+c.prefix+".minor")))
	}
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.5")) + "\n")
	sb.WriteString(T(m.Lang, "codex.xp.1") + "\n")
	sb.WriteString(T(m.Lang, "codex.xp.2") + "\n")
	sb.WriteString(T(m.Lang, "codex.xp.3") + "\n")
	sb.WriteString(T(m.Lang, "codex.xp.4") + "\n")
	sb.WriteString(T(m.Lang, "codex.xp.5") + "\n")
	sb.WriteString(T(m.Lang, "codex.xp.6") + "\n")

	return sb.String()
}

// ============================================================
// Вкладка 3: Бестиарий (11 биомов)
// ============================================================

func (m Model) renderCodexTabBestiary() string {
	var sb strings.Builder

	fmtMob := func(name string, hp, atk, def, spd int, extra string) string {
		nameStr := m.themeStyles().MobName.Render(padRight(name, 18))
		statsStr := fmt.Sprintf("%s%s %s%s %s%s %s%s",
			m.themeStyles().Heal.Bold(false).Render("H:"), m.themeStyles().StatText.Render(fmt.Sprintf("%-3d", hp)),
			m.themeStyles().TrappedChest.Bold(false).Render("A:"), m.themeStyles().StatText.Render(fmt.Sprintf("%-3d", atk)),
			m.themeStyles().Fount.Bold(false).Render("D:"), m.themeStyles().StatText.Render(fmt.Sprintf("%-2d", def)),
			m.themeStyles().Party.Bold(false).Render("S:"), m.themeStyles().StatText.Render(fmt.Sprintf("%-2d", spd)))
		if extra != "" {
			statsStr += " " + extra
		}
		width, _ := m.scrollFrameSize(4)
		if width < 60 {
			return fmt.Sprintf(" • %s\n   %s\n", strings.TrimRightFunc(nameStr, unicode.IsSpace), statsStr)
		}
		return fmt.Sprintf(" • %s %s\n", nameStr, statsStr)
	}

	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.2")) + "\n\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.catacombs_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.rat"), 15, 6, 0, 8, ""))
	sb.WriteString(fmtMob(T(m.Lang, "mob.goblin"), 19, 8, 1, 8, ""))
	sb.WriteString(fmtMob(T(m.Lang, "mob.skeleton"), 25, 10, 3, 8, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_block"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.grotto_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.slime"), 30, 11, 1, 9, m.themeStyles().Stress.Render(T(m.Lang, "codex.mob_stress_10"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.drowned"), 38, 13, 2, 9, m.themeStyles().Stress.Render(T(m.Lang, "codex.mob_stress_10"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.lizard"), 34, 14, 3, 9, m.themeStyles().Accent.Render(T(m.Lang, "codex.mob_crits"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.inferno_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.imp"), 40, 15, 2, 10, m.themeStyles().Fire.Render(T(m.Lang, "codex.mob_scorch"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.orc"), 52, 17, 4, 10, m.themeStyles().Fire.Render(T(m.Lang, "codex.mob_rage"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.salamander"), 46, 18, 3, 10, m.themeStyles().Fire.Render(T(m.Lang, "codex.mob_rage"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.crystal_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.gargoyle"), 58, 19, 6, 11, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_block"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.golem"), 68, 20, 7, 11, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_block"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.phantom"), 50, 22, 2, 11, m.themeStyles().Stress.Render(T(m.Lang, "codex.mob_stress_18"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.deadwood_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.sprout_skeleton"), 28, 12, 3, 8, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_block"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.dryad"), 38, 16, 1, 10, m.themeStyles().Stress.Render(T(m.Lang, "codex.mob_poison"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.blight_ent"), 56, 18, 6, 7, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_stun"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.fungal_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.sporling"), 32, 13, 2, 9, m.themeStyles().Stress.Render(T(m.Lang, "codex.mob_poison"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.tentacle"), 42, 15, 3, 8, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_slow"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.toxic_basil"), 48, 19, 4, 10, m.themeStyles().Accent.Render(T(m.Lang, "codex.mob_crits"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.archives_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.tome_book"), 35, 16, 1, 11, m.themeStyles().Fount.Render(T(m.Lang, "codex.mob_mana_drain"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.scroll_mimic"), 44, 18, 4, 10, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_block"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.archive_keeper"), 54, 21, 5, 9, m.themeStyles().Stress.Render(T(m.Lang, "codex.mob_stress_18"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.mines_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.obsidian_beetle"), 45, 17, 8, 8, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_block"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.miner_ghoul"), 48, 20, 3, 10, m.themeStyles().Danger.Render(T(m.Lang, "codex.mob_vamp"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.deep_troll"), 65, 23, 6, 7, m.themeStyles().Fire.Render(T(m.Lang, "codex.mob_rage"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.sanctuary_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.blood_cultist"), 42, 19, 2, 11, m.themeStyles().Stress.Render(T(m.Lang, "codex.mob_stress_18"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.shadow_inquisitor"), 52, 22, 5, 10, m.themeStyles().Accent.Render(T(m.Lang, "codex.mob_crits"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.fallen_crusader"), 68, 24, 7, 9, m.themeStyles().Subtle.Render(T(m.Lang, "codex.mob_block"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.astral_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.astral_weaver"), 46, 20, 3, 10, m.themeStyles().Accent.Render(T(m.Lang, "codex.mob_crits"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.chrono_phantom"), 50, 22, 2, 12, m.themeStyles().Fount.Render(T(m.Lang, "codex.mob_mana_drain"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.essence_devourer"), 60, 25, 4, 9, m.themeStyles().Danger.Render(T(m.Lang, "codex.mob_vamp"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.abyss_header")) + "\n")
	sb.WriteString(fmtMob(T(m.Lang, "mob.void_demon"), 75, 24, 5, 12, m.themeStyles().Stress.Render(T(m.Lang, "codex.mob_stress_18"))))
	sb.WriteString(fmtMob(T(m.Lang, "mob.death_knight"), 85, 26, 7, 12, m.themeStyles().Danger.Render(T(m.Lang, "codex.mob_vamp"))))

	// Боссы
	fmtBoss := func(name string, hp, atk, def, spd int, extra string) string {
		nameStr := m.themeStyles().Danger.Render(padRight(name, 18))
		statsStr := fmt.Sprintf("%s%s %s%s %s%s %s%s",
			m.themeStyles().Heal.Bold(false).Render("H:"), m.themeStyles().StatText.Render(fmt.Sprintf("%-3d", hp)),
			m.themeStyles().TrappedChest.Bold(false).Render("A:"), m.themeStyles().StatText.Render(fmt.Sprintf("%-3d", atk)),
			m.themeStyles().Fount.Bold(false).Render("D:"), m.themeStyles().StatText.Render(fmt.Sprintf("%-2d", def)),
			m.themeStyles().Party.Bold(false).Render("S:"), m.themeStyles().StatText.Render(fmt.Sprintf("%-2d", spd)))
		if extra != "" {
			statsStr += " " + extra
		}
		width, _ := m.scrollFrameSize(4)
		if width < 60 {
			return fmt.Sprintf(" • %s\n   %s\n", strings.TrimRightFunc(nameStr, unicode.IsSpace), statsStr)
		}
		return fmt.Sprintf(" • %s %s\n", nameStr, statsStr)
	}
	sb.WriteString("\n")
	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.bosses_header")) + "\n")
	sb.WriteString(fmtBoss(T(m.Lang, "mob.boss_orc"), 90, 16, 5, 10, ""))
	sb.WriteString(fmtBoss(T(m.Lang, "mob.boss_golem"), 130, 18, 9, 10, ""))
	sb.WriteString(fmtBoss(T(m.Lang, "mob.boss_leviathan"), 115, 20, 7, 10, ""))
	sb.WriteString(fmtBoss(T(m.Lang, "mob.boss_dragon"), 300, 30, 10, 12,
		m.themeStyles().Fire.Render(T(m.Lang, "codex.mob_dragon_breath"))+
			" "+m.themeStyles().Heal.Bold(false).Render(T(m.Lang, "codex.dragon_hp_formula"))))
	sb.WriteString("\n")

	sb.WriteString(m.themeStyles().MutedText.Render(T(m.Lang, "codex.bestiary_note")) + "\n")

	return sb.String()
}

// ============================================================
// Вкладка 4: Аффиксы
// ============================================================

func (m Model) renderCodexTabAffixes() string {
	var sb strings.Builder

	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.3")) + "\n")
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Fire.Render(T(m.Lang, "codex.affix.1.title")), m.themeStyles().MutedText.Render(T(m.Lang, "codex.affix.1.desc"))))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Stress.Render(T(m.Lang, "codex.affix.2.title")), m.themeStyles().MutedText.Render(T(m.Lang, "codex.affix.2.desc"))))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Fount.Render(T(m.Lang, "codex.affix.3.title")), m.themeStyles().MutedText.Render(T(m.Lang, "codex.affix.3.desc"))))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Subtle.Render(T(m.Lang, "codex.affix.4.title")), m.themeStyles().MutedText.Render(T(m.Lang, "codex.affix.4.desc"))))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Danger.Render(T(m.Lang, "codex.affix.5.title")), m.themeStyles().MutedText.Render(T(m.Lang, "codex.affix.5.desc"))))

	return sb.String()
}

// ============================================================
// Вкладка 5: Ремёсла (оружие + броня)
// ============================================================

func (m Model) renderCodexTabCrafts() string {
	var sb strings.Builder

	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.4")) + "\n")
	sb.WriteString(m.themeStyles().MutedText.Render("   "+T(m.Lang, "codex.forge_note")) + "\n")
	sb.WriteString(m.themeStyles().MutedText.Render("   "+T(m.Lang, "codex.tanner_note")) + "\n\n")

	weapons := []struct {
		clsNameKey string
		itemPrefix string
		statLabel  string
	}{
		{"class.tank.name", "item.tank.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.paladin.name", "item.paladin.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.warrior.name", "item.warrior.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.monk.name", "item.monk.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.rogue.name", "item.rogue.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.ranger.name", "item.ranger.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.mage.name", "item.mage.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.warlock.name", "item.warlock.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.cleric.name", "item.cleric.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
		{"class.bard.name", "item.bard.weapon", m.themeStyles().TrappedChest.Bold(false).Render(T(m.Lang, "ui.atk_short"))},
	}

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.craft_header_weapons")) + "\n")
	for _, w := range weapons {
		sb.WriteString(fmt.Sprintf(" • %s: %s %s %s %s %s %s %s %s %s %s %s (%s)\n",
			padRight(T(m.Lang, w.clsNameKey), 12),
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 1)), T(m.Lang, w.itemPrefix+".1"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 2)), T(m.Lang, w.itemPrefix+".2"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 3)), T(m.Lang, w.itemPrefix+".3"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 4)), T(m.Lang, w.itemPrefix+".4"),
			w.statLabel))
	}
	sb.WriteString("\n")

	armorClasses := []struct {
		clsNameKey string
		itemPrefix string
		statLabel  string
	}{
		{"class.tank.name", "item.tank", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.paladin.name", "item.paladin", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.warrior.name", "item.warrior", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.monk.name", "item.monk", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.rogue.name", "item.rogue", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.ranger.name", "item.ranger", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.mage.name", "item.mage", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.warlock.name", "item.warlock", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.cleric.name", "item.cleric", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
		{"class.bard.name", "item.bard", m.themeStyles().Fount.Bold(false).Render(T(m.Lang, "ui.def_short"))},
	}

	sb.WriteString(m.themeStyles().Gold.Render(T(m.Lang, "codex.craft_header_armor")) + "\n")
	for _, a := range armorClasses {
		sb.WriteString(fmt.Sprintf(" • %s:\n", padRight(T(m.Lang, a.clsNameKey), 12)))

		sb.WriteString(fmt.Sprintf("     %s %s %s %s %s %s %s %s %s %s %s %s (%s)\n",
			m.themeStyles().Gold.Render(T(m.Lang, "slot.chest")),
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 1)), T(m.Lang, a.itemPrefix+".chest.1"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 2)), T(m.Lang, a.itemPrefix+".chest.2"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 3)), T(m.Lang, a.itemPrefix+".chest.3"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 4)), T(m.Lang, a.itemPrefix+".chest.4"),
			a.statLabel))

		sb.WriteString(fmt.Sprintf("     %s  %s %s %s %s %s %s %s %s %s %s %s (%s)\n",
			m.themeStyles().Gold.Render(T(m.Lang, "slot.head")),
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 1)), T(m.Lang, a.itemPrefix+".head.1"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 2)), T(m.Lang, a.itemPrefix+".head.2"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 3)), T(m.Lang, a.itemPrefix+".head.3"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 4)), T(m.Lang, a.itemPrefix+".head.4"),
			a.statLabel))

		sb.WriteString(fmt.Sprintf("     %s  %s %s %s %s %s %s %s %s %s %s %s (%s)\n",
			m.themeStyles().Gold.Render(T(m.Lang, "slot.legs")),
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 1)), T(m.Lang, a.itemPrefix+".legs.1"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 2)), T(m.Lang, a.itemPrefix+".legs.2"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 3)), T(m.Lang, a.itemPrefix+".legs.3"), codexArrow,
			m.themeStyles().EventTile.Render(T(m.Lang, "codex.tier", 4)), T(m.Lang, a.itemPrefix+".legs.4"),
			a.statLabel))
	}

	// Зачарование оружия и аффиксы снаряжения
	sb.WriteString("\n" + lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "codex.ench.title")) + "\n")
	sb.WriteString(T(m.Lang, "codex.ench.intro") + "\n")
	for _, kind := range enchantKinds {
		sb.WriteString(" • " + T(m.Lang, "codex.ench."+string(kind)) + "\n")
	}
	sb.WriteString("\n" + lipgloss.NewStyle().Bold(true).Render(T(m.Lang, "codex.gear.title")) + "\n")
	for _, key := range []string{"codex.gear.hpmp", "codex.gear.prefix", "codex.gear.vampirism", "codex.gear.fury", "codex.gear.mana", "codex.gear.titan"} {
		sb.WriteString(" • " + T(m.Lang, key) + "\n")
	}
	return sb.String()
}

// ============================================================
// Вкладка 6: Алхимия и Реликвии (10 реликвий)
// ============================================================

func (m Model) renderCodexTabAlchemy() string {
	var sb strings.Builder

	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.6")) + "\n")
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Accent.Render(T(m.Lang, "mut.chimera.name")), T(m.Lang, "codex.mut_chimera_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Fire.Render(T(m.Lang, "mut.fury.name")), T(m.Lang, "codex.mut_fury_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Heal.Render(T(m.Lang, "mut.titan.name")), T(m.Lang, "codex.mut_titan_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Fount.Render(T(m.Lang, "mut.aether.name")), T(m.Lang, "codex.mut_aether_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().Heal.Render(T(m.Lang, "mut.bastion.name")), T(m.Lang, "codex.mut_bastion_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n\n", m.themeStyles().Potion.Render(T(m.Lang, "elixir.exp.name")), T(m.Lang, "codex.elixir_desc")))

	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.7")) + "\n")
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.greed_compass.name.1")), T(m.Lang, "codex.relic_greed_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.martyr_crown.name.1")), T(m.Lang, "codex.relic_martyr_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.holy_grail.name.1")), T(m.Lang, "codex.relic_grail_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.pioneer_eye.name.1")), T(m.Lang, "codex.relic_pioneer_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.quicksilver_vial.name.1")), T(m.Lang, "codex.relic_quicksilver_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.obsidian_anvil.name.1")), T(m.Lang, "codex.relic_anvil_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.whispering_skull.name.1")), T(m.Lang, "codex.relic_skull_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.phoenix_core.name.1")), T(m.Lang, "codex.relic_phoenix_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.horn_of_plenty.name.1")), T(m.Lang, "codex.relic_horn_desc")))
	sb.WriteString(fmt.Sprintf(" • %s: %s\n", m.themeStyles().ReferenceItem.Render(T(m.Lang, "relic.inquisitor_seal.name.1")), T(m.Lang, "codex.relic_inquisitor_desc")))

	return sb.String()
}

// ============================================================
// Вкладка 7: Титулы (по классам + общие)
// ============================================================

func (m Model) renderCodexTabTitles() string {
	var sb strings.Builder

	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.titles")) + "\n\n")

	titles := []struct {
		clsNameKey string
		entries    []struct{ nameKey, condKey string }
	}{
		{"class.tank.name", []struct{ nameKey, condKey string }{
			{"title.impenetrable", "codex.title_cond.blocks_10"},
			{"title.storm_shield", "codex.title_cond.aggro_8"},
			{"title.the_wall", "codex.title_cond.dmg_taken_75"},
		}},
		{"class.paladin.name", []struct{ nameKey, condKey string }{
			{"title.paladin_redeemer", "codex.title_cond.heals_80"},
			{"title.paladin_bastion", "codex.title_cond.blocks_8"},
			{"title.paladin_crusader", "codex.title_cond.kills_5"},
		}},
		{"class.warrior.name", []struct{ nameKey, condKey string }{
			{"title.blood_blade", "codex.title_cond.kills_12"},
			{"title.executioner", "codex.title_cond.kills_5"},
			{"title.axe", "codex.title_cond.dmg_90"},
			{"title.rank_cleaver", "codex.title_cond.crits_4"},
		}},
		{"class.monk.name", []struct{ nameKey, condKey string }{
			{"title.monk_calm", "codex.title_cond.cc_20"},
			{"title.monk_fist", "codex.title_cond.crits_6"},
			{"title.monk_wind", "codex.title_cond.dmg_85"},
		}},
		{"class.rogue.name", []struct{ nameKey, condKey string }{
			{"title.phantom_strike", "codex.title_cond.crits_6"},
			{"title.shadow", "codex.title_cond.crits_3"},
			{"title.blade", "codex.title_cond.kills_4"},
			{"title.knife_in_the_back", "codex.title_cond.backstabs_5"},
			{"title.deft_hand", "codex.title_cond.loot_3"},
		}},
		{"class.ranger.name", []struct{ nameKey, condKey string }{
			{"title.ranger_trapper", "codex.title_cond.cc_25"},
			{"title.ranger_sniper", "codex.title_cond.kills_6"},
			{"title.ranger_hawkeye", "codex.title_cond.crits_5"},
		}},
		{"class.mage.name", []struct{ nameKey, condKey string }{
			{"title.stormbringer", "codex.title_cond.dmg_150"},
			{"title.cinder", "codex.title_cond.dmg_90"},
			{"title.chains_of_the_void", "codex.title_cond.cc_40"},
			{"title.flash", "codex.title_cond.mana_3"},
		}},
		{"class.warlock.name", []struct{ nameKey, condKey string }{
			{"title.warlock_harvester", "codex.title_cond.dmg_110"},
			{"title.warlock_void", "codex.title_cond.mana_4"},
			{"title.warlock_curser", "codex.title_cond.kills_5"},
		}},
		{"class.cleric.name", []struct{ nameKey, condKey string }{
			{"title.grace", "codex.title_cond.heals_120"},
			{"title.holy", "codex.title_cond.heals_70"},
			{"title.resurrector", "codex.title_cond.revives_3"},
			{"title.purifier", "codex.title_cond.dots_4"},
		}},
		{"class.bard.name", []struct{ nameKey, condKey string }{
			{"title.bard_virtuoso", "codex.title_cond.stress_5"},
			{"title.bard_siren", "codex.title_cond.cc_20"},
			{"title.bard_rhapsodist", "codex.title_cond.dmg_60"},
		}},
	}

	for _, t := range titles {
		sb.WriteString(m.themeStyles().Gold.Render("["+T(m.Lang, t.clsNameKey)+"]") + "\n")
		for _, e := range t.entries {
			sb.WriteString(fmt.Sprintf("   • %s — %s\n",
				m.themeStyles().Title.Render(T(m.Lang, e.nameKey)),
				T(m.Lang, e.condKey)))
		}
		sb.WriteString("\n")
	}

	// Общие титулы
	sb.WriteString(m.themeStyles().Quest.Render(T(m.Lang, "codex.sec.common_titles")) + "\n")
	sb.WriteString(fmt.Sprintf("   • %s — %s\n", m.themeStyles().Title.Render(T(m.Lang, "title.slayer_of_beasts")), T(m.Lang, "codex.title_cond.boss_kills_3")))
	sb.WriteString(fmt.Sprintf("   • %s — %s\n", m.themeStyles().Title.Render(T(m.Lang, "title.dragonslayer")), T(m.Lang, "codex.title_cond.boss_kills_1")))
	sb.WriteString(fmt.Sprintf("   • %s — %s\n", m.themeStyles().Title.Render(T(m.Lang, "title.luck_cursed")), T(m.Lang, "codex.title_cond.near_death_6")))
	sb.WriteString(fmt.Sprintf("   • %s — %s\n", m.themeStyles().Title.Render(T(m.Lang, "title.immortal")), T(m.Lang, "codex.title_cond.near_death_3")))
	sb.WriteString(fmt.Sprintf("   • %s — %s\n", m.themeStyles().Title.Render(T(m.Lang, "title.treasure_seeker")), T(m.Lang, "codex.title_cond.treasures_5")))
	sb.WriteString(fmt.Sprintf("   • %s — %s\n", m.themeStyles().Title.Render(T(m.Lang, "title.secret_keeper")), T(m.Lang, "codex.title_cond.secrets_4")))

	return sb.String()
}

// ============================================================
// renderInfoBookScreen — координатор Кодекса
// ============================================================

func (m Model) codexBody() string {
	switch m.CodexTab {
	case 0:
		return m.renderCodexTabWorld()
	case 1:
		return m.renderCodexTabClasses()
	case 2:
		return m.renderCodexTabBestiary()
	case 3:
		return m.renderCodexTabAffixes()
	case 4:
		return m.renderCodexTabCrafts()
	case 5:
		return m.renderCodexTabAlchemy()
	case 6:
		return m.renderCodexTabTitles()
	}
	return ""
}

func (m Model) renderInfoBookScreen() string {
	width, _ := m.scrollFrameSize(4)
	header := []string{
		m.themeStyles().Title.Render(truncatePlain(T(m.Lang, "codex.header"), width)),
		m.renderCodexTabBar(width),
	}
	return m.renderSecondaryViewport(header, m.codexBodyRows(), m.codexControls(width))
}

func (m Model) codexBodyRows() []string {
	width, _ := m.scrollFrameSize(4)
	return wrapScrollableRows(strings.Split(strings.TrimRight(m.codexBody(), "\n"), "\n"), width)
}

func (m Model) bestiaryHeadings() []int {
	keys := []string{"catacombs", "grotto", "inferno", "crystal", "deadwood", "fungal", "archives", "mines", "sanctuary", "astral", "abyss", "bosses"}
	positions := []int{0}
	rows := m.codexBodyRows()
	for _, key := range keys {
		heading := T(m.Lang, "codex."+key+"_header")
		for i, row := range rows {
			if stripANSI(row) == heading {
				positions = append(positions, i)
				break
			}
		}
	}
	return positions
}

func (m *Model) jumpBestiary(delta int) {
	positions := m.bestiaryHeadings()
	limit := m.secondaryMaxScroll()
	if delta > 0 {
		for _, row := range positions {
			row = min(row, limit)
			if row > m.StatsScroll {
				m.StatsScroll = row
				return
			}
		}
		m.StatsScroll = 0
		return
	}
	for i := len(positions) - 1; i >= 0; i-- {
		row := min(positions[i], limit)
		if row < m.StatsScroll {
			m.StatsScroll = row
			return
		}
	}
	m.StatsScroll = limit
}

func (m *Model) resizeBestiary(previous Model) {
	if m.StatsScroll <= 0 || m.TermWidth == previous.TermWidth {
		return
	}
	before, after := previous.bestiaryHeadings(), m.bestiaryHeadings()
	for i := min(len(before), len(after)) - 1; i >= 0; i-- {
		if before[i] <= m.StatsScroll {
			within := m.StatsScroll - before[i]
			if i+1 < len(after) {
				within = min(within, after[i+1]-after[i]-1)
			}
			m.StatsScroll = min(after[i]+within, m.secondaryMaxScroll())
			return
		}
	}
}

func (m Model) codexControls(width int) []string {
	hints := []string{
		"[Tab/Shift+Tab] " + T(m.Lang, "codex.tab.switch"),
		"[1-7] " + T(m.Lang, "codex.tab.jump"),
		"[↑/↓/PgUp/PgDn] " + T(m.Lang, "ui.scroll"),
		"[I/Esc] " + T(m.Lang, "ui.btn_back"),
		"[L] " + T(m.Lang, "ui.lang_short"),
		"[Q] " + T(m.Lang, "ui.quit"),
	}
	if m.CodexTab == 2 {
		hints = append(hints, T(m.Lang, "codex.biome_jump"))
	}
	rows, ok := fitControlRows(strings.Join(hints, " | "), width)
	if !ok {
		rows = []string{"[Tab/Shift+Tab] [1-7]", "[↑/↓/PgUp/PgDn] [I/Esc] [L] [Q]"}
		if m.CodexTab == 2 {
			rows[0] += " " + T(m.Lang, "codex.biome_jump")
		}
	}
	for i, row := range rows {
		rows[i] = m.themeStyles().Subtle.Render(row)
	}
	return rows
}
