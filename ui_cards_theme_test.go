package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestPartyCardThemesPreserveContentAndGeometry(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	h := m.Party[0]
	h.HP = max(1, h.MaxHP/2)
	h.MP = h.MaxMP/2
	h.Stress = 150
	h.PoisonTurns = 2
	h.IsLeader = true
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, size := range []struct {
			width int
			mode CardMode
		}{{40, CardWide}, {30, CardMedium}, {20, CardCompact}} {
			for _, state := range []string{"normal", "active", "downed", "dead"} {
				h.IsDowned, h.IsDead = state == "downed", state == "dead"
				m.Combat = nil
				if state == "active" {
					m.Combat = &ActiveCombat{TurnQueue: []TurnOrderEntry{{Type: CombatantHero, HeroRef: h}}}
				}
				m.Theme = ThemeClassic
				a := m.renderHeroCard(h, size.width, size.mode)
				m.Theme = ThemeDarkFantasy
				b := m.renderHeroCard(h, size.width, size.mode)
				if stripANSI(a) != stripANSI(b) ||
					lipgloss.Width(a) != lipgloss.Width(b) ||
					lipgloss.Height(a) != lipgloss.Height(b) {
					t.Errorf("card content or dimensions changed: %s %v %s", lang, size, state)
				}
				if lipgloss.Height(b) != cardOuterHeight(size.mode) {
					t.Errorf("unexpected card height: %s %v %s", lang, size, state)
				}
			}
			m.Theme = ThemeClassic
			a := m.renderPartyBanner(size.width, size.mode)
			m.Theme = ThemeDarkFantasy
			b := m.renderPartyBanner(size.width, size.mode)
			if stripANSI(a) != stripANSI(b) || lipgloss.Width(a) != lipgloss.Width(b) || lipgloss.Height(a) != lipgloss.Height(b) {
				t.Errorf("party banner changed content or dimensions: %s %v", lang, size)
			}
		}
	}
}

func TestCardThemeColorsAndStates(t *testing.T) {
	for _, theme := range []struct {
		id ThemeID
		p ThemePalette
	}{{ThemeClassic, classicPalette()}, {ThemeDarkFantasy, darkFantasyPalette()}} {
		m := Model{TerminalState: TerminalState{Theme: theme.id}}
		s := m.themeStyles()
		if s.HPColor != theme.p.Heal || s.MPColor != theme.p.Fount ||
			s.StressColor != theme.p.Stress || s.DangerColor != theme.p.Danger ||
			s.BarEmpty != theme.p.BarEmpty || s.StatText.GetForeground() != theme.p.StatText {
			t.Errorf("%s: incorrect resource colors", theme.id)
		}
		if s.HeroCard.GetBorderTopForeground() != theme.p.CardBorder ||
			s.HeroActive.GetBorderTopForeground() != theme.p.FocusBorder ||
			s.HeroDead.GetBorderTopForeground() != theme.p.DeadBorder ||
			s.HeroDowned.GetBorderTopForeground() != theme.p.DownedBorder {
			t.Errorf("%s: incorrect state border colors", theme.id)
		}
		h := &Hero{PoisonTurns: 2}
		if got := stripANSI(buffBadgeThemed(h, s)); !strings.Contains(got, "☣") {
			t.Errorf("%s: status symbol lost: %q", theme.id, got)
		}
	}
}
