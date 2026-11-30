package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// ThemePalette contains presentation-only semantic colors. Terminal backgrounds
// are intentionally left to the user's terminal. Lip Gloss handles color-profile
// conversion; explicit fallback and contrast verification follow in UX-002.02.
type ThemePalette struct {
	Party        lipgloss.Color
	Danger       lipgloss.Color
	Heal         lipgloss.Color
	Accent       lipgloss.Color
	Gold         lipgloss.Color
	Quest        lipgloss.Color
	Subtle       lipgloss.Color
	TownArt      lipgloss.Color
	Altar        lipgloss.Color
	Fount        lipgloss.Color
	TrappedChest lipgloss.Color
	Barrel       lipgloss.Color
	Potion       lipgloss.Color
	RelicTile    lipgloss.Color
	EventTile    lipgloss.Color
	Stress       lipgloss.Color
	Title        lipgloss.Color
	Fire         lipgloss.Color
	CardBorder   lipgloss.Color
	FocusBorder  lipgloss.Color
	DeadBorder   lipgloss.Color
	StatsBorder  lipgloss.Color
	MenuBorder   lipgloss.Color
	DownedBorder lipgloss.Color
	BarEmpty     lipgloss.Color
	StatText     lipgloss.Color
	LogBorder    lipgloss.Color
	PaneBorder   lipgloss.Color
	Passage      lipgloss.Color
	Lore         lipgloss.Color
	SheetHP      lipgloss.Color
	SheetStress  lipgloss.Color
	Experience   lipgloss.Color
	MobName        lipgloss.Color
	ReferenceItem  lipgloss.Color
	MutedText      lipgloss.Color
	SelectedText   lipgloss.Color
	LoreQuote      lipgloss.Color
}

