package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// The first step covers complete, balanced SGR strings produced by the UI.
// The remaining Unicode and layout migrations belong to UX-003.02–004.
func TestTruncateStyledLineSGR(t *testing.T) {
	sgr := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	for _, codes := range []string{"", "\x1b[31m", "\x1b[38;5;196m", "\x1b[38;2;215;121;109m"} {
		input := "Опасность: Чумная крыса"
		if codes != "" {
			input = codes + "Опасность" + "\x1b[0m" + ": Чумная крыса"
		}
		for width := 0; width <= 26; width++ {
			got := truncateStyledLine(input, width)
			want := ansi.Truncate("Опасность: Чумная крыса", width, "…")
			if width == 0 {
				want = ""
			}
			if !utf8.ValidString(got) || ansi.Strip(got) != want || ansi.StringWidth(got) > width {
				t.Errorf("width=%d input=%q got=%q want=%q", width, input, got, want)
			}
			if strings.Contains(sgr.ReplaceAllString(got, ""), "\x1b") {
				t.Errorf("width=%d incomplete SGR: %q", width, got)
			}
			if width > 1 && width < 9 && codes != "" {
				if !strings.Contains(got, codes) || !strings.Contains(got, "\x1b[0m") {
					t.Errorf("width=%d missing color/reset: %q", width, got)
				}
			}
		}
	}
}

// VIS-001: recreate the audit's first encounter using the real simulation,
// then resize to the portrait layout. Both themes and all profiles must show
// the same visible enemy strip, including the first selected enemy's HP.
func TestVIS001EnemyStripAcrossThemesAndProfiles(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.State, m.Lang, m.AutoMode = StatePlaying, LangRU, false
	m.TermWidth, m.TermHeight = 120, 40
	for steps := 0; steps < 10000 && m.Combat == nil && m.State == StatePlaying; steps++ {
		m.advancePausedStep()
	}
	if m.Combat == nil {
		t.Fatal("seed 42 did not reach the first encounter")
	}
	m.ManualMode = true
	target := m.Combat.Pack.GetFirstLiving()
	if target == nil || target.Type != MobRat {
		t.Fatal("expected first rat encounter from visual audit")
	}
	m.Combat.Focus = target
	if m.pickTarget() != target {
		t.Fatal("expected first selected target")
	}
	hp := fmt.Sprintf("%d/%d", target.HP, target.MaxHP)
	wantTarget := "▶" + m.monsterName(target) + " " + hp
	wantStripTarget := fmt.Sprintf("▶E%d:%s", m.combatEnemyNumber(target), hp)

	resized, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 80})
	m = resized.(Model)
	if m.TermWidth != 60 || m.TermHeight != 80 || m.pickTarget() != target {
		t.Fatal("resize changed selected target or dimensions")
	}
	const width = 58
	renderer := lipgloss.DefaultRenderer()
	old := renderer.ColorProfile()
	t.Cleanup(func() { renderer.SetColorProfile(old) })

	var baseline string
	before := fingerprint(m)
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		renderer.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m.Theme = theme
			strip := m.renderEnemyStrip(width)
			visible := ansi.Strip(strip)
			if baseline == "" {
				baseline = visible
			}
			if visible != baseline || !strings.Contains(visible, wantStripTarget) || ansi.StringWidth(strip) > width {
				t.Errorf("%v/%s: strip=%q want full target %q and baseline %q", profile, theme, visible, wantStripTarget, baseline)
			}
			assertThemeSGR(t, "enemy strip", strip, profile)
			frame := m.View()
			if !strings.Contains(ansi.Strip(frame), wantTarget) {
				t.Errorf("%v/%s: portrait view lost selected target HP", profile, theme)
			}
			if m.pickTarget() != target || fingerprint(m) != before {
				t.Fatal("rendering changed combat state")
			}
		}
	}
}
