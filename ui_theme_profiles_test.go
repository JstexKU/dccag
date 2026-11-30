package main

import (
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Check every semantic role, not just the title. Independent renderers avoid
// mutating the application's default renderer or other tests' color profile.
func TestSemanticColorsAcrossProfiles(t *testing.T) {
	for _, theme := range []struct {
		name string
		palette ThemePalette
	}{
		{"classic", classicPalette()},
		{"dark-fantasy", darkFantasyPalette()},
		{"classic-light", lightClassicPalette()},
		{"dark-fantasy-light", lightDarkFantasyPalette()},
	} {
		for _, profile := range []struct {
			name string
			value termenv.Profile
		}{
			{"truecolor", termenv.TrueColor},
			{"ansi256", termenv.ANSI256},
			{"ansi16", termenv.ANSI},
			{"no-color", termenv.Ascii},
		} {
			t.Run(theme.name+"/"+profile.name, func(t *testing.T) {
				r := lipgloss.NewRenderer(io.Discard)
				r.SetColorProfile(profile.value)
				p := reflect.ValueOf(theme.palette)
				const sample = "HP 12/35 | Герой"
				for i := 0; i < p.NumField(); i++ {
					role := p.Type().Field(i).Name
					color := p.Field(i).Interface().(lipgloss.Color)
					if color == "" {
						t.Errorf("%s: empty semantic color", role)
						continue
					}
					frame := r.NewStyle().Foreground(color).Bold(true).Render(sample)
					if stripANSI(frame) != sample || lipgloss.Width(frame) != lipgloss.Width(sample) {
						t.Errorf("%s: profile changed visible text", role)
					}
					assertThemeSGR(t, role, frame, profile.value)
				}
				panel := r.NewStyle().BorderStyle(lipgloss.RoundedBorder()).
					BorderForeground(theme.palette.CardBorder).Padding(0, 1).Render(sample)
				plain := lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).
					Padding(0, 1).Render(sample)
				if stripANSI(panel) != stripANSI(plain) ||
					lipgloss.Width(panel) != lipgloss.Width(plain) ||
					lipgloss.Height(panel) != lipgloss.Height(plain) {
					t.Fatal("color profile changed panel geometry")
				}
				assertThemeSGR(t, "panel", panel, profile.value)
			})
		}
	}
}

// Detect extended-color SGR escapes in unsupported profiles without assuming
// the exact palette index selected by Lip Gloss/termenv.
func assertThemeSGR(t *testing.T, role, frame string, profile termenv.Profile) {
	t.Helper()
	if profile == termenv.Ascii {
		if strings.Contains(frame, "\x1b") {
			t.Errorf("%s: no-color profile emitted escapes", role)
		}
		return
	}
	if !strings.Contains(frame, "\x1b[") {
		t.Errorf("%s: colored profile emitted no SGR", role)
		return
	}
	for _, seq := range strings.Split(frame, "\x1b[")[1:] {
		end := strings.IndexByte(seq, 'm')
		if end < 0 {
			t.Errorf("%s: incomplete SGR", role)
			continue
		}
		params := strings.Split(seq[:end], ";")
		for i := 0; i+1 < len(params); i++ {
			if params[i] != "38" && params[i] != "48" {
				continue
			}
			if profile == termenv.ANSI ||
				(profile == termenv.ANSI256 && params[i+1] == "2") {
				t.Errorf("%s: unsupported extended color SGR %q in profile %v", role, seq[:end], profile)
			}
			// Skip the extended-color payload; RGB channels or palette
			// indexes can themselves have the numeric value 38 or 48.
			switch params[i+1] {
			case "2":
				i += 4
			case "5":
				i += 2
			}
		}
	}
}

// Reference contrast is a design regression test, not a claim about the
// user's actual background or custom ANSI-16/256 palette.
func TestDarkFantasyReferenceContrast(t *testing.T) {
	p := reflect.ValueOf(darkFantasyPalette())
	for _, background := range []string{"#111416", "#1B2021"} {
		for i := 0; i < p.NumField(); i++ {
			role := p.Type().Field(i).Name
			color := string(p.Field(i).Interface().(lipgloss.Color))
			minimum := 4.5
			if strings.HasSuffix(role, "Border") || role == "BarEmpty" {
				minimum = 3.0
			}
			got := referenceContrast(t, color, background)
			if got < minimum {
				t.Errorf("%s against %s: %.2f < %.1f", role, background, got, minimum)
			}
		}
	}
}