func classicPalette() ThemePalette {
	return ThemePalette{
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
}

func darkFantasyPalette() ThemePalette {
	return ThemePalette{
		Party:        "#E6D3A1",
		Danger:       "#D7796D",
		Heal:         "#80AC83",
		Accent:       "#C6A1CC",
		Gold:         "#DFC18A",
		Quest:        "#85B9C6",
		Subtle:       "#A0A59B",
		TownArt:      "#D5B67A",
		Altar:        "#B691BE",
		Fount:        "#6BA6CB",
		TrappedChest: "#D4A163",
		Barrel:       "#B49A75",
		Potion:       "#8FB89E",
		RelicTile:    "#DFC18A",
		EventTile:    "#AE8ABD",
		Stress:       "#AE8ABD",
		Title:        "#DFC18A",
		Fire:         "#D98A62",
		CardBorder:   "#777364",
		FocusBorder:  "#E6D3A1",
		DeadBorder:   "#696D6A",
		StatsBorder:  "#A38A5F",
		MenuBorder:   "#A38A5F",
		DownedBorder: "#D4A163",
		BarEmpty:     "#777364",
		StatText:     "#D4CABB",
		LogBorder:    "#777364",
		PaneBorder:   "#777364",
		Passage:      "#85B9C6",
		Lore:         "#DFC18A",
		Experience:   "#C9AD74",
		SheetStress:  "#AE8ABD",
		SheetHP:      "#80AC83",
		MobName:        "#D7796D",
		ReferenceItem:  "#DFC18A",
		MutedText:      "#A0A59B",
		SelectedText:   "#D4CABB",
		LoreQuote:      "#D4A163",
	}
}

// Light-background variants retain semantic hues but darken foregrounds.
// They never set the terminal background. Keep the existing dark-background
// palettes unchanged for both themes. Reference contrast is tested separately
// from terminal color-profile conversion and native terminal screenshots.
func lightClassicPalette() ThemePalette {
	return ThemePalette{
		Party: "#705400",
		Danger: "#A21B1B",
		Heal: "#1B6A2C",
		Accent: "#8C2873",
		Gold: "#805100",
		Quest: "#00626D",
		Subtle: "#50555A",
		TownArt: "#805100",
		Altar: "#77218C",
		Fount: "#12579A",
		TrappedChest: "#935000",
		Barrel: "#764B1C",
		Potion: "#126B50",
		RelicTile: "#805100",
		EventTile: "#69448E",
		Stress: "#69448E",
		Title: "#705400",
		Fire: "#A13B08",
		CardBorder: "#5F6384",
		FocusBorder: "#705400",
		DeadBorder: "#7A7A7A",
		StatsBorder: "#805100",
		MenuBorder: "#8C2873",
		DownedBorder: "#935000",
		BarEmpty: "#8A8A8A",
		StatText: "#333B42",
		LogBorder: "#73777A",
		PaneBorder: "#595E86",
		Passage: "#00626D",
		Lore: "#805100",
		SheetHP: "#1B6A2C",
		SheetStress: "#805100",
		Experience: "#69448E",
		MobName: "#A21B1B",
		ReferenceItem: "#805100",
		MutedText: "#50555A",
		SelectedText: "#263139",
		LoreQuote: "#935000",
	}
}

func lightDarkFantasyPalette() ThemePalette {
	return ThemePalette{
		Party: "#6D521C",
		Danger: "#983A31",
		Heal: "#3B6740",
		Accent: "#744C7E",
		Gold: "#765720",
		Quest: "#285F70",
		Subtle: "#50574D",
		TownArt: "#745521",
		Altar: "#735079",
		Fount: "#2D5A76",
		TrappedChest: "#85511F",
		Barrel: "#695339",
		Potion: "#35674E",
		RelicTile: "#765720",
		EventTile: "#6E4E80",
		Stress: "#6E4E80",
		Title: "#765720",
		Fire: "#934D29",
		CardBorder: "#777364",
		FocusBorder: "#6D521C",
		DeadBorder: "#696D6A",
		StatsBorder: "#77603B",
		MenuBorder: "#77603B",
		DownedBorder: "#85511F",
		BarEmpty: "#777364",
		StatText: "#3D382F",
		LogBorder: "#777364",
		PaneBorder: "#777364",
		Passage: "#285F70",
		Lore: "#765720",
		SheetHP: "#3B6740",
		SheetStress: "#6E4E80",
		Experience: "#765720",
		MobName: "#983A31",
		ReferenceItem: "#765720",
		MutedText: "#50574D",
		SelectedText: "#3D382F",
		LoreQuote: "#85511F",
	}
}

// Resolve once before Bubble Tea owns terminal input. An explicit override
// is useful for transparency, multiplexers and terminals that cannot report
// their actual background. The zero-value Model retains the historical palette.
func resolveLightBackground(mode string, hasDarkBackground func() bool) (bool, error) {
	switch mode {
	case "auto":
		return !hasDarkBackground(), nil
	case "dark":
		return false, nil
	case "light":
		return true, nil
	default:
		return false, fmt.Errorf("invalid background %q (want auto, dark or light)", mode)
	}
}

// ThemeStyles is a value built from one palette. Construct it outside the
// render loop; selecting a palette does not mutate the game or its RNG.
type ThemeStyles struct {
	Party        lipgloss.Style
	Danger       lipgloss.Style
	Heal         lipgloss.Style
	Accent       lipgloss.Style
	Gold         lipgloss.Style
	Quest        lipgloss.Style
	Subtle       lipgloss.Style
	TownArt      lipgloss.Style
	Altar        lipgloss.Style
	Fount        lipgloss.Style
	TrappedChest lipgloss.Style
	Barrel       lipgloss.Style
	Potion       lipgloss.Style
	RelicTile    lipgloss.Style
	EventTile    lipgloss.Style
	Stress       lipgloss.Style
	Title        lipgloss.Style
	Fire         lipgloss.Style
	HeroCard     lipgloss.Style
	HeroActive   lipgloss.Style
	HeroDead     lipgloss.Style
	HeroDowned   lipgloss.Style
	BarEmpty     lipgloss.Color
	HPColor      lipgloss.Color
	MPColor      lipgloss.Color
	StressColor  lipgloss.Color
	DangerColor  lipgloss.Color
	SheetHPColor lipgloss.Color
	SheetStressColor lipgloss.Color
	ExperienceColor lipgloss.Color
	GoldColor lipgloss.Color
	MobName        lipgloss.Style
	ReferenceItem  lipgloss.Style
	MutedText      lipgloss.Style
	SelectedText   lipgloss.Style
	LoreQuote      lipgloss.Style
	StatText     lipgloss.Style
	Lore         lipgloss.Style
	Passage      lipgloss.Style
	PaneBorder   lipgloss.Color
	LogBorder    lipgloss.Color
	StatsBox     lipgloss.Style
	MenuBox      lipgloss.Style
}

func newThemeStyles(p ThemePalette) ThemeStyles {
	bold := func(c lipgloss.Color) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(c).Bold(true)
	}
	card := func(c lipgloss.Color) lipgloss.Style {
		return lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(c).
			Padding(0, 1)
	}
	return ThemeStyles{
		Party:        bold(p.Party),
		Danger:       bold(p.Danger),
		Heal:         bold(p.Heal),
		Accent:       bold(p.Accent),
		Gold:         bold(p.Gold),
		Quest:        bold(p.Quest),
		Subtle:       lipgloss.NewStyle().Foreground(p.Subtle),
		TownArt:      bold(p.TownArt),
		Altar:        bold(p.Altar),
		Fount:        bold(p.Fount),
		TrappedChest: bold(p.TrappedChest),
		Barrel:       bold(p.Barrel),
		Potion:       bold(p.Potion),
		RelicTile:    bold(p.RelicTile),
		EventTile:    bold(p.EventTile),
		Stress:       bold(p.Stress),
		Title:        bold(p.Title),
		Fire:         bold(p.Fire),
		HeroCard:   card(p.CardBorder),
		HeroActive: card(p.FocusBorder),
		HeroDead:   card(p.DeadBorder),
		HeroDowned: card(p.DownedBorder),
		BarEmpty:   p.BarEmpty,
		HPColor:    p.Heal,
		MPColor:    p.Fount,
		StressColor: p.Stress,
		DangerColor: p.Danger,
		SheetHPColor: p.SheetHP,
		SheetStressColor: p.SheetStress,
		ExperienceColor: p.Experience,
		GoldColor: p.Gold,
		MobName: bold(p.MobName),
		ReferenceItem: lipgloss.NewStyle().Foreground(p.ReferenceItem),
		MutedText: lipgloss.NewStyle().Foreground(p.MutedText),
		SelectedText: lipgloss.NewStyle().Foreground(p.SelectedText),
		LoreQuote: lipgloss.NewStyle().Foreground(p.LoreQuote).Italic(true),
		StatText:   lipgloss.NewStyle().Foreground(p.StatText),
		Lore:       bold(p.Lore),
		Passage:    bold(p.Passage),
		PaneBorder: p.PaneBorder,
		LogBorder:  p.LogBorder,
		StatsBox: lipgloss.NewStyle().
			BorderStyle(lipgloss.DoubleBorder()).
			BorderForeground(p.StatsBorder).
			Padding(1, 2).
			Align(lipgloss.Left),
		MenuBox: lipgloss.NewStyle().
			BorderStyle(lipgloss.DoubleBorder()).
			BorderForeground(p.MenuBorder).
			Padding(1, 3).
			Align(lipgloss.Center),
	}
}

