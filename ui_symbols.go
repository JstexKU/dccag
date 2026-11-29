package main

import "fmt"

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

// Terrain uses distinct single-cell ASCII punctuation, independent of the
// object's glyphs and the existing ASCII monster letters. Do not edit the
// biome table: it is shared with the simulation.
func (m Model) dungeonFloorSymbol(b BiomeConfig) rune {
	if m.Symbols.normalized() != SymbolASCII {
		return b.FloorRune
	}
	switch b.FloorRune {
	case '·':
		return '.'
	case '~':
		return '-'
	case '≈':
		return '^'
	case '◊':
		return ':'
	case '♣':
		return ';'
	case '§':
		return '%'
	case '≡':
		return '='
	case '•':
		return ','
	case '†':
		return '+'
	case '¤':
		return '`'
	case '×':
		return '!'
	default:
		return '.'
	}
}

func (m Model) dungeonMonsterSymbol(g rune) rune {
	if m.Symbols.normalized() == SymbolASCII && (g < 32 || g > 126) {
		return 'M'
	}
	return g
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
	case '◘':
		return 'O'
	case '▓':
		return '#'
	case '▒':
		return ':'
	case '░', '·':
		return '.'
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
