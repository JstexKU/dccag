package main

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

func TestTextTruncationGraphemeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		input string
		width int
		want string
	}{
		{"", 4, ""},
		{"abc", -1, ""},
		{"abc", 0, ""},
		{"abc", 1, "…"},
		{"Герой", 4, "Гер…"},
		{"漢字A", 2, "…"},
		{"漢字A", 3, "漢…"},
		{"漢字A", 4, "漢…"},
		{"漢字A", 5, "漢字A"},
		{"e\u0301XYZ", 2, "e\u0301…"},
		{"👩‍🚀abc", 3, "👩‍🚀…"},
		{"⚔️abc", 3, "⚔️…"},
		{"👍🏽abc", 3, "👍🏽…"},
		{"🇪🇪abc", 3, "🇪🇪…"},
	} {
		for _, code := range []string{"", "\x1b[31m", "\x1b[38;5;196m", "\x1b[38;2;215;121;109m"} {
			s := tc.input
			if code != "" {
				s = code + s + "\x1b[0m"
			}
			got := shortenItemName(s, tc.width)
			if ansi.Strip(got) != tc.want || !utf8.ValidString(got) || terminalCellWidth(got) > max(0, tc.width) {
				t.Errorf("shorten(%q, %d) = %q; want %q", s, tc.width, got, tc.want)
			}
			if plain := truncatePlain(s, tc.width); plain != tc.want {
				t.Errorf("plain(%q, %d) = %q; want %q", s, tc.width, plain, tc.want)
			}
			fitted := padRightTruncate(s, tc.width)
			wantPadded := tc.want + strings.Repeat(" ", max(0, tc.width-terminalCellWidth(tc.want)))
			if ansi.Strip(fitted) != wantPadded || terminalCellWidth(fitted) != max(0, tc.width) {
				t.Errorf("fit(%q, %d) = %q; want %q", s, tc.width, fitted, wantPadded)
			}
			if tc.width > 0 && code != "" && tc.input != "" && (!strings.Contains(got, code) || !strings.Contains(got, "\x1b[0m")) {
				t.Errorf("style/reset lost: %q", got)
			}
		}
	}
}

func TestTruncatedStylesDoNotLeakIntoPadding(t *testing.T) {
	const red = "\x1b[38;2;215;121;109m"
	const reset = "\x1b[0m"
	input := red + "漢字A" + reset
	want := red + "漢…" + reset + " "
	if got := padRightTruncate(input, 4); got != want {
		t.Errorf("fixed-width line = %q want %q", got, want)
	}
	input = red + "AB" + reset + "\x1b[1m" + "CDEF" + reset
	got := padRightTruncate(input, 4)
	if ansi.Strip(got) != "ABC…" || !strings.Contains(got, red+"AB"+reset) || !strings.Contains(got, "\x1b[1m") || !strings.HasSuffix(got, reset) {
		t.Errorf("multiple styles not preserved: %q", got)
	}
}

func TestStyledBlockWrap(t *testing.T) {
	const color = "\x1b[38;2;215;121;109m"
	const reset = "\x1b[0m"
	input := color + "ab ⚔️ cd" + reset
	got := wrapStyledBlock(input, 5)
	if ansi.Strip(got) != "ab ⚔️\ncd" || !strings.Contains(got, color) || !strings.HasSuffix(got, reset) {
		t.Errorf("wrapped style or text lost: %q", got)
	}
	sgr := regexp.MustCompile("\x1b\\[[0-9;]*m")
	if strings.Contains(sgr.ReplaceAllString(got, ""), "\x1b") {
		t.Errorf("broken ANSI: %q", got)
	}
	for _, line := range strings.Split(got, "\n") {
		if terminalCellWidth(line) > 5 {
			t.Errorf("overwide line %q", line)
		}
	}
}

func TestWordWrapLongGraphemes(t *testing.T) {
	for _, tc := range []struct {
		input string
		want string
	}{
		{"abcdefghij", "abcd\nefgh\nij"},
		{"漢字漢字漢", "漢字\n漢字\n漢"},
		{"👩‍🚀👩‍🚀👩‍🚀", "👩‍🚀👩‍🚀\n👩‍🚀"},
		{"  ab \t cd   ", "ab\ncd"},
		{"e\u0301e\u0301e\u0301e\u0301e\u0301", "e\u0301e\u0301e\u0301e\u0301\ne\u0301"},
	} {
		lines := wordWrap(tc.input, 4)
		if got := strings.Join(lines, "\n"); got != tc.want {
			t.Errorf("wordWrap(%q) = %q want %q", tc.input, got, tc.want)
		}
		for _, line := range lines {
			if !utf8.ValidString(line) || terminalCellWidth(line) > 4 {
				t.Errorf("invalid wrapped line: %q", line)
			}
		}
	}
}
