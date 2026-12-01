package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The historical visual snapshot predates the bounded viewport. Preserve
// its complete statistics content as an independent baseline, and test the
// new frame geometry and actual visible rows separately.
func TestStatsScreenMatchesGolden(t *testing.T) {
	golden, err := os.ReadFile(filepath.Join("testdata", "stats_screen_golden.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []Language{LangRU, LangEN, LangBE} {
		// The old wide, unscrolled snapshot contains all statistics.
		marker := fmt.Sprintf("=== lang=%s defeat=false size=100x40 scroll=0\n", lang)
		_, snapshot, ok := strings.Cut(string(golden), marker)
		if !ok {
			t.Fatalf("missing historical snapshot for %s", lang)
		}
		snapshot, _, _ = strings.Cut(snapshot, "\n=== ")
		var want []string
		for _, line := range strings.Split(snapshot, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "║") || !strings.HasSuffix(line, "║") {
				continue
			}
			line = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "║"), "║"))
			if line == "" || strings.HasPrefix(line, "═══") || strings.HasPrefix(line, "[↑/↓/PgUp/PgDn]") {
				continue
			}
			want = append(want, strings.Join(strings.Fields(line), " "))
		}
		if len(want) == 0 {
			t.Fatalf("empty historical content for %s", lang)
		}
		for _, defeat := range []bool{false, true} {
			seedRNG(41)
			m := initialModel()
			m.Lang = lang
			m.State = StateStatsManual
			m.Gold = 1234
			m.Stats.FloorsCleared, m.Stats.TotalSteps, m.Stats.TotalGoldEarned = 7, 4200, 9876
			m.Stats.QuestsCompleted, m.Stats.UpgradesForged, m.Stats.ChestsOpened = 3, 5, 21
			m.Legacy.SmithyLevel, m.Legacy.TanneryLevel, m.Legacy.TotalInvested = 2, 1, 450
			m.Stats.FallenHeroes = []FallenHeroRecord{
				{FullName: "Тест Первый", Class: ClassWarrior, Cause: "яд", Floor: 4},
				{FullName: "Test Second", Class: ClassMage, Cause: "stress", Floor: 7, Revived: true},
				{FullName: "Третий с очень длинным именем героя", Class: ClassRogue, Cause: "ловушка", Floor: 9},
			}
			if defeat {
				m.State, m.RestartCountdown = StateDefeat, 7
			}

			var got []string
			for _, row := range strings.Split(stripANSI(m.statsBody()), "\n") {
				row = strings.ReplaceAll(row, T(lang, "stats.legacy_allocation"), T(lang, "stats.legacy_treasury"))
				for _, record := range m.Stats.FallenHeroes {
					row = strings.ReplaceAll(row, record.FullName, shortenItemName(record.FullName, statsNameColWidth))
				}
				if fields := strings.Fields(row); len(fields) != 0 {
					got = append(got, strings.Join(fields, " "))
				}
			}
			// Preserve every historical row and explicitly verify the new
			// trailing section against independent fixture values.
			// Gold 1234 at 15% yields 185, initial gold is 50, investment 450.
			expected := append([]string(nil), want...)
			expected = append(expected,
				T(lang, "stats.next.title"),
				T(lang, "stats.next.gold", 185, 235, 635),
				T(lang, "stats.next.kept"),
				T(lang, "stats.next.reset"),
			)
			for i := range expected {
				expected[i] = strings.Join(strings.Fields(expected[i]), " ")
			}
			if strings.Join(got, "\n") != strings.Join(expected, "\n") {
				t.Fatalf("%s defeat=%v: historical statistics or next expedition content changed\nwant:\n%s\ngot:\n%s",
					lang, defeat, strings.Join(expected, "\n"), strings.Join(got, "\n"))
			}

			// Verify the old fixture at wide and narrow supported sizes,
			// including every physical body row at every scroll offset.
			for _, size := range [][2]int{{100, 40}, {70, 24}, {40, 24}} {
				m.TermWidth, m.TermHeight = size[0], size[1]
				width, visible := m.secondaryViewportSize()
				body := m.secondaryBodyRows()
				limit := m.secondaryMaxScroll()
				first := 1 + m.themeStyles().StatsBox.GetPaddingTop() + len(m.statsHeader(width))
				for scroll := 0; scroll <= limit; scroll++ {
					m.StatsScroll = scroll
					frame := strings.Split(stripANSI(m.View()), "\n")
					if len(frame) != size[1] {
						t.Fatalf("%s/%v/%d: frame height %d", lang, size, scroll, len(frame))
					}
					for _, row := range frame {
						if terminalCellWidth(row) != size[0] {
							t.Fatalf("%s/%v/%d: wrong row width %q", lang, size, scroll, row)
						}
					}
					end := min(len(body), scroll+visible)
					expected := strings.Split(normalizeLines(strings.Join(body[scroll:end], "\n"), width, visible), "\n")
					for j, row := range expected {
						actual := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(frame[first+j], "║"), "║"))
						if actual != strings.TrimSpace(stripANSI(row)) {
							t.Fatalf("%s/%v/%d: body row %d: got %q, want %q", lang, size, scroll, j, actual, stripANSI(row))
						}
					}
					footer := strings.Join(frame[first+visible:first+visible+2], "\n")
					for _, key := range []string{"PgUp", "PgDn", "[R]", "[L]", "[Q]"} {
						if !strings.Contains(footer, key) {
							t.Fatalf("%s/%v/%d: missing %s", lang, size, scroll, key)
						}
					}
					if defeat && !strings.Contains(frame[2+m.themeStyles().StatsBox.GetPaddingTop()], "7") {
						t.Fatal("restart countdown missing")
					}
					if !defeat && !strings.Contains(footer, "[S/Esc]") {
						t.Fatal("statistics back control missing")
					}
				}
			}
			m.TermWidth, m.TermHeight = 70, 20
			if frame := m.View(); len(strings.Split(frame, "\n")) > 20 || !strings.Contains(stripANSI(frame), "[Q]") {
				t.Fatal("undersized viewport failed")
			}
		}
	}
}