func referenceContrast(t *testing.T, a, b string) float64 {
	t.Helper()
	luminance := func(hex string) float64 {
		if len(hex) != 7 || hex[0] != '#' {
			t.Fatal(fmt.Sprintf("expected RGB hex color, got %q", hex))
		}
		var channels [3]float64
		for i := range channels {
			v, err := strconv.ParseUint(hex[1+i*2:3+i*2], 16, 8)
			if err != nil {
				t.Fatal(err)
			}
			c := float64(v) / 255
			if c <= 0.04045 {
				channels[i] = c / 12.92
			} else {
				channels[i] = math.Pow((c+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*channels[0] + 0.7152*channels[1] + 0.0722*channels[2]
	}
	x, y := luminance(a), luminance(b)
	return (math.Max(x, y)+0.05)/(math.Min(x, y)+0.05)
}

func TestLightBackgroundReferenceContrast(t *testing.T) {
	for _, palette := range []struct {
		name string
		value ThemePalette
	}{
		{"classic", lightClassicPalette()},
		{"dark-fantasy", lightDarkFantasyPalette()},
	} {
		p := reflect.ValueOf(palette.value)
		for _, background := range []string{"#F5F3EA", "#FFFFFF"} {
			for i := 0; i < p.NumField(); i++ {
				role := p.Type().Field(i).Name
				color := string(p.Field(i).Interface().(lipgloss.Color))
				minimum := 4.5
				if strings.HasSuffix(role, "Border") || role == "BarEmpty" {
					minimum = 3.0
				}
				if got := referenceContrast(t, color, background); got < minimum {
					t.Errorf("%s %s against %s: %.2f < %.1f", palette.name, role, background, got, minimum)
				}
			}
		}
	}
}

func TestTerminalBackgroundSelection(t *testing.T) {
	for _, tc := range []struct {
		mode string
		detectedDark, want, invalid bool
		calls int
	}{
		{"auto", true, false, false, 1},
		{"auto", false, true, false, 1},
		{"dark", false, false, false, 0},
		{"light", true, true, false, 0},
		{"unknown", false, false, true, 0},
	} {
		calls := 0
		got, err := resolveLightBackground(tc.mode, func() bool {
			calls++
			return tc.detectedDark
		})
		if got != tc.want || (err != nil) != tc.invalid || calls != tc.calls {
			t.Fatalf("%+v: got %v, %v, %d calls", tc, got, err, calls)
		}
	}
	for _, tc := range []struct {
		theme ThemeID
		palette ThemePalette
	}{
		{ThemeClassic, lightClassicPalette()},
		{ThemeDarkFantasy, lightDarkFantasyPalette()},
	} {
		m := Model{TerminalState: TerminalState{Theme: tc.theme, LightBackground: true}}
		if m.themeStyles().Subtle.GetForeground() != tc.palette.Subtle ||
			m.themeStyles().HPColor != tc.palette.Heal ||
			m.themeStyles().LogBorder != tc.palette.LogBorder ||
			m.townThemeStyles().RowText.GetForeground() != tc.palette.StatText {
			t.Fatalf("%s: wrong light palette selected", tc.theme)
		}
		restarted := m.TerminalState.terminalStateForRestart(Point{})
		if !restarted.LightBackground || restarted.Theme != tc.theme {
			t.Fatalf("%s: restart lost presentation preference", tc.theme)
		}
		light := m.townThemeStyles()
		m.LightBackground = false
		dark := m.townThemeStyles()
		if light.ActionSelected.GetForeground() != dark.ActionSelected.GetForeground() ||
			light.ActionSelected.GetBackground() != dark.ActionSelected.GetBackground() ||
			light.SignNormal.GetForeground() != dark.SignNormal.GetForeground() ||
			light.SignNormal.GetBackground() != dark.SignNormal.GetBackground() ||
			light.AutoTag.GetForeground() != dark.AutoTag.GetForeground() ||
			light.AutoTag.GetBackground() != dark.AutoTag.GetBackground() {
			t.Fatalf("%s: existing local contrast pairs changed", tc.theme)
		}
	}
}
