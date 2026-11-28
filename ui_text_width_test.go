package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestTerminalCellWidth(t *testing.T) {
	cases := []struct {
		name string
		text string
		want int
	}{
		{"empty", "", 0},
		{"english", "Hero", 4},
		{"russian", "Герой", 5},
		{"belarusian", "Ўзровень", 8},
		{"cjk", "漢字", 4},
		{"mixed", "A漢Б", 4},
		{"decomposed accent", "e\u0301", 1},
		{"precomposed accent", "é", 1},
		{"cyrillic combining", "и\u0306", 1},
		{"emoji variation selector", "⚔️", 2},
		{"emoji ZWJ", "👩‍🚀", 2},
		{"emoji skin tone", "👍🏽", 2},
		{"flag", "🇪🇪", 2},
		{"mixed graphemes", "e\u0301漢👩‍🚀", 5},
		{"spaces", " A ", 3},
	}
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func() { r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			m := Model{}
			m.Theme = theme
			for _, tc := range cases {
				for _, s := range []string{tc.text, m.themeStyles().Danger.Render(tc.text)} {
					if got := terminalCellWidth(s); got != tc.want {
						t.Errorf("%v/%s/%s: width=%d want=%d for %q", profile, theme, tc.name, got, tc.want, s)
					}
					if got := lipgloss.Width(s); got != terminalCellWidth(s) {
						t.Errorf("%v/%s/%s: width disagrees with Lip Gloss: %d", profile, theme, tc.name, got)
					}
					for _, width := range []int{-1, 0, tc.want, tc.want + 1, tc.want + 5} {
						want := s + strings.Repeat(" ", max(0, width-tc.want))
						got := padRight(s, width)
						if got != want || terminalCellWidth(got) != max(tc.want, width) {
							t.Errorf("%v/%s/%s: padRight(%q, %d) = %q want %q", profile, theme, tc.name, s, width, got, want)
						}
					}
				}
			}
		}
	}
}

func TestTerminalCellWidthIgnoresSGR(t *testing.T) {
	for _, s := range []string{
		"\x1b[31m漢\x1b[0m",
		"\x1b[1;38;5;196m漢\x1b[0m",
		"\x1b[38;2;215;121;109m漢\x1b[0m",
	} {
		if terminalCellWidth(s) != 2 || padRight(s, 4) != s+"  " {
			t.Errorf("SGR changed width or padding: %q", s)
		}
	}
}

func TestWordWrapUsesTerminalCells(t *testing.T) {
	for _, tc := range []struct {
		text string
		width int
		want []string
	}{
		{"ab ⚔️ cd", 5, []string{"ab ⚔️", "cd"}},
		{"abc ⚔️ z", 5, []string{"abc", "⚔️ z"}},
		{"漢字 Б", 5, []string{"漢字", "Б"}},
		{"e\u0301 👩‍🚀 a", 4, []string{"e\u0301 👩‍🚀", "a"}},
		{"Ўжо тут", 7, []string{"Ўжо тут"}},
	} {
		got := wordWrap(tc.text, tc.width)
		if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
			t.Errorf("wordWrap(%q, %d) = %q want %q", tc.text, tc.width, got, tc.want)
		}
		for _, line := range got {
			if terminalCellWidth(line) > tc.width {
				t.Errorf("line %q exceeds width %d", line, tc.width)
			}
		}
	}
}
