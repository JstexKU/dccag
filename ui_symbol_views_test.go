package main

import (
	"strings"
	"testing"
	"unicode"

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
					before := fingerprint(m)
					m.Symbols = SymbolASCII
					raw := m.renderFrame()
					frame := m.View()
					if strings.TrimSpace(stripANSI(frame)) == "" || lipgloss.Width(raw) != lipgloss.Width(frame) || lipgloss.Height(raw) != lipgloss.Height(frame) {
						t.Errorf("%s: empty or resized frame", scenario)
					}
					assertASCIIGraphics(t, scenario, frame)
					assertThemeSGR(t, scenario, frame, profile)
					if fingerprint(m) != before {
						t.Fatal("view changed expedition")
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