// ThemeID is a presentation preference. The zero value is Classic so older
// models and test fixtures continue to render exactly as before.
type ThemeID string

const (
	ThemeClassic ThemeID = "classic"
	ThemeDarkFantasy ThemeID = "dark-fantasy"
)

func (id ThemeID) normalized() ThemeID {
	if id == ThemeDarkFantasy {
		return id
	}
	return ThemeClassic
}

func parseThemeID(s string) (ThemeID, bool) {
	switch ThemeID(s) {
	case ThemeClassic, ThemeDarkFantasy:
		return ThemeID(s), true
	default:
		return ThemeClassic, false
	}
}

var darkFantasyStyles = newThemeStyles(darkFantasyPalette())

var (
	lightClassicStyles = newThemeStyles(lightClassicPalette())
	lightDarkFantasyStyles = newThemeStyles(lightDarkFantasyPalette())
)

func (m Model) themeStyles() *ThemeStyles {
	if m.LightBackground {
		if m.Theme.normalized() == ThemeDarkFantasy {
			return &lightDarkFantasyStyles
		}
		return &lightClassicStyles
	}
	if m.Theme.normalized() == ThemeDarkFantasy {
		return &darkFantasyStyles
	}
	return &classicStyles
}

func (m Model) themeColor(classic, dark lipgloss.Color) lipgloss.Color {
	if m.Theme.normalized() == ThemeDarkFantasy {
		return dark
	}
	return classic
}

func (m *Model) toggleTheme() {
	if m.Theme.normalized() == ThemeClassic {
		m.Theme = ThemeDarkFantasy
	} else {
		m.Theme = ThemeClassic
	}
	m.ThemeDirty = true
}

func (m Model) themeHint() string {
	key := "theme.classic"
	if m.Theme.normalized() == ThemeDarkFantasy {
		key = "theme.dark_fantasy"
	}
	return m.themeStyles().StatText.Render(T(m.Lang, "menu.theme", T(m.Lang, key)))
}
