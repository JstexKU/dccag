package main

import (
	"fmt"
	"strings"
)

// SymbolProfile is independent of the color profile and language. The zero
// value preserves the original Unicode graphics in old models and fixtures.
type SymbolProfile string

const (
	SymbolUnicode SymbolProfile = "unicode"
	SymbolASCII SymbolProfile = "ascii"
)

func (p SymbolProfile) normalized() SymbolProfile {
	if p == SymbolASCII {
		return SymbolASCII
	}
	return SymbolUnicode
}

func parseSymbolProfile(s string) (SymbolProfile, error) {
	switch SymbolProfile(s) {
	case SymbolUnicode, SymbolASCII:
		return SymbolProfile(s), nil
	default:
		return SymbolUnicode, fmt.Errorf("invalid -symbols %q: use unicode or ascii", s)
	}
}

func (m Model) symbolRune(unicode, ascii rune) rune {
	if m.Symbols.normalized() == SymbolASCII {
		return ascii
	}
	return unicode
}

// Reserve the dense silhouette for non-walkable cells and the sparse
// dot for walkable terrain. Biome-specific motifs will be decorative
// overlays rather than a different meaning of the passage glyph.
func (m Model) dungeonWallSymbol() rune {
	return m.symbolRune('▒', '#')
}

func (m Model) dungeonFloorSymbol(_ BiomeConfig) rune {
	return m.symbolRune('·', '.')
}

func (m Model) dungeonMonsterSymbol(g rune) rune {
	if m.Symbols.normalized() == SymbolASCII && (g < 32 || g > 126) {
		return 'M'
	}
	return g
}

// Reserved ASCII markers work in every color and symbol profile.
// At 1x each threat state has its own cell. At 2x the extra column
// retains the ordinary monster letter or the boss class.
func (m Model) dungeonPackMarker(pack *MonsterPack, first *Monster, scale int) string {
	glyph := string(m.dungeonMonsterSymbol(first.Glyph))
	kind := ""
	if pack.IsBoss {
		kind = "Q"
	} else if pack.IsMiniBoss {
		kind = "B"
	}
	if pack.Chasing {
		if scale == 2 {
			if kind != "" {
				return kind + "!"
			}
			return glyph + "!"
		}
		switch kind {
		case "Q":
			return "Z"
		case "B":
			return "H"
		default:
			return "!"
		}
	}
	if kind != "" {
		return kind
	}
	return glyph
}

// Keep town coordinates, collision flags and sign text intact. Substitute
// graphical runes only at the rendering boundary, before writing style runs.
func (m Model) townDisplaySymbol(g rune) rune {
	if m.Symbols.normalized() != SymbolASCII {
		return g
	}
	switch g {
	case '▄', '█', '▀':
		return '#'
	case '║', '│':
		return '|'
	case '═', '─':
		return '-'
	case '╚', '╝', '╔', '╗', '┼':
		return '+'
	case '◘', '□':
		return 'O'
	case '▥':
		return 'D'
	case '╧', '╠', '╣', '╡', '╞', '└', '┘', '┌', '┐', '┴', '┬':
		return '+'
	case '▓':
		return '#'
	case '▒':
		return ':'
	case '░', '·', '▪':
		return '.'
	case '∙':
		return ','
	case '▫':
		return ':'
	case '◉':
		return 'O'
	case '†':
		return '!'
	case '▲':
		return '^'
	case '▼':
		return 'v'
	case '≈':
		return '~'
	case '♣':
		return 'Y'
	case '…':
		return '.'
	default:
		return g
	}
}

func (m *Model) toggleSymbols() {
	if m.Symbols.normalized() == SymbolASCII {
		m.Symbols = SymbolUnicode
	} else {
		m.Symbols = SymbolASCII
	}
}

func (m Model) symbolHint() string {
	key := "symbols.unicode"
	if m.Symbols.normalized() == SymbolASCII {
		key = "symbols.ascii"
	}
	return m.themeStyles().StatText.Render(T(m.Lang, "menu.symbols", T(m.Lang, key)))
}

