package main

import (
	"fmt"
	"testing"
)

// BenchmarkView records frame rendering independently from simulation and input.
// The fixtures use a fixed seed and exercise a fully explored map only in tests.
func BenchmarkView(b *testing.B) {
	for _, scenario := range []string{"dungeon", "combat", "town"} {
		for _, size := range [][2]int{{80, 24}, {120, 40}, {160, 50}} {
			b.Run(fmt.Sprintf("%s/%dx%d", scenario, size[0], size[1]), func(b *testing.B) {
				m := initialModelWithRNG(newSessionRNG(42), TownLegacy{}, nil)
				m.State = StatePlaying
				m.TermWidth, m.TermHeight = size[0], size[1]
				for y := range m.Explored {
					for x := range m.Explored[y] {
						m.Explored[y][x] = true
					}
				}
				switch scenario {
				case "combat":
					// Scan in coordinate order rather than using randomized map iteration.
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
						b.Fatal("combat benchmark needs a living pack")
					}
				case "town":
					m.InTown, m.TownWalking = true, true
				}
				frame := m.View()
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