// Перенос по словам считает ширину в ячейках терминала: широкие символы занимают две.
func TestWordWrapUsesDisplayWidth(t *testing.T) {
	if got := wordWrap("aa bb cc", 5); len(got) != 2 || got[0] != "aa bb" || got[1] != "cc" {
		t.Errorf("латиница: %q", got)
	}
	if got := wordWrap("日本 語", 6); len(got) != 2 {
		t.Errorf("широкие символы должны переноситься по ширине: %q", got)
	}
	if got := wordWrap("   ", 10); got != nil {
		t.Errorf("пустой текст: %q", got)
	}
}

// Ширина и режим карточки определяются в одном месте; явный режим главнее автоопределения.
func TestResolveCardMode(t *testing.T) {
	inner, text, auto := resolveCardMode(40, nil)
	if inner != 36 || text != 34 {
		t.Errorf("inner=%d text=%d", inner, text)
	}
	if auto != detectCardMode(inner) {
		t.Error("без явного режима он должен определяться по ширине")
	}
	for _, forced := range []CardMode{CardWide, CardMedium, CardCompact} {
		if _, _, got := resolveCardMode(40, []CardMode{forced}); got != forced {
			t.Errorf("явный режим %v проигнорирован: %v", forced, got)
		}
	}
	if inner, text, _ := resolveCardMode(1, nil); inner != 14 || text != 12 {
		t.Errorf("минимальные ширины: inner=%d text=%d", inner, text)
	}
}

// База фолиантов строится при инициализации пакета, без init().
func TestLoreDatabaseIsBuiltAtPackageInit(t *testing.T) {
	if len(AllLoreVolumes) == 0 {
		t.Fatal("база фолиантов пуста")
	}
	seen := map[string]bool{}
	for _, v := range AllLoreVolumes {
		if v.ID == "" || seen[v.ID] {
			t.Fatalf("пустой или повторный ID тома: %q", v.ID)
		}
		seen[v.ID] = true
	}
	if FindLoreVolume("diary_"+string(biomeTable[0].Name)) == nil {
		t.Error("дневник первого биома не найден")
	}
}
