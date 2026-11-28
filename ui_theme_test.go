package main

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestClassicThemePreservesLegacyStyles(t *testing.T) {
	p := classicPalette()
	want := ThemePalette{
		Party:        "226",
		Danger:       "196",
		Heal:         "82",
		Accent:       "205",
		Gold:         "214",
		Quest:        "51",
		Subtle:       "241",
		TownArt:      "221",
		Altar:        "165",
		Fount:        "39",
		TrappedChest: "208",
		Barrel:       "172",
		Potion:       "43",
		RelicTile:    "220",
		EventTile:    "141",
		Stress:       "135",
		Title:        "220",
		Fire:         "202",
		CardBorder:   "62",
		FocusBorder:  "226",
		DeadBorder:   "238",
		StatsBorder:  "214",
		MenuBorder:   "205",
		DownedBorder: "208",
		BarEmpty:     "238",
		StatText:     "252",
		LogBorder:    "242",
		PaneBorder:   "63",
		Passage:      "45",
		Lore:         "220",
		Experience:   "177",
		SheetStress:  "214",
		SheetHP:      "46",
		MobName:        "203",
		ReferenceItem:  "222",
		MutedText:      "244",
		SelectedText:   "255",
		LoreQuote:      "216",
	}
	if p != want {
		t.Fatalf("classic palette changed: %+v", p)
	}
	styles := newThemeStyles(p)
	if styles.Party.GetForeground() != p.Party || styles.Party.GetBold() != true {
		t.Error("classic Party style changed")
	}
	if styles.Danger.GetForeground() != p.Danger || styles.Danger.GetBold() != true {
		t.Error("classic Danger style changed")
	}
	if styles.Heal.GetForeground() != p.Heal || styles.Heal.GetBold() != true {
		t.Error("classic Heal style changed")
	}
	if styles.Accent.GetForeground() != p.Accent || styles.Accent.GetBold() != true {
		t.Error("classic Accent style changed")
	}
	if styles.Gold.GetForeground() != p.Gold || styles.Gold.GetBold() != true {
		t.Error("classic Gold style changed")
	}
	if styles.Quest.GetForeground() != p.Quest || styles.Quest.GetBold() != true {
		t.Error("classic Quest style changed")
	}
	if styles.Subtle.GetForeground() != p.Subtle || styles.Subtle.GetBold() != false {
		t.Error("classic Subtle style changed")
	}
	if styles.TownArt.GetForeground() != p.TownArt || styles.TownArt.GetBold() != true {
		t.Error("classic TownArt style changed")
	}
	if styles.Altar.GetForeground() != p.Altar || styles.Altar.GetBold() != true {
		t.Error("classic Altar style changed")
	}
	if styles.Fount.GetForeground() != p.Fount || styles.Fount.GetBold() != true {
		t.Error("classic Fount style changed")
	}
	if styles.TrappedChest.GetForeground() != p.TrappedChest || styles.TrappedChest.GetBold() != true {
		t.Error("classic TrappedChest style changed")
	}
	if styles.Barrel.GetForeground() != p.Barrel || styles.Barrel.GetBold() != true {
		t.Error("classic Barrel style changed")
	}
	if styles.Potion.GetForeground() != p.Potion || styles.Potion.GetBold() != true {
		t.Error("classic Potion style changed")
	}
	if styles.RelicTile.GetForeground() != p.RelicTile || styles.RelicTile.GetBold() != true {
		t.Error("classic RelicTile style changed")
	}
	if styles.EventTile.GetForeground() != p.EventTile || styles.EventTile.GetBold() != true {
		t.Error("classic EventTile style changed")
	}
	if styles.Stress.GetForeground() != p.Stress || styles.Stress.GetBold() != true {
		t.Error("classic Stress style changed")
	}
	if styles.Title.GetForeground() != p.Title || styles.Title.GetBold() != true {
		t.Error("classic Title style changed")
	}
	if styles.Fire.GetForeground() != p.Fire || styles.Fire.GetBold() != true {
		t.Error("classic Fire style changed")
	}
	if styles.HeroCard.GetBorderTopForeground() != p.CardBorder ||
		styles.HeroActive.GetBorderTopForeground() != p.FocusBorder ||
		styles.HeroDead.GetBorderTopForeground() != p.DeadBorder ||
		styles.HeroDowned.GetBorderTopForeground() != p.DownedBorder ||
		styles.BarEmpty != p.BarEmpty || styles.StatText.GetForeground() != p.StatText ||
		styles.StatsBox.GetBorderTopForeground() != p.StatsBorder ||
		styles.MenuBox.GetBorderTopForeground() != p.MenuBorder {
		t.Fatal("classic border colors changed")
	}
	if styles.HeroCard.GetPaddingTop() != 0 || styles.HeroCard.GetPaddingLeft() != 1 ||
		styles.StatsBox.GetPaddingTop() != 1 || styles.StatsBox.GetPaddingLeft() != 2 ||
		styles.MenuBox.GetPaddingTop() != 1 || styles.MenuBox.GetPaddingLeft() != 3 {
		t.Fatal("classic panel geometry changed")
	}
	if !reflect.DeepEqual(styles.HeroCard.GetBorderStyle(), lipgloss.RoundedBorder()) ||
		!reflect.DeepEqual(styles.StatsBox.GetBorderStyle(), lipgloss.DoubleBorder()) ||
		!reflect.DeepEqual(styles.MenuBox.GetBorderStyle(), lipgloss.DoubleBorder()) {
		t.Fatal("classic panel border shapes changed")
	}
}

func TestDarkFantasyPaletteIndependent(t *testing.T) {
	before := classicPalette()
	p := darkFantasyPalette()
	v := reflect.ValueOf(p)
	for i := 0; i < v.NumField(); i++ {
		if v.Field(i).String() == "" {
			t.Errorf("empty dark fantasy role: %s", v.Type().Field(i).Name)
		}
	}
	dark := newThemeStyles(p)
	if dark.Title.GetForeground() == classicStyles.Title.GetForeground() {
		t.Fatal("dark fantasy title should differ from classic")
	}
	if dark.Title.GetForeground() != p.Title || dark.HeroActive.GetBorderTopForeground() != p.FocusBorder {
		t.Fatal("dark fantasy styles do not use their own palette")
	}
	if classicPalette() != before || classicStyles.Title.GetForeground() != before.Title {
		t.Fatal("building dark fantasy mutated classic")
	}
}

func TestThemeConstructionDoesNotConsumeSessionRNG(t *testing.T) {
	a, b := newSessionRNG(42), newSessionRNG(42)
	m := initialModelWithRNG(a, TownLegacy{}, nil)
	control := initialModelWithRNG(b, TownLegacy{}, nil)
	before := fingerprint(m)
	_ = newThemeStyles(darkFantasyPalette())
	_ = newThemeStyles(classicPalette())
	if fingerprint(m) != before || fingerprint(m) != fingerprint(control) {
		t.Fatal("theme construction changed game state")
	}
	if a.Int63() != b.Int63() {
		t.Fatal("theme construction consumed session RNG")
	}
}
