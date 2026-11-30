package main

import "github.com/charmbracelet/lipgloss"

// Town-specific foreground/background pairs are kept together so selection and
// autopilot labels remain legible. Only existing local highlights use a
// background; the terminal and map terrain are not filled by the theme.
type townThemeStyles struct {
	RowText        lipgloss.Style
	Muted          lipgloss.Style
	Success        lipgloss.Style
	AutoTag        lipgloss.Style
	AutoSummary    lipgloss.Style
	ActionSelected lipgloss.Style
	SignSelected   lipgloss.Style
	SignNormal     lipgloss.Style
	SignPlaque     lipgloss.Style
}

func newTownThemeStyles(dark bool) townThemeStyles {
	fg := func(c lipgloss.Color) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(c)
	}
	pair := func(front, back lipgloss.Color, bold bool) lipgloss.Style {
		return fg(front).Background(back).Bold(bold)
	}
	if dark {
		p := darkFantasyPalette()
		return townThemeStyles{
			RowText:        fg(p.StatText),
			Muted:          fg(p.Subtle),
			Success:        fg(p.Heal).Bold(true),
			AutoTag:        pair("#111416", p.Heal, true),
			AutoSummary:    fg(p.Gold),
			ActionSelected: pair(p.Party, "#34342E", true),
			SignSelected:   pair("#111416", p.Gold, true),
			SignNormal:     pair(p.StatText, "#34342E", true),
			SignPlaque:     pair(p.Subtle, "#34342E", false),
		}
	}
	return townThemeStyles{
		RowText:        fg("255"),
		Muted:          fg("244"),
		Success:        fg("46").Bold(true),
		AutoTag:        pair("16", "35", true),
		AutoSummary:    fg("229"),
		ActionSelected: pair("226", "236", true),
		SignSelected:   pair("16", "220", true),
		SignNormal:     pair("255", "238", true),
		SignPlaque:     pair("244", "238", false),
	}
}

// Keep foreground/background pairs intact: these are existing local
// highlights with their own contrast, independent of the terminal background.
func newLightTownThemeStyles(dark bool) townThemeStyles {
	s := newTownThemeStyles(dark)
	p := lightClassicPalette()
	if dark {
		p = lightDarkFantasyPalette()
	}
	s.RowText = s.RowText.Foreground(p.StatText)
	s.Muted = s.Muted.Foreground(p.Subtle)
	s.Success = s.Success.Foreground(p.Heal)
	s.AutoSummary = s.AutoSummary.Foreground(p.Gold)
	return s
}

var (
	lightClassicTownStyles = newLightTownThemeStyles(false)
	lightDarkTownStyles = newLightTownThemeStyles(true)
	classicTownStyles = newTownThemeStyles(false)
	darkTownStyles = newTownThemeStyles(true)
)

func (m Model) townThemeStyles() *townThemeStyles {
	if m.LightBackground {
		if m.Theme.normalized() == ThemeDarkFantasy {
			return &lightDarkTownStyles
		}
		return &lightClassicTownStyles
	}
	if m.Theme.normalized() == ThemeDarkFantasy {
		return &darkTownStyles
	}
	return &classicTownStyles
}

// Light terminal inks for the city's existing foreground-only materials.
// Keep road joints, masonry, roof hues and entrances distinct. The paired
// colors on signs are deliberately excluded from this conversion.
func lightTownInk(index uint8) lipgloss.Color {
	switch index {
	case 59:
		return "#626A57"
	case 65:
		return "#386344"
	case 101:
		return "#62663B"
	case 103:
		return "#57547E"
	case 109:
		return "#376A80"
	case 131:
		return "#913F39"
	case 137:
		return "#805534"
	case 138:
		return "#805564"
	case 180:
		return "#805A35"
	case 220:
		return "#805500"
	case 226:
		return "#705400"
	case 229:
		return "#735100"
	case 238:
		return "#55514D"
	case 240:
		return "#545951"
	case 245:
		return "#68625D"
	case 246:
		return "#535B61"
	case 247:
		return "#776C60"
	case 249:
		return "#8B6155"
	case 250:
		return "#3F555A"
	default:
		return "#50555A"
	}
}

// Presentation override only: preserve the generated map, sign pairs,
// glyphs and the original dark-terminal colors.
func (m Model) townMapStyle(g townGlyph) lipgloss.Style {
	if m.LightBackground && g.r == '@' {
		return m.themeStyles().Party
	}
	if m.Theme.normalized() == ThemeDarkFantasy {
		s := m.townThemeStyles()
		switch {
		case g.r == '@':
			return m.themeStyles().Party
		case g.bg == 220 && g.fg == 16:
			return s.SignSelected
		case g.bg == 238 && g.fg == 255:
			return s.SignNormal
		case g.bg == 238 && g.fg == 244:
			return s.SignPlaque
		}
	}
	if m.LightBackground && g.bg == 0 && g.fg != 0 {
		return townStyle(g).Foreground(lightTownInk(g.fg))
	}
	return townStyle(g)
}
