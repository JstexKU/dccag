package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestGraphicSubstitutionsKeepCells(t *testing.T) {
	for _, pair := range graphicSymbolPairs {
		for _, suffix := range []string{"", "\ufe0f", "\ufe0e"} {
			glyph := pair[0]+suffix
			input := "\x1b[38;2;215;121;109m"+glyph+"\x1b[0m"
			got := asciiGraphicSymbols.Replace(input)
			if terminalCellWidth(input) != terminalCellWidth(got) || !strings.HasPrefix(got, "\x1b[38;2;215;121;109m") || !strings.HasSuffix(got, "\x1b[0m") {
				t.Errorf("width or color changed for %q: %q", glyph, got)
			}
			for _, c := range stripANSI(got) {
				if c > 127 {
					t.Errorf("non-ASCII substitute for %q: %q", glyph, got)
				}
			}
		}
	}
	const name = "Герой Ўладзіслаў 漢字 José e\u0301"
	if got := asciiGraphicSymbols.Replace(name); got != name {
		t.Fatalf("localized letters or name changed: %q", got)
	}
}

func TestSymbolsMenuToggle(t *testing.T) {
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	before := fingerprint(m)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	chosen := next.(Model)
	if cmd != nil || chosen.Symbols != SymbolASCII || m.Symbols.normalized() != SymbolUnicode ||
		fingerprint(chosen) != before || chosen.MenuCountdown != m.MenuCountdown || chosen.MenuGen != m.MenuGen {
		t.Fatal("symbol toggle changed expedition or timer")
	}
	for _, lang := range SupportedLanguages {
		chosen.Lang = lang
		for _, size := range [][2]int{{140, 46}, {90, 30}, {50, 22}} {
			chosen.TermWidth, chosen.TermHeight = size[0], size[1]
			if !strings.Contains(stripANSI(chosen.View()), T(lang, "menu.symbols", T(lang, "symbols.ascii"))) {
				t.Errorf("%s %v: symbol hint missing", lang, size)
			}
		}
	}
	next, cmd = chosen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if cmd != nil || next.(Model).Symbols != SymbolUnicode {
		t.Fatal("second toggle did not restore Unicode")
	}
}

// Inspect visible output: localized letters and marks are allowed, graphical
// Unicode symbols and box/punctuation characters are not. The known UI
// inventory must be extended when introducing a new graphic.
func assertASCIIGraphics(t *testing.T, label, frame string) {
	t.Helper()
	for _, c := range stripANSI(frame) {
		if c > 127 && (unicode.IsSymbol(c) || unicode.IsPunct(c) || c == '\ufe0f' || c == '\ufe0e') {
			t.Errorf("%s: unhandled graphical rune %q", label, c)
			return
		}
	}
}

func TestASCIISymbolViews(t *testing.T) {
	sgr := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	t.Cleanup(func(){ r.SetColorProfile(old) })
	for _, profile := range []termenv.Profile{termenv.Ascii, termenv.ANSI, termenv.ANSI256, termenv.TrueColor} {
		r.SetColorProfile(profile)
		for _, theme := range []ThemeID{ThemeClassic, ThemeDarkFantasy} {
			for _, lang := range SupportedLanguages {
				for _, scenario := range []string{"menu", "dungeon", "combat", "town", "character", "armory", "creator", "codex", "library", "tactics", "stats", "defeat"} {
					fixture := "dungeon"
					if scenario == "combat" || scenario == "town" {
						fixture = scenario
					}
					m := benchmarkViewModel(t, fixture, 120, 40)
					m.Theme, m.Lang = theme, lang
					switch scenario {
					case "menu": m.State = StateMenu
					case "character": m.State = StateCharacter
					case "armory": m.State = StateArmory
					case "creator": m.openCreator()
					case "codex": m.State = StateInfoBook
					case "library": m.State = StateLibrary
					case "tactics": m.State = StateTactics
					case "stats": m.State = StateStatsManual
					case "defeat": m.State = StateDefeat
					}
					for _, size := range [][2]int{{40, 24}, {60, 30}, {80, 24}, {100, 35}, {120, 40}, {160, 50}, {240, 65}, {60, 80}} {
						m.TermWidth, m.TermHeight = size[0], size[1]
						before := fingerprint(m)
						label := fmt.Sprintf("%v/%s/%s/%s/%v", profile, theme, lang, scenario, size)
						m.Symbols = SymbolUnicode
						unicodeFrame := m.View()
						m.Symbols = SymbolASCII
						raw := m.renderFrame()
						frame := m.View()
						if strings.TrimSpace(stripANSI(frame)) == "" || !utf8.ValidString(frame) || !utf8.ValidString(unicodeFrame) {
							t.Errorf("%s: empty or invalid UTF-8 frame", label)
						}
						if lipgloss.Width(raw) != lipgloss.Width(frame) || lipgloss.Height(raw) != lipgloss.Height(frame) {
							t.Errorf("%s: symbol substitution resized frame", label)
						}
						rawLines, lines := strings.Split(raw, "\n"), strings.Split(frame, "\n")
						if len(rawLines) == len(lines) {
							for i, line := range lines {
								if terminalCellWidth(line) != terminalCellWidth(rawLines[i]) {
									t.Errorf("%s: substitution changed row %d width", label, i)
								}
							}
						}
						if strings.Join(sgr.FindAllString(raw, -1), "") != strings.Join(sgr.FindAllString(frame, -1), "") {
							t.Errorf("%s: substitution changed SGR", label)
						}
						assertASCIIGraphics(t, label, frame)
						assertThemeSGR(t, label, frame, profile)
						assertThemeSGR(t, label, unicodeFrame, profile)
						if fingerprint(m) != before {
							t.Fatal("view changed expedition")
						}
					}
				}
			}
		}
	}
}

func TestASCIISymbolTownServices(t *testing.T) {
	for _, lang := range SupportedLanguages {
		for _, phase := range allTownPhases {
			m := townCardModel(t, lang, phase)
			m.Symbols = SymbolASCII
			frame := m.View()
			assertASCIIGraphics(t, "town service", frame)
		}
	}
}
