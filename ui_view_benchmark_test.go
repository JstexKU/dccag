package main

import (
	"fmt"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Keep this fixture compatible with v3.5.0: the benchmark workflow copies this
// file into the baseline worktree to compare identical inputs and color profiles.
func benchmarkViewModel(tb testing.TB, scenario string, width, height int) Model {
	tb.Helper()
	m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
	m.Lang = LangEN
	m.State = StatePlaying
	m.TermWidth, m.TermHeight = width, height
	for y := range m.Explored {
		for x := range m.Explored[y] {
			m.Explored[y][x] = true
		}
	}
	switch scenario {
	case "dungeon":
	case "combat":
		for y := 0; y < m.MapHeight && m.Combat == nil; y++ {
			for x := 0; x < m.MapWidth; x++ {
				pos := Point{x, y}
				if pack := m.Packs[pos]; pack != nil && pack.LivingCount() > 0 {
					m.startCombat(pos, pack)
					break
				}
			}
		}
		if m.Combat == nil {
			tb.Fatal("combat benchmark needs a living pack")
		}
	case "town":
		m.InTown, m.TownWalking = true, true
		m.TownPhase = TownPhaseSellLoot
		m.TownPos = m.Town.Buildings[m.Town.Gate].Front
	default:
		tb.Fatalf("unknown benchmark scenario %q", scenario)
	}
	return m
}

func benchmarkViewFrames(b *testing.B, configure func(*Model)) {
	r := lipgloss.DefaultRenderer()
	old := r.ColorProfile()
	r.SetColorProfile(termenv.TrueColor)
	b.Cleanup(func() { r.SetColorProfile(old) })
	for _, scenario := range []string{"dungeon", "combat", "town"} {
		for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
			b.Run(fmt.Sprintf("%s/%dx%d", scenario, size[0], size[1]), func(b *testing.B) {
				m := benchmarkViewModel(b, scenario, size[0], size[1])
				configure(&m)
				frame := m.View()
				if len(frame) == 0 {
					b.Fatal("empty frame")
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					frame = m.View()
				}
				b.StopTimer()
				b.ReportMetric(float64(len(frame)), "frame-B")
			})
		}
	}
}

func BenchmarkView(b *testing.B) {
	benchmarkViewFrames(b, func(*Model) {})
}