// Explicit inventory of UI graphic symbols and typographic punctuation.
// ASCII substitutes occupy exactly the same cells as the original grapheme.
// This is applied only at View's output boundary, never to game data or
// localized letters. Known map graphics already have context-specific
// substitutions in renderMap/renderTownMap.
var graphicSymbolPairs = [][2]string{
	{"─", "-"}, {"━", "-"}, {"═", "="}, {"┄", "-"},
	{"│", "|"}, {"┃", "|"}, {"║", "|"},
	{"╭", "+"}, {"╮", "+"}, {"╰", "+"}, {"╯", "+"},
	{"┌", "+"}, {"┐", "+"}, {"└", "+"}, {"┘", "+"},
	{"╔", "+"}, {"╗", "+"}, {"╚", "+"}, {"╝", "+"},
	{"├", "+"}, {"┤", "+"}, {"┬", "+"}, {"┴", "+"}, {"┼", "+"},
	{"╠", "+"}, {"╣", "+"}, {"╦", "+"}, {"╩", "+"}, {"╬", "+"},
	{"█", "#"}, {"▓", "#"}, {"▒", ":"}, {"░", "."},
	{"▄", "#"}, {"▀", "#"}, {"◘", "O"},
	{"▲", "^"}, {"▼", "v"}, {"▶", ">"}, {"►", ">"}, {"◀", "<"}, {"◄", "<"},
	{"↑", "^"}, {"↓", "v"}, {"←", "<"}, {"→", ">"},
	{"·", "."}, {"•", "*"}, {"…", "."}, {"—", "-"}, {"–", "-"}, {"−", "-"},
	{"×", "x"}, {"«", "\""}, {"»", "\""}, {"§", "L"},
	{"≈", "~"}, {"◊", ":"}, {"♣", "Y"}, {"≡", "="}, {"†", "+"}, {"¤", ":"},
	{"★", "*"}, {"✓", "+"}, {"⚠", "!"}, {"⚔", "S"}, {"🛡", "D"}, {"🪖", "H"}, {"🥾", "B"},
	{"💤", "z"}, {"⏳", "t"}, {"☣", "P"}, {"❄", "I"}, {"👁", "E"},
	{"🗡", "S"}, {"🔮", "M"}, {"✨", "*"}, {"📚", "L"}, {"👑", "K"},
	{"🎒", "B"}, {"🏛", "C"}, {"⚒", "F"}, {"🍻", "T"}, {"🏰", "C"},
	{"💰", "$"}, {"📜", "L"}, {"⚖", "="}, {"⛪", "+"}, {"🧪", "V"},
	{"⚙", "G"}, {"📦", "B"}, {"🛒", "$"}, {"🎖", "*"}, {"🕳", "O"},
	{"📖", "L"}, {"☠", "X"}, {"👤", "H"}, {"🏚", "H"}, {"🤝", "+"},
	{"⚗", "V"}, {"💀", "X"}, {"💨", "~"}, {"🕊", "+"}, {"💥", "!"},
	{"👊", "F"}, {"✋", "H"}, {"🧘", "M"}, {"🕸", "W"}, {"🏹", "A"},
	{"🎯", "O"}, {"🎶", "N"}, {"🪕", "N"}, {"🎵", "N"}, {"🔥", "F"},
	{"⚡", "Z"}, {"🩸", "B"}, {"🏃", "R"}, {"⭐", "*"}, {"🌟", "*"},
	{"🎁", "G"}, {"💔", "!"}, {"💧", "~"}, {"🗝", "K"}, {"🪨", "#"},
	{"🌿", "Y"}, {"🗿", "M"}, {"🔨", "F"}, {"🚪", "D"}, {"🎮", "G"},
	{"🤖", "A"}, {"⛺", "T"}, {"🛏", "Z"}, {"💢", "!"}, {"🌑", "O"},
	{"🟢", "G"}, {"🔵", "B"}, {"🟣", "P"},
}

func newGraphicSymbolReplacer() *strings.Replacer {
	var pairs []string
	for _, pair := range graphicSymbolPairs {
		// Match presentation selectors before the bare symbol so a
		// two-cell emoji variant is not left with a stray selector.
		for _, suffix := range []string{"\ufe0f", "\ufe0e", ""} {
			glyph := pair[0] + suffix
			pairs = append(pairs, glyph, padRight(pair[1], terminalCellWidth(glyph)))
		}
	}
	return strings.NewReplacer(pairs...)
}

var asciiGraphicSymbols = newGraphicSymbolReplacer()

func (m Model) applySymbolProfile(frame string) string {
	if m.Symbols.normalized() == SymbolASCII {
		return asciiGraphicSymbols.Replace(frame)
	}
	return frame
}
