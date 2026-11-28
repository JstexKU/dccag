package main

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestTownThemesPreserveCards(t *testing.T) {
	for _, lang := range SupportedLanguages {
		for _, phase := range allTownPhases {
			for _, size := range [][2]int{{110, 40}, {64, 24}} {
				for _, manual := range []bool{false, true} {
					m := townCardModel(t, lang, phase)
					m.ManualMode = manual
					m.Theme = ThemeClassic
					before := fingerprint(*m)
					a := m.renderTownHub(size[0], size[1])
					m.Theme = ThemeDarkFantasy
					b := m.renderTownHub(size[0], size[1])
					if stripANSI(a) != stripANSI(b) || lipgloss.Width(a) != lipgloss.Width(b) ||
						lipgloss.Height(a) != lipgloss.Height(b) {
						t.Errorf("town card content/geometry changed: %s phase=%v size=%v manual=%v", lang, phase, size, manual)
					}
					if fingerprint(*m) != before {
						t.Fatal("town render mutated expedition")
					}
				}
			}
		}
	}
}

func TestTownMapThemePreservesGeometry(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.InTown, m.TownWalking = true, true
	m.TownPos = m.Town.Buildings[m.Town.Gate].Front
	for _, lang := range SupportedLanguages {
		m.Lang = lang
		for _, manual := range []bool{false, true} {
			m.ManualMode = manual
			for _, size := range [][2]int{{90, 44}, {64, 24}, {110, 50}} {
				m.Theme = ThemeClassic
				a := m.renderTownMap(size[0], size[1])
				m.Theme = ThemeDarkFantasy
				b := m.renderTownMap(size[0], size[1])
				if stripANSI(a) != stripANSI(b) || lipgloss.Width(a) != lipgloss.Width(b) ||
					lipgloss.Height(a) != lipgloss.Height(b) {
					t.Errorf("town map changed: %s size=%v manual=%v", lang, size, manual)
				}
			}
		}
	}
}

func TestDarkTownLocalContrast(t *testing.T) {
	s := newTownThemeStyles(true)
	for name, style := range map[string]lipgloss.Style{
		"autopilot": s.AutoTag, "action": s.ActionSelected,
		"target sign": s.SignSelected, "sign": s.SignNormal, "plaque": s.SignPlaque,
	} {
		fg, ok := style.GetForeground().(lipgloss.Color)
		bg, bgOK := style.GetBackground().(lipgloss.Color)
		if !ok || !bgOK {
			t.Fatalf("%s: missing explicit color pair", name)
		}
		if got := referenceContrast(t, string(fg), string(bg)); got < 4.5 {
			t.Errorf("%s: contrast %.2f below 4.5", name, got)
		}
	}
}
